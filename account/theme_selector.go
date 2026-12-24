package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ThemeSelector selects an appearance using preview cards.
func ThemeSelector(mode *ui.Signal[core.Mode]) ui.Element {
	if mode == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "ThemeSelector", "mode signal"))
	}
	ui.Effect(func() {
		if m := mode.Get(); m != core.System && m != core.Light && m != core.Dark {
			panic(fmt.Sprintf("mujica: ThemeSelector mode %d is not System, Light or Dark", m))
		}
	})
	k, d := core.Tokens(), core.Density()
	root := ui.Row().Style(s.Gap(d.Unit()*3), s.Wrap(true)).Role(ui.RoleRadioGroup).Label(core.Msg("theme_selector.label")).
		FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for _, m := range []core.Mode{core.System, core.Light, core.Dark} {
			on := func() bool { return mode.Get() == m }
			card := ui.RadioBase(mode, m).Style(s.Direction(s.Vertical), s.Gap(d.Unit()*2), s.Padding(d.Unit()*2), s.Radius(theme.CardRadius),
				s.Align(s.Stretch), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Hover(s.Background(k.SurfaceHover)),
				s.When(on, s.Background(k.Selection), s.BorderWidth(2), s.BorderColor(k.AccentText)), core.ColorFade)
			card.OnChange(func() {
				root.SetChanged()
				slog.Debug("mujica: theme_selector chose", "mode", m.String())
			})
			card.Children(func() {
				ui.Box().Style(s.Size(132, 84)).Role(ui.RoleNone).Draw(func(p *ui.Painter, rect ui.Rect) {
					switch m {
					case core.Light:
						themePreview(p, rect, theme.Light())
					case core.Dark:
						themePreview(p, rect, theme.Dark())
					default:
						half := ui.Rect{X: rect.X, Y: rect.Y, W: rect.W / 2, H: rect.H}
						p.Clip(half, 0, func() { themePreview(p, rect, theme.Light()) })
						p.Clip(ui.Rect{X: half.X + half.W, Y: rect.Y, W: rect.W / 2, H: rect.H}, 0, func() { themePreview(p, rect, theme.Dark()) })
					}
				})
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Children(func() {
					ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText)) })
					ui.Text(core.Msg("theme_selector." + m.String())).Style(s.SingleLine(true))
				})
			})
		}
	})
}

// themePreview paints a miniature themed window.
func themePreview(p *ui.Painter, r ui.Rect, t theme.Tokens) {
	p.Fill(r, t.Background, theme.ControlRadius)
	p.Border(r, t.Border, 1, theme.ControlRadius)
	p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 12}, t.Surface, theme.ControlRadius)
	p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 13, W: r.W * 0.28, H: r.H - 14}, t.Surface, 0)
	x := r.X + r.W*0.36
	for i, w := range []float32{0.5, 0.38, 0.44} {
		p.Fill(ui.Rect{X: x, Y: r.Y + 22 + float32(i)*10, W: r.W * w, H: 4}, t.TextMuted, 2)
	}
	p.Fill(ui.Rect{X: x, Y: r.Y + r.H - 20, W: 30, H: 12}, t.Accent, 2)
}
