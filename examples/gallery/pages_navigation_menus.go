package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func navigationMenuDemo(log func(string)) {
	router, history := ui.NewRouter("/"), ui.NewSignal(true)
	last := "/"
	navigationDemo(func() {
		navigationCheck(history, "Back and forward", log)
	}, func() {
		ui.DynamicOn(history.Get, func(on bool) {
			navigation.NavigationMenu(router, []navigation.NavigationLink{
				{ID: "home", Label: "Home", Path: "/", Icon: icons.Must("house")},
				{ID: "library", Label: "Library", Items: []navigation.NavigationLink{
					{ID: "poems", Label: "Poems", Path: "/library/poems", Description: "Verse of the court"},
					{ID: "letters", Label: "Letters", Path: "/library/letters", Description: "Correspondence"},
					{ID: "archive", Label: "Archive", Items: []navigation.NavigationLink{
						{ID: "older", Label: "Older letters", Path: "/archive/letters"},
					}},
				}},
				{ID: "about", Label: "About", Path: "/about"},
			}, navigation.NavigationMenuOptions{History: on})
		})
		ui.Effect(func() {
			if p := router.Path(); p != last {
				log(fmt.Sprintf("Path: %s → %s", last, p))
				last = p
			}
		})
		ui.Column().Style(s.Height(120)).Children(func() {
			router.View(func(r *ui.Route) {
				r.Title(r.Path())
				ui.Text("Page " + r.Path()).Style(s.Padding(16))
			})
		})
	})
}

func navigationMenubarDemo(log func(string)) {
	wrap, ruler, locked := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	zoom := ui.NewSignal("fit")
	navigationDemo(func() {
		navigationCheck(locked, "Lock editing (disables Edit items)", log)
	}, func() {
		menus := func() []navigation.MenubarMenu {
			return []navigation.MenubarMenu{
				{ID: "file", Label: "File", Items: []navigation.MenubarItem{
					{ID: "new", Label: "New", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyN}},
					{ID: "open", Label: "Open…", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyO}},
					{ID: "export", Label: "Export", Items: []navigation.MenubarItem{
						{ID: "pdf", Label: "PDF"},
						{ID: "png", Label: "Image"},
						{ID: "archive", Label: "Archive", Items: []navigation.MenubarItem{{ID: "zip", Label: "Zip"}, {ID: "tar", Label: "Tarball"}}},
					}},
					{Kind: navigation.MenubarSeparator},
					{ID: "quit", Label: "Quit", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyQ}},
				}},
				{ID: "edit", Label: "Edit", Items: []navigation.MenubarItem{
					{ID: "undo", Label: "Undo", Disabled: locked.Get(), Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyZ}},
					{ID: "redo", Label: "Redo", Disabled: locked.Get(), Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyZ}},
				}},
				{ID: "view", Label: "View", Items: []navigation.MenubarItem{
					{ID: "wrap", Label: "Word wrap", Kind: navigation.MenubarCheck, Checked: wrap.Get()},
					{ID: "ruler", Label: "Ruler", Kind: navigation.MenubarCheck, Checked: ruler.Get()},
					{Kind: navigation.MenubarSeparator},
					{ID: "fit", Label: "Fit to window", Kind: navigation.MenubarRadio, Checked: zoom.Get() == "fit"},
					{ID: "actual", Label: "Actual size", Kind: navigation.MenubarRadio, Checked: zoom.Get() == "actual"},
				}},
			}
		}
		ui.Column().Style(s.Height(260), s.BorderWidth(1), s.BorderColor(core.Tokens().Border), s.Radius(4), s.Overflow(s.Clip)).Children(func() {
			navigation.Menubar(menus, func(id string) {
				switch id {
				case "wrap":
					wrap.Set(!wrap.Peek())
				case "ruler":
					ruler.Set(!ruler.Peek())
				case "fit", "actual":
					zoom.Set(id)
				}
				log("Chosen: " + id)
			}, navigation.MenubarOptions{})
			ui.Text(func() string {
				return fmt.Sprintf("Word wrap %v · Ruler %v · Zoom %s", wrap.Get(), ruler.Get(), zoom.Get())
			}).Style(s.Padding(16))
		})
	})
}

func navigationToolbarDemo(log func(string)) {
	width, labels, noDeletes := ui.NewSignal(520.0), ui.NewSignal(false), ui.NewSignal(true)
	navigationDemo(func() {
		navigationSlider(width, "Width", 120, 640, log)
		navigationCheck(labels, "Show labels", log)
		navigationCheck(noDeletes, "Disable Delete", log)
	}, func() {
		ui.Column().Style(s.Width(func() float32 { return float32(width.Get()) })).Children(func() {
			ui.DynamicOn(labels.Get, func(show bool) {
				navigation.Toolbar(navigation.ToolbarOptions{Label: "Format"}, func() {
					button := func(label, icon string) ui.Element {
						return navigation.ToolbarButton(label, func() { log("Clicked: " + label) },
							navigation.ToolbarButtonOptions{Icon: icons.Must(icon), ShowLabel: show})
					}
					navigation.ToolbarGroup(func() {
						button("Bold", "bold")
						button("Italic", "italic")
						button("Underline", "underline")
					})
					navigation.ToolbarSeparator()
					button("Copy", "copy")
					button("Image", "image")
					button("Delete", "trash-2").Disabled(noDeletes)
					navigation.ToolbarSeparator()
					button("Settings", "settings")
				})
			})
		})
	})
}

func navigationPaletteDemo(log func(string)) {
	open := ui.NewSignal(false)
	navigationDemo(func() {
		input.Button("Open command palette", func() { open.Set(true) }, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("command") }})
		ui.Text("or press Cmd+K / Ctrl+K").Style(s.TextColor(core.Tokens().TextMuted))
	}, func() {
		was := false
		ui.Effect(func() {
			if now := open.Get(); now != was {
				was = now
				log(fmt.Sprintf("Open: %v", now))
			}
		})
		navigation.CommandPalette(open, []navigation.Command{
			{ID: "new", Label: "New document", Group: "File", Icon: icons.Must("file")},
			{ID: "open", Label: "Open recent", Group: "File", Icon: icons.Must("folder")},
			{ID: "save", Label: "Save all", Group: "File", Icon: icons.Must("file-text")},
			{ID: "theme", Label: "Toggle dark mode", Group: "View", Keywords: []string{"theme", "night"}, Icon: icons.Must("moon")},
			{ID: "zoom-in", Label: "Zoom in", Group: "View", Icon: icons.Must("zoom-in")},
			{ID: "zoom-out", Label: "Zoom out", Group: "View", Icon: icons.Must("zoom-out")},
			{ID: "settings", Label: "Open settings", Group: "Application", Keywords: []string{"preferences"}, Icon: icons.Must("settings")},
		}, navigation.CommandPaletteOptions{OnAction: func(id string) {
			// The palette has closed by now; that is logged before what it ran.
			if was && !open.Peek() {
				was = false
				log("Open: false")
			}
			log("Run: " + id)
		}})
	})
}
