package project

import (
	"fmt"
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PomodoroPhase is the part of the cycle running.
type PomodoroPhase int

const (
	PomodoroFocus PomodoroPhase = iota
	PomodoroBreak
	PomodoroLongBreak
)

// PomodoroState holds the cycle, sessions and running clock.
type PomodoroState struct {
	phase   PomodoroPhase
	focused int
	running bool
	since   time.Time
	spent   time.Duration
}

// Phase returns the current phase.
func (s PomodoroState) Phase() PomodoroPhase { return s.phase }

// Sessions returns how many focus sessions finished.
func (s PomodoroState) Sessions() int { return s.focused }

// Running reports whether the clock runs.
func (s PomodoroState) Running() bool { return s.running }

func (s PomodoroState) elapsed(now time.Time) time.Duration {
	if s.running {
		return s.spent + now.Sub(s.since)
	}
	return s.spent
}

// next ends the phase and waits at the start of the following one.
func (s PomodoroState) next(every int) PomodoroState {
	if s.phase == PomodoroFocus {
		s.focused++
		s.phase = PomodoroBreak
		if s.focused%every == 0 {
			s.phase = PomodoroLongBreak
		}
	} else {
		s.phase = PomodoroFocus
	}
	s.running, s.spent = false, 0
	return s
}

// PomodoroTimerOptions configure a PomodoroTimer.
type PomodoroTimerOptions struct {
	// Focus/Break/LongBreak default to 25/5/15 minutes.
	Focus, Break, LongBreak time.Duration
	// LongEvery counts sessions per long break; zero means four.
	LongEvery int
	// Now follows and fixes the clock; nil or zero uses the window's clock.
	Now   func() time.Time
	Label string
	// OnFinish runs as a phase runs out.
	OnFinish func(phase PomodoroPhase)
}

// PomodoroTimer cycles focus and breaks with pause, skip and reset.
func PomodoroTimer(state *ui.Signal[PomodoroState], opts PomodoroTimerOptions) ui.Element {
	projectRequire("PomodoroTimer", opts.Label, "state", state)
	lengths := [3]time.Duration{opts.Focus, opts.Break, opts.LongBreak}
	for i, def := range []time.Duration{25 * time.Minute, 5 * time.Minute, 15 * time.Minute} {
		if lengths[i] < 0 || lengths[i]%time.Second != 0 {
			panic(fmt.Sprintf("mujica: PomodoroTimer length %v is negative or finer than a second", lengths[i]))
		}
		if lengths[i] == 0 {
			lengths[i] = def
		}
	}
	every := opts.LongEvery
	if every < 0 {
		panic("mujica: PomodoroTimer LongEvery is negative")
	}
	if every == 0 {
		every = 4
	}
	c := ui.Current()
	left := func(t PomodoroState, now time.Time) time.Duration { return lengths[t.phase] - t.elapsed(now) }
	now, current, look := projectClock(opts.Now, func(now time.Time) time.Duration {
		t := state.Peek()
		if !t.running {
			return 0
		}
		if wait := left(t, now) % time.Second; wait > 0 {
			return wait
		}
		return time.Second
	}, func(now time.Time) {
		if t := state.Peek(); t.running && left(t, now) <= 0 {
			c.Announce(fmt.Sprintf(core.Msg("pomodoro_timer.done"), core.Msg(pomodoroKeys[t.phase])))
			slog.Debug("mujica: pomodoro_timer finished", "phase", t.phase)
			state.Set(t.next(every))
			if opts.OnFinish != nil {
				opts.OnFinish(t.phase)
			}
		}
	})
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("pomodoro_timer.label")
	}
	col := ui.Column().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	// An app's own Set restarts the clock too.
	ui.Watch(state.Get, func(PomodoroState, PomodoroState) { look() })
	act := func(what string, next PomodoroState) {
		now.Set(current())
		if next != state.Peek() {
			state.Set(next)
			col.SetChanged()
		}
		slog.Debug("mujica: pomodoro_timer "+what, "phase", next.phase)
	}
	secs := func() int { return int(math.Ceil(left(state.Get(), now.Get()).Seconds())) }
	phase := func() string { return core.Msg(pomodoroKeys[state.Get().phase]) }
	resting := func() bool { return state.Get().phase != PomodoroFocus }
	running := func() bool { return state.Get().running }
	return col.Children(func() {
		ring := ui.Box().Style(s.Size(160, 160), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleStatus).Label(func() string {
			return fmt.Sprintf(core.Msg("pomodoro_timer.left"), phase(), datetime.CountdownText(time.Duration(secs())*time.Second, datetime.CountdownWords))
		})
		ring.Draw(func(p *ui.Painter, rr ui.Rect) {
			t := state.Peek()
			tone := k.AccentText
			if t.phase != PomodoroFocus {
				tone = k.Success
			}
			frac := 1 - math.Ceil(left(t, now.Peek()).Seconds())/lengths[t.phase].Seconds()
			cx, cy := projectSnap(p, rr.X+rr.W/2), projectSnap(p, rr.Y+rr.H/2)
			p.FillPath(pomodoroSector(p, cx, cy, 70, 76, 2*math.Pi), k.Border)
			if frac > 0 && !p.ReduceMotion() {
				p.FillPath(pomodoroSector(p, cx, cy, 70, 76, 2*math.Pi*frac), tone)
			}
		})
		ui.Effect(func() {
			secs()
			ring.Repaint()
		})
		ring.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%02d:%02d", secs()/60, secs()%60) }).
					Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.H1Size)), s.TextColor(k.Text), s.FontFeatures("tnum"))
				projectCaption(phase, k.AccentText).Style(s.When(resting, s.TextColor(k.Success)))
			})
		})
		projectCaption(func() string {
			return fmt.Sprintf(core.Msg("pomodoro_timer.sessions"), state.Get().focused%every, every)
		}, k.TextMuted)
		ui.Row().Style(s.Gap(d.Unit() * 2)).Children(func() {
			input.Button(func() string {
				if running() {
					return core.Msg("pomodoro_timer.pause")
				}
				return core.Msg("pomodoro_timer.start")
			}, func() {
				t, at := state.Peek(), current()
				if t.running {
					t.spent, t.running = t.elapsed(at), false
				} else {
					t.since, t.running = at, true
				}
				act("toggle", t)
			}, input.ButtonOptions{
				Variant: func() input.ButtonVariant {
					if running() {
						return input.Secondary
					}
					return input.Primary
				},
				Icon: func() *ui.SVG {
					if running() {
						return icons.Must("pause")
					}
					return icons.Must("play")
				},
			})
			input.Button(core.Msg("pomodoro_timer.skip"), func() { act("skip", state.Peek().next(every)) },
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			input.Button(core.Msg("pomodoro_timer.reset"), func() { act("reset", PomodoroState{}) },
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Icon: func() *ui.SVG { return icons.Must("rotate-ccw") }})
		})
	})
}

var pomodoroKeys = [...]string{"pomodoro_timer.focus", "pomodoro_timer.break", "pomodoro_timer.long_break"}

// pomodoroSector snaps every changing vertex to the cache grid.
func pomodoroSector(p *ui.Painter, cx, cy, inner, outer float32, end float64) *ui.Path {
	var path ui.Path
	n := max(2, int(math.Ceil(end/(math.Pi/48))))
	for i := 0; i <= n; i++ {
		x, y := internal.Polar(cx, cy, outer, end*float64(i)/float64(n))
		x, y = projectSnap(p, x), projectSnap(p, y)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	for i := n; i >= 0; i-- {
		x, y := internal.Polar(cx, cy, inner, end*float64(i)/float64(n))
		path.LineTo(projectSnap(p, x), projectSnap(p, y))
	}
	path.Close()
	return &path
}
