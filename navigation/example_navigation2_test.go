package navigation_test

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func ExampleBreadcrumb() {
	path := ui.NewSignalFunc([]navigation.BreadcrumbItem{
		{ID: "home", Label: "Home", Icon: icons.Must("house")}, {ID: "library", Label: "Library"}, {ID: "poems", Label: "Poems"},
	}, nil)
	view := func() {
		navigation.Breadcrumb(path, func(id string) {
			all := path.Peek()
			path.Set(all[:slices.IndexFunc(all, func(it navigation.BreadcrumbItem) bool { return it.ID == id })+1])
		}, navigation.BreadcrumbOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleNavigationMenu() {
	router := ui.NewRouter("/")
	view := func() {
		navigation.NavigationMenu(router, []navigation.NavigationLink{
			{ID: "home", Label: "Home", Path: "/"},
			{ID: "library", Label: "Library", Items: []navigation.NavigationLink{
				{ID: "poems", Label: "Poems", Path: "/library/poems", Description: "Verse of the court"},
			}},
		}, navigation.NavigationMenuOptions{History: true})
		router.View(func(r *ui.Route) { ui.Text(r.Path) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMenubar() {
	wrap := ui.NewSignal(false)
	menus := func() []navigation.MenubarMenu {
		return []navigation.MenubarMenu{
			{ID: "file", Label: "File", Items: []navigation.MenubarItem{
				{ID: "new", Label: "New", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyN}},
				{ID: "export", Label: "Export", Items: []navigation.MenubarItem{{ID: "pdf", Label: "PDF"}}},
			}},
			{ID: "view", Label: "View", Items: []navigation.MenubarItem{
				{ID: "wrap", Label: "Word wrap", Kind: navigation.MenubarCheck, Checked: wrap.Get()},
			}},
		}
	}
	view := func() {
		navigation.Menubar(menus, func(id string) {
			if id == "wrap" {
				wrap.Set(!wrap.Peek())
			}
		}, navigation.MenubarOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCommandPalette() {
	open := ui.NewSignal(false)
	view := func() {
		navigation.CommandPalette(open, []navigation.Command{
			{ID: "new", Label: "New document", Group: "File"},
			{ID: "theme", Label: "Toggle dark mode", Group: "View", Keywords: []string{"night"}},
		}, navigation.CommandPaletteOptions{OnAction: func(id string) { fmt.Println("run", id) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
