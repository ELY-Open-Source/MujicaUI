package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SplitButtonOptions configure a SplitButton.
type SplitButtonOptions struct {
	// Variant is Primary (the zero value) or Secondary.
	Variant input.ButtonVariant
	Icon    *ui.SVG
	// MenuLabel names the menu half; empty uses "More options".
	MenuLabel string
}

// SplitButton runs onClick from the left half and opens build's menu from the right; each half takes focus.
func SplitButton[L ui.StringValue](label L, onClick func(), opts SplitButtonOptions, build func(m *PopupMenu)) ui.Element {
	text := core.Str(label)
	if ui.Untrack(text) == "" || build == nil {
		panic("mujica: SplitButton needs a label and a menu")
	}
	checkVariant(opts.Variant)
	need(onClick != nil, named("SplitButton", ui.Untrack(text)), "onClick")
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	menuName := opts.MenuLabel
	if menuName == "" {
		menuName = core.Msg("split_button.more")
	}
	open := ui.NewSignal(false)
	group := ui.Row().Style(s.Align(s.Stretch))
	group.Children(func() {
		main := ui.ButtonBase().OnClick(func() {
			slog.Debug("mujica: split_button action", "label", ui.Untrack(text))
			onClick()
		})
		main.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*4), s.Gap(u*2), s.Radius(theme.ControlRadius, 0, 0, theme.ControlRadius),
			input.ButtonColors(k, opts.Variant, true)).Children(func() {
			if opts.Icon != nil {
				ui.Icon(opts.Icon).Style(s.Size(16, 16))
			}
			ui.Text(text).Style(s.SingleLine(true))
		})
		if opts.Variant == input.Primary {
			ui.Box().Style(s.Width(theme.BorderWidth), s.Background(k.OnAccent.Alpha(0.45))).Role(ui.RoleNone)
		}
		show := func() {
			slog.Debug("mujica: split_button open")
			open.Set(true)
		}
		more := ui.ButtonBase().Role(ui.RoleMenuButton).Label(menuName).HasPopup(ui.PopupMenu).OnClick(show).OnShortcut(0, ui.KeyDown, show)
		more.Style(s.MinHeight(d.ControlHeight()), s.Width(theme.MinHitSize+u), s.Radius(0, theme.ControlRadius, theme.ControlRadius, 0),
			input.ButtonColors(k, opts.Variant, true), openColor(open, opts.Variant))
		if opts.Variant == input.Secondary {
			more.Style(s.BorderWidth(theme.BorderWidth, theme.BorderWidth, theme.BorderWidth, 0))
		}
		more.Tooltip(func() string {
			if open.Get() {
				return ""
			}
			return menuName
		}).Children(func() { ui.Icon(icons.Must("chevron-down")).Style(s.Size(14, 14)) })
	})
	PopupMenuOpen(group, open, build)
	return group
}
