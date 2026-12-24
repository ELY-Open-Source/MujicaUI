//go:build mujica_old

package navigation_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func ExampleBreadcrumb() {
	path := []navigation.BreadcrumbItem{{Label: "Home", Icon: icons.Must("house")}, {Label: "Library"}, {Label: "Poems"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if i, ok := navigation.Breadcrumb(c, path, navigation.BreadcrumbOptions{}).Chosen(); ok {
			path = path[:i+1]
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleNavigationMenu() {
	router := ui.NewRouter("/")
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		navigation.NavigationMenu(c, router, []navigation.NavigationLink{
			{Label: "Home", Path: "/"},
			{Label: "Library", Items: []navigation.NavigationLink{
				{Label: "Poems", Path: "/library/poems", Description: "Verse of the court"},
			}},
		}, navigation.NavigationMenuOptions{History: true})
		router.View(c, func(r *ui.Route) { ui.Text(c, r.Path()) })
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMenubar() {
	wrap := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		res := navigation.Menubar(c, []navigation.MenubarMenu{
			{Label: "File", Items: []navigation.MenubarItem{
				{ID: "new", Label: "New", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyN}},
				{Label: "Export", Items: []navigation.MenubarItem{{ID: "pdf", Label: "PDF"}}},
			}},
			{Label: "View", Items: []navigation.MenubarItem{
				{ID: "wrap", Label: "Word wrap", Kind: navigation.MenubarCheck, Checked: wrap},
			}},
		}, navigation.MenubarOptions{})
		if id, ok := res.Chosen(); ok && id == "wrap" {
			wrap = !wrap
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommandPalette() {
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		res := navigation.CommandPalette(c, &open, []navigation.Command{
			{ID: "new", Label: "New document", Group: "File"},
			{ID: "theme", Label: "Toggle dark mode", Group: "View", Keywords: []string{"night"}},
		}, navigation.CommandPaletteOptions{})
		if id, ok := res.Chosen(); ok {
			fmt.Println("run", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}
