package overlay_test

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

func ExampleDialog() {
	open, name := ui.NewSignal(true), ui.NewSignal("Ophelia")
	view := func() {
		input.Button("Rename…", func() { open.Set(true) }, input.ButtonOptions{})
		overlay.Dialog(open, overlay.DialogOptions{
			Title:       func() string { return "Rename the chamber" },
			Description: func() string { return "The new name shows in every hall." },
			Decorated:   true,
			Actions: func() {
				input.Button("Cancel", func() { open.Set(false) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				input.Button("Rename", func() { open.Set(false) }, input.ButtonOptions{})
			},
		}, func() {
			ui.TextInput(name).Label("Name")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAlertDialog() {
	open := ui.NewSignal(true)
	view := func() {
		input.Button("Delete archive", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
		overlay.AlertDialog(open, overlay.AlertDialogOptions{
			Title:       func() string { return "Delete the archive?" },
			Description: func() string { return "Twelve letters will be destroyed." },
			ConfirmText: func() string { return "archive" },
			OnAction:    func(string) { fmt.Println("deleted") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDrawer() {
	open := ui.NewSignal(true)
	view := func() {
		input.Button("Filters", func() { open.Set(true) }, input.ButtonOptions{})
		overlay.Drawer(open, overlay.DrawerOptions{Title: func() string { return "Filters" }, Side: overlay.DrawerRight, Size: 320}, func() {
			ui.Text("Guests are placed by rank.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePopover() {
	open := ui.NewSignal(true)
	view := func() {
		b := input.Button("Guests", func() { open.Set(!open.Peek()) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		overlay.Popover(b, open, overlay.PopoverOptions{Title: func() string { return "Guest list" }}, func() {
			ui.Text("Twelve guests confirmed.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTooltip() {
	view := func() {
		b := input.Button("Seal", func() { fmt.Println("sealed") }, input.ButtonOptions{})
		overlay.Tooltip(b, "Seal the letter with wax", overlay.TooltipOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleHoverCard() {
	view := func() {
		b := input.Button("Lady Sakiko", func() { fmt.Println("profile") }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		overlay.HoverCard(b, overlay.HoverCardOptions{}, func() {
			ui.Text("Keyboardist of the court.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDropdownMenu() {
	pinned := ui.NewSignal(false)
	view := func() {
		overlay.DropdownMenu("Actions", overlay.DropdownMenuOptions{}, func(m *overlay.PopupMenu) {
			m.Group("Letter", func() {
				m.Item("Rename", overlay.PopupMenuItemOptions{}, func() { fmt.Println("rename") })
				m.Check("Pinned", pinned, overlay.PopupMenuItemOptions{KeepOpen: true})
			})
			m.Submenu("Move to", overlay.PopupMenuItemOptions{}, func(m *overlay.PopupMenu) {
				m.Item("Archive", overlay.PopupMenuItemOptions{}, func() { fmt.Println("archive") })
			})
			m.Separator()
			m.Item("Burn", overlay.PopupMenuItemOptions{Disabled: func() bool { return true }}, func() { fmt.Println("burn") })
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleContextMenu() {
	view := func() {
		row := ui.Row().Style(s.Padding(12)).Children(func() {
			ui.Text("Letter to the Countess")
		})
		overlay.ContextMenu(row, overlay.ContextMenuOptions{}, func(m *overlay.PopupMenu) {
			m.Item("Reply", overlay.PopupMenuItemOptions{}, func() { fmt.Println("reply") })
			m.Item("Delete", overlay.PopupMenuItemOptions{}, func() { fmt.Println("delete") })
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePopconfirm() {
	open := ui.NewSignal(false)
	view := func() {
		b := input.Button("Archive", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		overlay.Popconfirm(b, open, overlay.PopconfirmOptions{
			Title:    func() string { return "Archive this letter?" },
			OnAction: func(string) { fmt.Println("archived") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleOverlay() {
	open := ui.NewSignal(true)
	view := func() {
		overlay.Overlay(open, overlay.OverlayOptions{Place: overlay.OverlayBottomRight, Label: "Now playing"}, func() {
			ui.Text("Symbol I: △")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
