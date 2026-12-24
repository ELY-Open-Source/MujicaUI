package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TitleBarOptions configure a TitleBar.
type TitleBarOptions struct {
	// Leading holds tools before the title, such as a sidebar toggle.
	Leading func()
	// Trailing holds tools after the title.
	Trailing func()
}

// TitleBar is a window title row that drags the window and clears the system buttons.
func TitleBar[L ui.StringValue](title L, opts TitleBarOptions) ui.Element {
	if core.IsNil(title) {
		panic("mujica: TitleBar requires non-nil title")
	}
	k, d, bar := core.Tokens(), core.Density(), ui.Current().TitleBar()
	u := d.Unit()
	return ui.Row().DragWindow().Style(
		s.Gap(u*2), s.NoShrink(true), s.Background(k.Surface), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border),
		s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(s.MinHeight(max(b.Height, d.ControlHeight()+u*2)), s.Padding(0, b.Right+u*3, 0, b.Left+u*3))
		}),
	).Children(func() {
		if opts.Leading != nil {
			ui.Row().Style(s.Gap(u), s.NoShrink(true)).Children(opts.Leading)
		}
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.BodySize+1)), s.FontWeight(600),
			s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0))
		if opts.Trailing != nil {
			ui.Row().Style(s.Gap(u), s.NoShrink(true)).Children(opts.Trailing)
		}
	})
}
