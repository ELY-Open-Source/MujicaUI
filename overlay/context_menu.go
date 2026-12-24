package overlay

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// ContextMenuOptions configure a ContextMenu.
type ContextMenuOptions struct {
	// Disabled follows; it turns off the menu, not the target.
	Disabled func() bool
}

// ContextMenu gives the container target an in-window menu at the pointer or, for the menu key and Shift+F10, by the target; it returns target.
func ContextMenu(target ui.Element, opts ContextMenuOptions, build func(m *PopupMenu)) ui.Element {
	if !target.Valid() {
		panic("mujica: ContextMenu needs a target")
	}
	if build == nil {
		panic("mujica: ContextMenu needs a build function")
	}
	open := ui.NewSignal(false)
	parts := ui.ContextMenuBase(target, open)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			slog.Debug("mujica: context_menu open")
		}
	})
	core.CloseBlocked(target, open, opts.Disabled, func() { popupMenu(parts, open, nil, build) })
	return target
}
