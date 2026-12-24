package feedback

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// UndoToastOptions configure an UndoToast.
type UndoToastOptions struct {
	// OnUndo is required; it runs when the user undoes.
	OnUndo func()
	// OnExpire runs as the countdown ends, or the user closes the toast; the action stands.
	OnExpire func()
	// Duration is the countdown; zero is ToastDuration.
	Duration time.Duration
	// Action labels the button; empty uses "Undo".
	Action string
}

// UndoToast shows message at the bottom of the window with a countdown while open; it never takes the focus.
func UndoToast[V ui.StringValue](open *ui.Signal[bool], message V, opts UndoToastOptions) {
	const missing = "mujica: UndoToast needs open, a message and OnUndo"
	if open == nil || core.IsNil(message) || opts.OnUndo == nil {
		panic(missing)
	}
	if opts.Duration < 0 {
		panic("mujica: negative UndoToast Duration")
	}
	read := core.Str(message)
	text := func() string {
		m := read()
		if m == "" {
			panic(missing)
		}
		return m
	}
	life := cmp.Or(opts.Duration, ToastDuration)
	c := ui.Current()
	// The clock counts the time shown, stopped while hovered or focused.
	var spent time.Duration
	var runFrom time.Time
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	seconds := ui.NewSignal(0)
	elapsed := func(now time.Time) time.Duration {
		if runFrom.IsZero() {
			return spent
		}
		return spent + now.Sub(runFrom)
	}
	end := func(event string, fn func()) {
		stop()
		spent, runFrom = 0, time.Time{}
		open.Set(false)
		slog.Debug("mujica: undo_toast " + event)
		if fn != nil {
			fn()
		}
	}
	var tick func()
	tick = func() {
		stop()
		left := life - elapsed(c.Now())
		if left <= 0 {
			end("expired", opts.OnExpire)
			return
		}
		seconds.Set(int(math.Ceil(left.Seconds())))
		if !runFrom.IsZero() {
			// Wake for the next whole second of the count, and for the end.
			stop = c.After(min(left, left-left.Truncate(time.Second)+time.Millisecond), tick)
		}
	}
	ui.Watch(func() string {
		if !open.Get() {
			return ""
		}
		return text()
	}, func(m, _ string) {
		stop()
		spent, runFrom = 0, time.Time{}
		if m == "" {
			return
		}
		runFrom = c.Now()
		c.Announce(m)
		tick()
	})
	k := core.Tokens()
	u := core.Density().Unit()
	action := cmp.Or(opts.Action, core.Msg("undo_toast.undo"))
	closeLabel := core.Msg("toast.close")
	ui.Overlay(func() {
		ui.Show(open, func() {
			ww := c.Size().Peek().Width
			dock := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(s.Length(u*4)), s.Justify(s.Center)).PassThrough(true)
			dock.Children(func() {
				card := ui.Column().Style(s.Width(s.Length(min(420, ww-8*u))), s.Radius(theme.PopupRadius), s.Background(k.Surface),
					s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Overflow(s.Clip),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.14)}),
					s.Enter(s.Y(8), s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration}})).
					Role(ui.RoleStatus).Label(text)
				hovered := ui.NewSignal(false)
				card.OnHover(func(in bool) { hovered.Set(in) })
				// Hover or focus holds the countdown.
				ui.Watch(func() bool { return hovered.Get() || card.FocusWithin() }, func(held, _ bool) {
					switch {
					case held && !runFrom.IsZero():
						spent, runFrom = elapsed(c.Now()), time.Time{}
						stop()
					case !held && runFrom.IsZero() && open.Peek():
						runFrom = c.Now()
						tick()
					}
				})
				card.OnShortcut(0, ui.KeyEscape, func() { end("closed", opts.OnExpire) })
				card.Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(u*3), s.Padding(u*2, u*2, u*2, u*4)).Children(func() {
						ui.Text(text).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1))
						input.Button(func() string { return fmt.Sprintf("%s (%d)", action, seconds.Get()) }, func() { end("undo", opts.OnUndo) },
							input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Icon: func() *ui.SVG { return icons.Must("refresh-cw") }})
						core.IconAction(icons.Must("x"), closeLabel, func() { end("closed", opts.OnExpire) })
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(2)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
						if p.ReduceMotion() {
							return
						}
						if !runFrom.IsZero() {
							p.AnimationFrame()
						}
						rest := life - elapsed(p.Now())
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * max(0, float32(rest)/float32(life)), H: r.H}, k.AccentText, 0)
					})
				})
			})
		})
	})
}
