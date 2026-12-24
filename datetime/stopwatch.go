package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StopwatchState is the caller's run and laps.
type StopwatchState struct {
	running bool
	since   time.Time
	base    time.Duration
	// Laps are the elapsed times at each lap, oldest first.
	Laps []time.Duration
}

// Elapsed returns the time measured at now.
func (s StopwatchState) Elapsed(now time.Time) time.Duration {
	if s.running {
		return s.base + now.Sub(s.since)
	}
	return s.base
}

// Running reports whether the stopwatch is counting.
func (s StopwatchState) Running() bool { return s.running }

// StopwatchOptions configure a Stopwatch.
type StopwatchOptions struct {
	// Now follows and stops ticking; nil is the window's clock.
	Now   func() time.Time
	Label string
}

// Stopwatch measures time with laps in state, ticking while running and shown; the caller makes state with ui.NewSignalFunc.
func Stopwatch(state *ui.Signal[StopwatchState], opts StopwatchOptions) ui.Element {
	if state == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("Stopwatch", opts.Label)))
	}
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	now := tickingClock(opts.Now, func() time.Time { return state.Get().since }, func(at time.Time) time.Duration {
		sw := state.Get()
		if !sw.running {
			return 0
		}
		return 100*time.Millisecond - sw.Elapsed(at)%(100*time.Millisecond)
	})
	elapsed := ui.NewMemo(func() time.Duration { return state.Get().Elapsed(now()) })
	running := func() bool { return state.Get().running }
	label := cmp.Or(opts.Label, core.Msg("stopwatch.label"))
	root := ui.Column().Style(s.Gap(d.Unit() * 3)).Role(ui.RoleGroup).Label(label)
	act := func(what string, change func(sw *StopwatchState, at time.Time)) func() {
		return func() {
			at := c.Now()
			if opts.Now != nil {
				at = opts.Now()
			}
			sw := state.Peek()
			sw.Laps = slices.Clone(sw.Laps)
			change(&sw, at)
			slog.Debug("mujica: stopwatch "+what, "elapsed", sw.Elapsed(at))
			state.Set(sw)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		text := func() string { return StopwatchText(elapsed.Get()) }
		ui.Text(text).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.H1Size)), s.TextColor(k.Text), s.FontFeatures("tnum")).
			Label(func() string { return label + ", " + text() })
		ui.Row().Style(s.Gap(d.Unit() * 2)).Children(func() {
			input.Button(func() string {
				switch {
				case running():
					return core.Msg("stopwatch.pause")
				case elapsed.Get() > 0:
					return core.Msg("stopwatch.resume")
				}
				return core.Msg("stopwatch.start")
			}, act("toggle", func(sw *StopwatchState, at time.Time) {
				if sw.running {
					sw.base, sw.running = sw.Elapsed(at), false
				} else {
					sw.since, sw.running = at, true
				}
			}), input.ButtonOptions{Variant: func() input.ButtonVariant {
				if running() {
					return input.Secondary
				}
				return input.Primary
			}})
			input.Button(core.Msg("stopwatch.lap"), act("lap", func(sw *StopwatchState, at time.Time) { sw.Laps = append(sw.Laps, sw.Elapsed(at)) }),
				input.ButtonOptions{Variant: buttonVariant(input.Secondary)}).Disabled(func() bool { return !running() })
			input.Button(core.Msg("stopwatch.reset"), act("reset", func(sw *StopwatchState, _ time.Time) { *sw = StopwatchState{} }),
				input.ButtonOptions{Variant: buttonVariant(input.Ghost)}).
				Disabled(func() bool { return running() || elapsed.Get() == 0 && len(state.Get().Laps) == 0 })
		})
		ui.Show(func() bool { return len(state.Get().Laps) > 0 }, func() {
			ui.Column().Role(ui.RoleList).Children(func() {
				ui.For(func() []stopwatchLap { return stopwatchLaps(state.Get().Laps) }, func(l stopwatchLap) int { return l.n }, stopwatchRow)
			})
		})
	})
}

// stopwatchLap is lap n, counted from 1.
type stopwatchLap struct {
	n            int
	split, total time.Duration
}

// stopwatchLaps lists the laps, newest first.
func stopwatchLaps(laps []time.Duration) []stopwatchLap {
	rows := make([]stopwatchLap, 0, len(laps))
	before := time.Duration(0)
	for i, total := range laps {
		rows = append(rows, stopwatchLap{i + 1, total - before, total})
		before = total
	}
	slices.Reverse(rows)
	return rows
}

func stopwatchRow(l stopwatchLap) {
	k, d := core.Tokens(), core.Density()
	figures := s.Of(s.Font(theme.MonoFont), s.FontFeatures("tnum"))
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Gap(d.Unit()*4)).Role(ui.RoleListItem).
		DrawOver(func(p *ui.Painter, r ui.Rect) { internal.Rule(p, r.X, r.X+r.W, r.Y+r.H-1, k.Border) }).
		Children(func() {
			ui.Text(fmt.Sprintf(core.Msg("stopwatch.lap_n"), l.n)).Style(s.Width(d.ControlHeight()*2), s.TextColor(k.TextMuted))
			ui.Text(StopwatchText(l.split)).Style(figures, s.TextColor(k.Text), s.Grow(1))
			ui.Text(StopwatchText(l.total)).Style(figures, s.TextColor(k.TextMuted))
		})
}

// buttonVariant is a fixed variant for ButtonOptions.
func buttonVariant(v input.ButtonVariant) func() input.ButtonVariant {
	return func() input.ButtonVariant { return v }
}

// tickingClock reads fixed, else the window's clock: it looks again as key changes and after wait, where 0 stops it.
func tickingClock(fixed, key func() time.Time, wait func(now time.Time) time.Duration) func() time.Time {
	if fixed != nil {
		return fixed
	}
	type tick struct {
		key  time.Time
		wait time.Duration
	}
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	ui.WatchFunc(func() tick { return tick{key(), wait(now.Get())} }, func(v, was tick) {
		if v.key != was.key {
			now.Set(c.Now())
		}
		if v.wait > 0 {
			ui.OnCleanup(c.After(v.wait, func() { now.Set(c.Now()) }))
		}
	}, nil)
	return now.Get
}

// StopwatchText formats elapsed time as 01:02.3, with hours when needed.
func StopwatchText(d time.Duration) string {
	t := int(d / (100 * time.Millisecond))
	h, m, s, tenth := t/36000, t%36000/600, t%600/10, t%10
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d.%d", h, m, s, tenth)
	}
	return fmt.Sprintf("%02d:%02d.%d", m, s, tenth)
}
