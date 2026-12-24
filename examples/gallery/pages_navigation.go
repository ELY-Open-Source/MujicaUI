package main

var navigationPages = []page{
	{ID: "059", Name: "Tabs", ZhName: "标签页", Category: "Navigation", Demo: navigationTabsDemo, Code: navigationTabsCode,
		Keys: "Tab enters the tab list at the chosen tab. Left/Right (Up/Down when vertical) choose the next enabled tab, skipping disabled ones and wrapping; Home and End choose the first and last."},
	{ID: "060", Name: "SegmentedControl", ZhName: "分段控件", Category: "Navigation", Demo: navigationSegmentedDemo, Code: navigationSegmentedCode,
		Keys: "One Tab stop. Arrow keys choose the previous or next segment and wrap; Home and End choose the ends."},
	{ID: "061", Name: "Breadcrumb", ZhName: "面包屑", Category: "Navigation", Demo: navigationBreadcrumbDemo, Code: navigationBreadcrumbCode,
		Keys: "Tab moves through the links and the fold button; Enter or Space activates. In the fold menu, Tab moves between items and Escape closes it, returning focus to the button."},
	{ID: "062", Name: "Pagination", ZhName: "分页", Category: "Navigation", Demo: navigationPaginationDemo, Code: navigationPaginationCode,
		Keys: "The page buttons are one Tab stop: Left/Right move, Home/End jump to the ends, Enter or Space goes to the page. The size select opens with Up/Down; the jump field goes on Enter."},
	{ID: "063", Name: "Steps", ZhName: "步骤条", Category: "Navigation", Demo: navigationStepsDemo, Code: navigationStepsCode,
		Keys: "Clickable steps are one Tab stop; arrow keys move between them and Enter or Space goes to the step."},
	{ID: "064", Name: "Sidebar", ZhName: "侧边栏", Category: "Navigation", Demo: navigationSidebarDemo, Code: navigationSidebarCode,
		Keys: "One Tab stop. Up/Down choose the previous or next item, Home/End the ends, typing the first letters of a label jumps to it. Section and group titles open and close with a click."},
	{ID: "065", Name: "NavigationMenu", ZhName: "导航菜单", Category: "Navigation", Demo: navigationMenuDemo, Code: navigationMenuCode,
		Keys: "Left/Right move between top links; Down or Enter opens a group with focus on its first link, Up/Down move inside, Escape closes. Back/Forward also answer Cmd+[ / Cmd+] (Alt+Left/Right off macOS)."},
	{ID: "066", Name: "Menubar", ZhName: "菜单栏", Category: "Navigation", Demo: navigationMenubarDemo, Code: navigationMenubarCode,
		Keys: "Tab reaches the bar; Left/Right move between menus, Down opens one. Up/Down/Home/End move through items, Right opens a submenu (or the next menu), Left closes it, Enter/Space chooses, Escape closes one level."},
	{ID: "067", Name: "Toolbar", ZhName: "工具栏", Category: "Navigation", Demo: navigationToolbarDemo, Code: navigationToolbarCode,
		Keys: "One Tab stop. Left/Right move between actions, Home/End to the ends, Enter or Space runs one. Actions that do not fit move to the » menu at the end."},
	{ID: "068", Name: "CommandPalette", ZhName: "命令面板", Category: "Navigation", Demo: navigationPaletteDemo, Code: navigationPaletteCode,
		Keys: "Cmd+K (Ctrl+K off macOS) opens it with focus in the search. Type to filter, Up/Down choose (wrapping), Enter runs and closes, Escape closes without running."},
}

const navigationTabsCode = `tab := ui.NewSignal("general")
navigation.Tabs(tab, []navigation.Tab{
	{ID: "general", Label: "General", Panel: func() { ui.Text("General settings") }},
	{ID: "fonts", Label: "Fonts", Icon: icons.Must("italic"), Panel: func() { ui.Text("Fonts") }},
	{ID: "archive", Label: "Archive", Disabled: true},
}, navigation.TabsOptions{Label: "Settings"})`

const navigationSegmentedCode = `view := ui.NewSignal("list")
navigation.SegmentedControl(view, []navigation.Segment{
	{ID: "list", Label: "List", Icon: icons.Must("list"), HideLabel: true},
	{ID: "grid", Label: "Grid", Icon: icons.Must("layout-grid"), HideLabel: true},
}, navigation.SegmentedControlOptions{Label: "View"})`

const navigationBreadcrumbCode = `navigation.Breadcrumb(path, func(id string) {
	i := slices.IndexFunc(path.Peek(), func(it navigation.BreadcrumbItem) bool { return it.ID == id })
	path.Set(path.Peek()[:i+1])
}, navigation.BreadcrumbOptions{})`

const navigationPaginationCode = `navigation.Pagination(page, size, navigation.PaginationOptions{Total: func() int { return 420 }, PageSizes: []int{10, 20, 50}, Jump: true}).OnChange(func() {
	load(page.Peek(), size.Peek())
})`

const navigationStepsCode = `current := ui.NewSignal(1)
navigation.Steps(current, []navigation.Step{
	{ID: "account", Title: "Account", Clickable: true},
	{ID: "profile", Title: "Profile", Description: "Name and seal"},
	{ID: "confirm", Title: "Confirm"},
}, navigation.StepsOptions{Label: "Sign-up"})`

const navigationSidebarCode = `selected := ui.NewSignal("inbox")
navigation.Sidebar(selected, []navigation.SidebarSection{
	{ID: "mail", Title: "Mail", Items: []navigation.SidebarItem{
		{ID: "inbox", Label: "Inbox", Icon: icons.Must("inbox"), Count: 3},
		{ID: "folders", Label: "Folders", Items: []navigation.SidebarItem{{ID: "work", Label: "Work", Icon: icons.Must("folder")}}},
	}},
}, navigation.SidebarOptions{})`

const navigationMenuCode = `navigation.NavigationMenu(router, []navigation.NavigationLink{
	{ID: "home", Label: "Home", Path: "/"},
	{ID: "library", Label: "Library", Items: []navigation.NavigationLink{
		{ID: "poems", Label: "Poems", Path: "/library/poems", Description: "Verse of the court"},
	}},
}, navigation.NavigationMenuOptions{History: true})
router.View(func(r *ui.Route) { ui.Text(r.Path()) })`

const navigationMenubarCode = `navigation.Menubar(func() []navigation.MenubarMenu {
	return []navigation.MenubarMenu{
		{ID: "file", Label: "File", Items: []navigation.MenubarItem{
			{ID: "new", Label: "New", Shortcut: navigation.MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyN}},
			{ID: "export", Label: "Export", Items: []navigation.MenubarItem{{ID: "pdf", Label: "PDF"}}},
		}},
		{ID: "view", Label: "View", Items: []navigation.MenubarItem{
			{ID: "wrap", Label: "Word wrap", Kind: navigation.MenubarCheck, Checked: wrap.Get()},
		}},
	}
}, func(id string) {
	if id == "wrap" {
		wrap.Set(!wrap.Peek())
	}
}, navigation.MenubarOptions{})`

const navigationToolbarCode = `navigation.Toolbar(navigation.ToolbarOptions{Label: "Format"}, func() {
	navigation.ToolbarGroup(func() {
		navigation.ToolbarButton("Bold", bold, navigation.ToolbarButtonOptions{Icon: icons.Must("bold")})
		navigation.ToolbarButton("Italic", italic, navigation.ToolbarButtonOptions{Icon: icons.Must("italic")})
	})
	navigation.ToolbarSeparator()
	navigation.ToolbarButton("Copy", copySelection, navigation.ToolbarButtonOptions{Icon: icons.Must("copy"), ShowLabel: true})
})`

const navigationPaletteCode = `navigation.CommandPalette(open, []navigation.Command{
	{ID: "new", Label: "New document", Group: "File"},
	{ID: "theme", Label: "Toggle dark mode", Group: "View", Keywords: []string{"night"}},
}, navigation.CommandPaletteOptions{OnAction: run})`
