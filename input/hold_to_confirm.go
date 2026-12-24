package input

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// HoldToConfirmOptions configure a HoldToConfirm.
type HoldToConfirmOptions struct {
	// Duration follows and is how long to hold; nil or zero is 1.5 s.
	Duration func() time.Duration
}

// holdToConfirmState tracks one hold since start.
type holdToConfirmState struct {
	done  bool
	start time.Time
}

// step advances the hold to now; it reports completion once per hold.
func (s *holdToConfirmState) step(held bool, now time.Time, d time.Duration) (progress float64, confirmed bool) {
	switch {
	case !held:
		s.start, s.done = time.Time{}, false
		return 0, false
	case s.done:
		return 1, false
	case s.start.IsZero():
		s.start = now
	}
	progress = s.progress(now, d)
	if progress >= 1 {
		s.done = true
		return 1, true
	}
	return progress, false
}

// progress is how much of the hold has passed at now, from 0 to 1.
func (s *holdToConfirmState) progress(now time.Time, d time.Duration) float64 {
	switch {
	case s.done:
		return 1
	case s.start.IsZero():
		return 0
	}
	return min(1, float64(now.Sub(s.start))/float64(d))
}

// HoldToConfirm runs onConfirm, a dangerous action, only after the pointer or Space is held for Duration.
func HoldToConfirm(label string, onConfirm func(), opts HoldToConfirmOptions) ui.Element {
	if label == "" {
		panic("mujica: HoldToConfirm needs a label")
	}
	if onConfirm == nil {
		panic(fmt.Sprintf("mujica: HoldToConfirm %q requires non-nil onConfirm", label))
	}
	lasts := ui.NewMemo(func() time.Duration {
		d := optional(opts.Duration)()
		if d < 0 {
			panic("mujica: negative HoldToConfirm Duration")
		}
		if d == 0 {
			d = 1500 * time.Millisecond
		}
		return d
	})
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	countdown, done := core.Msg("hold_to_confirm.left"), core.Msg("hold_to_confirm.done")
	remains := func(left time.Duration) string { return fmt.Sprintf(countdown, left.Seconds()) }
	b := ui.ButtonBase().Description(core.Msg("hold_to_confirm.hint"))
	st, held, stop := &holdToConfirmState{}, false, func() {}
	ui.OnCleanup(func() { stop() })
	// left is the time still to hold while the text shows it, else zero.
	left := ui.NewSignal(time.Duration(0))
	var tick func()
	tick = func() {
		stop()
		total := lasts.Peek()
		progress, confirmed := st.step(held, c.Now(), total)
		b.Repaint()
		shown := time.Duration(0)
		if held && progress < 1 {
			wait := total - time.Duration(progress*float64(total))
			if c.Preferences().ReduceMotion {
				shown, wait = wait, min(wait, 100*time.Millisecond)
			}
			stop = c.After(wait, tick)
		}
		left.Set(shown)
		if confirmed {
			c.Announce(done)
			slog.Debug("mujica: hold_to_confirm confirmed", "label", label)
			onConfirm()
		}
	}
	hold := func(on bool) {
		if on != held {
			held = on
			tick()
		}
	}
	ui.Watch(lasts.Get, func(time.Duration, time.Duration) { tick() })

	b.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*4), s.Radius(theme.ControlRadius), s.Overflow(s.Clip), ButtonColors(k, Danger, false),
		// Room for the countdown, so the width holds.
		s.MinWidth(func() float32 {
			return max(c.ShapeText(label, s.Of(), 0).Width, c.ShapeText(remains(lasts.Get()), s.Of(), 0).Width) + d.Unit()*8
		}))
	// Space presses only what takes clicks; a click alone does nothing.
	pressed := false
	b.OnClick(func() {}).OnPress(func(down bool) {
		pressed = down
		hold(down)
	}).OnPointer(func(ev ui.PointerEvent) {
		// A press goes on beside the button, a hold does not.
		if r := b.LayoutBounds(); ev.Kind == ui.PointerMove {
			hold(pressed && ev.X >= 0 && ev.X < r.W && ev.Y >= 0 && ev.Y < r.H)
		}
	}).OnKey(func(ev ui.KeyEvent) bool { return ev.Key == ui.KeyEnter })
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if !held || p.ReduceMotion() {
			return
		}
		progress := st.progress(p.Now(), lasts.Peek())
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(progress), H: r.H}, k.OnDanger.Alpha(0.28), 0)
		if progress < 1 {
			p.AnimationFrame()
		}
	})
	return b.Children(func() {
		ui.Text(func() string {
			if left.Get() > 0 {
				return remains(left.Get())
			}
			return label
		}).Style(s.SingleLine(true))
	})
}
