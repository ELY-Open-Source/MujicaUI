package overlay

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// DropdownMenuOptions configure a DropdownMenu.
type DropdownMenuOptions struct {
	// Icon goes before the label.
	Icon *ui.SVG
	// Label names an icon-only trigger for assistive technology.
	Label string
}

// DropdownMenu is a button opening an in-window menu that build fills at each opening; it returns the button.
func DropdownMenu[L ui.StringValue](label L, opts DropdownMenuOptions, build func(m *PopupMenu)) ui.Element {
	if build == nil {
		panic("mujica: DropdownMenu needs a build function")
	}
	text := core.Str(label)
	if ui.Untrack(text) == "" && opts.Label == "" {
		panic("mujica: DropdownMenu needs a label or Label")
	}
	open := ui.NewSignal(false)
	parts := ui.MenuBase(open)
	b := parts.Trigger
	if opts.Label != "" {
		b.Label(opts.Label)
	}
	popupMenuTrigger(b, text, opts.Icon, open)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			slog.Debug("mujica: dropdown_menu open")
		}
	})
	core.CloseBlocked(b, open, nil, func() {
		popupMenu(parts, open, func() float32 { return b.LayoutBounds().W }, build)
	})
	return b
}
