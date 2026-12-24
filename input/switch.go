package input

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SwitchOptions configure a Switch.
type SwitchOptions struct {
	// Loading follows and shows a pending result: the switch keeps its place and takes no input.
	Loading func() bool
	// Description is read out after the label.
	Description string
}

const (
	switchW float32 = 36
	switchH float32 = 20
	switchK float32 = 14
)

// Switch turns on over by click, Enter or Space; OnChange reports it, the caller applies it.
func Switch[L ui.StringValue](on *ui.Signal[bool], label L, opts SwitchOptions) ui.Element {
	if core.IsNil(label) {
		panic("mujica: Switch requires non-nil label")
	}
	text := core.Str(label)
	if on == nil {
		panic(titled("Switch", ui.Untrack(text)) + " requires non-nil value signal")
	}
	d, loading := core.Density(), optional(opts.Loading)
	sw := ui.SwitchBase(on).Group().Busy(loading).FocusRing(false)
	// In place of the base's click, which knows no loading.
	sw.OnClick(func() {
		if loading() {
			return
		}
		on.Set(!on.Peek())
		slog.Debug("mujica: switch changed", "label", text(), "on", on.Peek())
		sw.SetChanged()
	})
	if opts.Description != "" {
		sw.Description(opts.Description)
	}
	sw.Style(s.Width(s.MaxContent), s.Gap(d.Unit()*2), s.MinHeight(d.ControlHeight()),
		// Dimmed as a disabled switch, which would drop the focus.
		s.When(loading, s.Opacity(0.5)))
	return sw.Children(func() {
		switchTrack(sw, on, loading)
		ui.Show(func() bool { return text() != "" }, func() { ui.Text(text).Style(s.SingleLine(true)) })
	})
}

// switchTrack draws the state of sw and its focus.
func switchTrack(sw ui.Element, on *ui.Signal[bool], loading func() bool) {
	k := core.Tokens()
	offReady := func() bool { return !on.Get() && !loading() }
	onReady := func() bool { return on.Get() && !loading() }
	track := ui.Box().Style(s.Size(s.Length(switchW), s.Length(switchH)), s.NoShrink(true), s.Radius(theme.CardRadius),
		s.BorderWidth(theme.BorderWidth), s.Background(k.Surface), s.BorderColor(k.ControlBorder),
		s.When(offReady, s.GroupHover(s.Background(k.SurfaceHover), s.BorderColor(k.Text))),
		s.When(on, s.Background(k.Accent), s.BorderColor(k.Accent)),
		s.When(onReady, s.GroupHover(s.Background(k.AccentHover), s.BorderColor(k.AccentHover))))
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if on.Peek() {
			// A short upright bar marks "on" without relying on color.
			p.Fill(ui.Rect{X: r.X + 9, Y: r.Y + 6, W: 1.5, H: r.H - 12}, k.OnAccent, 0)
		}
	})
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if sw.FocusVisible() {
			p.FocusRing(r, theme.CardRadius)
		}
	})
	ui.Effect(func() {
		on.Get()
		sw.FocusVisible()
		track.Repaint()
	})
	// Absolute places from inside the border.
	innerW, innerH := switchW-2*theme.BorderWidth, switchH-2*theme.BorderWidth
	inset := (innerH - switchK) / 2
	track.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(inset), s.Top(inset), s.Size(s.Length(switchK), s.Length(switchK)),
			s.Radius(theme.ControlRadius), s.Align(s.Center), s.Justify(s.Center), s.Background(k.ControlBorder),
			s.When(offReady, s.GroupHover(s.Background(k.Text))),
			s.When(on, s.Background(k.OnAccent), s.X(innerW-switchK-2*inset)),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: theme.StateDuration}})).Children(func() {
			ui.Show(loading, func() {
				ui.DynamicOn(on.Get, func(v bool) {
					ink := k.Surface
					if v {
						ink = k.Accent
					}
					core.Spinner(core.SpinnerOptions{Size: 10, Color: ink})
				})
			})
		})
	})
}
