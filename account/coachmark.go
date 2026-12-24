package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CoachmarkDone is the OnAction id of Done on the last step.
const CoachmarkDone = "done"

// CoachmarkStep points a tip at an anchor built beside the Coachmark.
type CoachmarkStep struct {
	Anchor      ui.Element
	Title, Body string
}

// CoachmarkOptions configure a Coachmark.
type CoachmarkOptions struct {
	// OnAction runs with CoachmarkDone as the user finishes the tour.
	OnAction func(id string)
	// OnClose runs as the user dismisses it: Escape, a click outside or Skip.
	OnClose func()
}

// Coachmark provides anchored tips and keyboard-accessible step navigation.
func Coachmark(open *ui.Signal[bool], step *ui.Signal[int], steps []CoachmarkStep, opts CoachmarkOptions) {
	if open == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "Coachmark", "open signal"))
	}
	if step == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "Coachmark", "step signal"))
	}
	check := func(i int) int {
		if i < 0 || i >= len(steps) {
			panic(fmt.Sprintf("mujica: Coachmark step %d outside %d steps", i, len(steps)))
		}
		return i
	}
	check(step.Peek())
	for _, cur := range steps {
		if !cur.Anchor.Valid() || cur.Title == "" {
			panic("mujica: CoachmarkStep needs an Anchor and a Title")
		}
	}
	at := ui.NewMemo(func() int { return check(step.Get()) })
	ui.Effect(func() { at.Get() })
	for i := range steps {
		coachmarkTip(open, step, steps, i, opts)
	}
	coachmarkRing(open, at, steps)
}

func coachmarkTip(open *ui.Signal[bool], step *ui.Signal[int], steps []CoachmarkStep, i int, opts CoachmarkOptions) {
	cur := steps[i]
	here := func() bool { return open.Get() && step.Get() == i }
	off := core.Disabled(cur.Anchor)
	// A disabled anchor ends the tour without telling the caller it was dismissed.
	ui.AfterFrame(func() {
		if open.Peek() && step.Peek() == i && off() {
			open.Set(false)
		}
	})
	shown := ui.NewSignal(ui.Untrack(func() bool { return here() && !off() }))
	closed := func() {
		open.Set(false)
		slog.Debug("mujica: coachmark step", "step", i, "open", false)
		if opts.OnClose != nil {
			opts.OnClose()
		}
	}
	ui.Watch(here, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		switch {
		case on || !open.Peek() || step.Peek() != i:
		case off():
			open.Set(false)
		default:
			closed()
		}
	})
	overlay.Popover(cur.Anchor, shown, overlay.PopoverOptions{Title: func() string { return cur.Title }, Width: 300}, func() {
		k, d := core.Tokens(), core.Density()
		last := i == len(steps)-1
		turn := func(to int) {
			step.Set(to)
			slog.Debug("mujica: coachmark step", "step", to, "open", true)
		}
		ui.Column().Style(s.Gap(d.Unit()*3), s.Align(s.Stretch)).Children(func() {
			if cur.Body != "" {
				ui.Text(cur.Body)
			}
			ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf(core.Msg("coachmark.count"), i+1, len(steps))).
					Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.Grow(1))
				if !last {
					input.Button(core.Msg("coachmark.skip"), closed, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
				}
				if i > 0 {
					input.Button(core.Msg("coachmark.back"), func() { turn(i - 1) },
						input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				}
				next := core.Msg("coachmark.next")
				if last {
					next = core.Msg("coachmark.done")
				}
				input.Button(next, func() {
					if !last {
						turn(i + 1)
						return
					}
					open.Set(false)
					slog.Debug("mujica: coachmark step", "step", i, "open", false)
					if opts.OnAction != nil {
						opts.OnAction(CoachmarkDone)
					}
				}, input.ButtonOptions{}).AutoFocus()
			})
		})
	})
}

// coachmarkRing outlines the anchor of the step shown.
func coachmarkRing(open *ui.Signal[bool], at *ui.Memo[int], steps []CoachmarkStep) {
	ui.Show(open.Get, func() {
		ui.Overlay(func() {
			k := core.Tokens()
			ring := ui.Box().PassThrough(true).Role(ui.RoleNone).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill))
			ring.Draw(func(p *ui.Painter, _ ui.Rect) {
				if i := at.Peek(); i >= 0 && i < len(steps) {
					if b := steps[i].Anchor.Bounds(); b.W > 0 {
						const pad = 4
						p.Border(ui.Rect{X: b.X - pad, Y: b.Y - pad, W: b.W + 2*pad, H: b.H + 2*pad}, k.AccentText, 2, theme.CardRadius)
					}
				}
			})
			ui.Effect(func() { at.Get(); ring.Repaint() })
		})
	})
}
