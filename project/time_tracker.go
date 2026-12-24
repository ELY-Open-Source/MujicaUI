package project

import (
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TimeEntry records a span; zero End means running.
type TimeEntry struct {
	Start, End time.Time
}

// TimeTrackerState holds the caller's tracked spans and manual correction.
type TimeTrackerState struct {
	Entries []TimeEntry
	// Adjust is added to the tracked spans by manual correction.
	Adjust time.Duration
}

// Running reports whether the last entry is still open.
func (s TimeTrackerState) Running() bool {
	return len(s.Entries) > 0 && s.Entries[len(s.Entries)-1].End.IsZero()
}

// Total returns the tracked time at now, including the correction.
func (s TimeTrackerState) Total(now time.Time) time.Duration {
	t := s.Adjust
	for _, e := range s.Entries {
		end := e.End
		if end.IsZero() {
			end = now
		}
		t += end.Sub(e.Start)
	}
	return t
}

// TimeTrackerOptions configure a TimeTracker.
type TimeTrackerOptions struct {
	// Now follows and fixes the clock; nil or zero uses the window's clock.
	Now   func() time.Time
	Label string
}

// TimeTracker records spans and supports manual total corrections.
func TimeTracker(state *ui.Signal[TimeTrackerState], opts TimeTrackerOptions) ui.Element {
	projectRequire("TimeTracker", opts.Label, "state", state)
	now, current, look := projectClock(opts.Now, func(now time.Time) time.Duration {
		if s := state.Peek(); s.Running() {
			return 100*time.Millisecond - s.Total(now)%(100*time.Millisecond)
		}
		return 0
	}, nil)
	ui.Watch(func() bool { return state.Get().Running() }, func(bool, bool) { look() })
	ui.Effect(func() { timeTrackerCheck(state.Get(), now.Get()) })
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("time_tracker.label")
	}
	row := ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	editing, draft := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	off := core.Disabled(row)
	ui.AfterFrame(func() {
		if editing.Peek() && off() {
			editing.Set(false)
		}
	})
	running := func() bool { return state.Get().Running() }
	total := func() time.Duration { return state.Get().Total(now.Get()) }
	act := func(what string, fn func(*TimeTrackerState, time.Time)) {
		at := current()
		next := state.Peek()
		next.Entries = slices.Clone(next.Entries)
		fn(&next, at)
		now.Set(at)
		state.Set(next)
		row.SetChanged()
		slog.Debug("mujica: time_tracker "+what, "total", next.Total(at))
	}
	toggle := func() {
		what := "start"
		if state.Peek().Running() {
			what = "stop"
		}
		act(what, func(t *TimeTrackerState, at time.Time) {
			if t.Running() {
				t.Entries[len(t.Entries)-1].End = at
			} else {
				t.Entries = append(t.Entries, TimeEntry{Start: at})
			}
		})
	}
	return row.Children(func() {
		input.Button(func() string {
			if running() {
				return core.Msg("time_tracker.stop")
			}
			return core.Msg("time_tracker.start")
		}, toggle, input.ButtonOptions{
			Variant: func() input.ButtonVariant {
				if running() {
					return input.Primary
				}
				return input.Secondary
			},
			Icon: func() *ui.SVG {
				if running() {
					return icons.Must("pause")
				}
				return icons.Must("play")
			},
		})
		ui.Show(editing, func() {
			datetime.DurationPicker(draft, datetime.DurationPickerOptions{Seconds: true, Label: core.Msg("time_tracker.correct")})
			input.Button(core.Msg("time_tracker.apply"), func() {
				shown := state.Peek().Total(now.Peek())
				act("correct", func(t *TimeTrackerState, _ time.Time) { t.Adjust += draft.Peek() - shown })
				editing.Set(false)
			}, input.ButtonOptions{})
			input.Button(core.Msg("calendar.cancel"), func() { editing.Set(false) },
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}, func() {
			ui.Text(func() string { return datetime.StopwatchText(total()) }).
				Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.FontFeatures("tnum"),
					s.When(running, s.TextColor(k.AccentText))).
				Label(func() string { return label + ", " + datetime.DurationText(total().Truncate(time.Second)) })
			ui.Show(running, func() { projectCaption(core.Msg("time_tracker.running"), k.AccentText) })
			ui.Box().Disabled(running).Children(func() {
				core.IconAction(icons.Must("pencil"), core.Msg("time_tracker.correct"), func() {
					draft.Set(state.Peek().Total(now.Peek()).Truncate(time.Second))
					editing.Set(true)
				})
			})
		})
	})
}

// timeTrackerCheck panics on spans out of order.
func timeTrackerCheck(t TimeTrackerState, now time.Time) {
	for i, e := range t.Entries {
		if e.Start.IsZero() || e.Start.After(now) || !e.End.IsZero() && (e.End.Before(e.Start) || e.End.After(now)) || e.End.IsZero() && i != len(t.Entries)-1 || i > 0 && e.Start.Before(t.Entries[i-1].End) {
			panic("mujica: TimeTracker entries must be ordered spans with only the last open")
		}
	}
	if t.Total(now) < 0 {
		panic("mujica: TimeTracker total must be non-negative")
	}
}
