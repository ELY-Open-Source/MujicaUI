package navigation_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func ExampleTabs() {
	tab := ui.NewSignal("general")
	view := func() {
		navigation.Tabs(tab, []navigation.Tab{
			{ID: "general", Label: "General", Panel: func() { ui.Text("General settings") }},
			{ID: "fonts", Label: "Fonts", Icon: icons.Must("italic"), Panel: func() { ui.Text("Fonts") }},
			{ID: "archive", Label: "Archive", Disabled: true},
		}, navigation.TabsOptions{Label: "Settings"}).OnChange(func() { fmt.Println("tab", tab.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSegmentedControl() {
	shown := ui.NewSignal("list")
	view := func() {
		navigation.SegmentedControl(shown, []navigation.Segment{
			{ID: "list", Label: "List", Icon: icons.Must("list"), HideLabel: true},
			{ID: "grid", Label: "Grid", Icon: icons.Must("layout-grid"), HideLabel: true},
		}, navigation.SegmentedControlOptions{Label: "View"}).OnChange(func() { fmt.Println("view", shown.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePagination() {
	page, size := ui.NewSignal(1), ui.NewSignal(20)
	view := func() {
		navigation.Pagination(page, size, navigation.PaginationOptions{
			Total: func() int { return 420 }, PageSizes: []int{10, 20, 50}, Jump: true,
		}).OnChange(func() { fmt.Println("load page", page.Peek(), "of size", size.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSteps() {
	current := ui.NewSignal(1)
	view := func() {
		navigation.Steps(current, []navigation.Step{
			{ID: "account", Title: "Account", Clickable: true},
			{ID: "profile", Title: "Profile", Description: "Name and seal"},
			{ID: "confirm", Title: "Confirm"},
		}, navigation.StepsOptions{Label: "Sign-up"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSidebar() {
	selected := ui.NewSignal("inbox")
	view := func() {
		navigation.Sidebar(selected, []navigation.SidebarSection{
			{ID: "mail", Title: "Mail", Items: []navigation.SidebarItem{
				{ID: "inbox", Label: "Inbox", Icon: icons.Must("inbox"), Count: 3},
				{ID: "folders", Label: "Folders", Items: []navigation.SidebarItem{{ID: "work", Label: "Work", Icon: icons.Must("folder")}}},
			}},
		}, navigation.SidebarOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleToolbar() {
	bold, italic := func() { fmt.Println("bold") }, func() { fmt.Println("italic") }
	view := func() {
		navigation.Toolbar(navigation.ToolbarOptions{Label: "Format"}, func() {
			navigation.ToolbarGroup(func() {
				navigation.ToolbarButton("Bold", bold, navigation.ToolbarButtonOptions{Icon: icons.Must("bold")})
				navigation.ToolbarButton("Italic", italic, navigation.ToolbarButtonOptions{Icon: icons.Must("italic")})
			})
			navigation.ToolbarSeparator()
			navigation.ToolbarButton("Copy", func() { fmt.Println("copy") }, navigation.ToolbarButtonOptions{Icon: icons.Must("copy"), ShowLabel: true})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
