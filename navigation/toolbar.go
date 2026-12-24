package navigation

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToolbarOptions configure a Toolbar.
type ToolbarOptions struct {
	// Label names the toolbar for assistive technology.
	Label string
}

// Toolbar is one Tab stop of actions; those that do not fit go to an overflow menu.
func Toolbar(opts ToolbarOptions, fn func()) ui.Element {
	if fn == nil {
		panic(titled("Toolbar", opts.Label) + " requires non-nil fn")
	}
	k := core.Tokens()
	tb := ui.Toolbar(fn).Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.CardRadius), s.MinHeight(core.Density().ControlHeight()+8))
	if opts.Label != "" {
		tb.Label(opts.Label)
	}
	return tb
}

// ToolbarButtonOptions configure a ToolbarButton.
type ToolbarButtonOptions struct {
	Icon *ui.SVG
	// ShowLabel shows the label beside the icon; without an icon it always shows.
	ShowLabel bool
}

// ToolbarButton is an action of a Toolbar, which a click runs; label names it and its overflow menu item.
func ToolbarButton[L ui.StringValue](label L, onClick func(), opts ToolbarButtonOptions) ui.Element {
	const unnamed = "mujica: ToolbarButton needs a label"
	if core.IsNil(label) || reflect.TypeOf(label).Kind() == reflect.String && core.Str(label)() == "" {
		panic(unnamed)
	}
	if onClick == nil {
		panic(titled("ToolbarButton", ui.Untrack(core.Str(label))) + " requires non-nil onClick")
	}
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	text := opts.ShowLabel || opts.Icon == nil
	b := ui.ButtonBase().Label(label).OnClick(onClick).Style(
		s.MinHeight(d.ControlHeight()), s.MinWidth(d.ControlHeight()), s.Gap(u*2), s.Radius(theme.ControlRadius), s.TextColor(k.Text),
		s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)), core.Ease())
	if text {
		b.Style(s.Padding(0, u*3))
	} else {
		b.Tooltip(label)
	}
	return b.Children(func() {
		if opts.Icon != nil {
			ui.Icon(opts.Icon).Style(s.Size(16, 16))
		}
		if text {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
}

// ToolbarGroup keeps related actions together; the overflow menu sets groups apart.
func ToolbarGroup(fn func()) ui.Element {
	if fn == nil {
		panic("mujica: ToolbarGroup requires non-nil fn")
	}
	return ui.Row().Style(s.Gap(core.Density().Unit()*0.5), s.NoShrink(true)).Role(ui.RoleGroup).Children(fn)
}

// ToolbarSeparator draws a thin rule between actions.
func ToolbarSeparator() {
	d := core.Density()
	ui.Box().Style(s.Size(1, s.Length(d.ControlHeight()-12)), s.Margin(0, d.Unit()), s.NoShrink(true), s.Background(core.Tokens().Ornament)).
		Role(ui.RoleNone)
}
