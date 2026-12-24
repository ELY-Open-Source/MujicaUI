package input

import (
	"cmp"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToggleOptions configure a Toggle.
type ToggleOptions struct {
	// Icon goes before the label.
	Icon *ui.SVG
	// Label names an icon-only toggle for assistive technology.
	Label string
}

// Toggle is a button that stays pressed while on is true; a click, Space or Enter flips it.
func Toggle[L ui.StringValue](on *ui.Signal[bool], label L, opts ToggleOptions) ui.Element {
	const nameless = "mujica: Toggle needs a label or Label"
	if core.IsNil(label) {
		panic(nameless)
	}
	text := core.Str(label)
	name := ui.NewMemo(func() string {
		n := cmp.Or(opts.Label, text())
		if n == "" {
			panic(nameless)
		}
		return n
	})
	if on == nil {
		panic(titled("Toggle", name.Peek()) + " requires non-nil value signal")
	}
	k, d := core.Tokens(), core.Density()
	b := ui.ToggleBase(on).Label(name)
	// The base fills a column.
	b.Style(s.Width(s.MaxContent), s.MinHeight(d.ControlHeight()), s.MinWidth(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2),
		s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Background(k.Surface), toggleStates(k),
		s.Checked(s.BorderColor(k.AccentText)))
	toggleMark(b, on.Get)
	b.OnChange(func() { slog.Debug("mujica: toggle changed", "label", name.Peek(), "on", on.Peek()) })
	return b.Children(func() {
		if opts.Icon != nil {
			ui.Icon(opts.Icon).Style(iconSize(16))
		}
		ui.Show(func() bool { return text() != "" }, func() { ui.Text(text).Style(s.SingleLine(true)) })
	})
}

// toggleStates colors a pressed-or-not button; on wins over the pointer.
func toggleStates(k theme.Tokens) s.Attr {
	return s.Of(s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)),
		s.Checked(s.Background(k.Selection), s.TextColor(k.AccentText)))
}

// toggleMark draws a bar under the content while on: the pressed state beside the color.
func toggleMark(b ui.Element, on func() bool) {
	k, shown := core.Tokens(), ui.NewMemo(on)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if shown.Peek() {
			p.Fill(ui.Rect{X: r.X + r.W*0.25, Y: r.Y + r.H - 4, W: r.W * 0.5, H: 2}, k.AccentText, 1)
		}
	})
	ui.Effect(func() {
		shown.Get()
		b.Repaint()
	})
}
