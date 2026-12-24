package main

var layoutPages = []page{
	{ID: "001", Name: "AppShell", ZhName: "应用外壳", Category: "Layout", Demo: layoutAppShellDemo, Code: layoutAppShellCode,
		Keys: "Cmd/Ctrl+B or the toggle button folds the sidebar. Tab moves between the toggle, the sidebar and the content; arrows, Page Up/Down, Home and End scroll the focused region."},
	{ID: "002", Name: "TitleBar", ZhName: "标题栏", Category: "Layout", Demo: layoutTitleBarDemo, Code: layoutTitleBarCode,
		Keys: "Tools in the slots take Tab and Enter/Space as usual. Dragging the empty bar moves the window; double-click zooms it."},
	{ID: "003", Name: "StatusBar", ZhName: "状态栏", Category: "Layout", Demo: layoutStatusBarDemo, Code: layoutStatusBarCode,
		Keys: "Tab reaches action items and the +N button; Enter or Space activates them. +N opens the folded items, Tab moves through them, Escape closes the list. Plain status text is not a tab stop."},
	{ID: "004", Name: "Container", ZhName: "容器", Category: "Layout", Demo: layoutContainerDemo, Code: layoutContainerCode,
		Keys: "None: Container never takes the focus."},
	{ID: "005", Name: "Stack", ZhName: "堆叠", Category: "Layout", Demo: layoutStackDemo, Code: layoutStackCode,
		Keys: "None: Stack never takes the focus; Tab follows the children's order."},
	{ID: "006", Name: "Grid", ZhName: "网格", Category: "Layout", Demo: layoutGridDemo, Code: layoutGridCode,
		Keys: "None: Grid never takes the focus; Tab follows the build order."},
	{ID: "007", Name: "ScrollArea", ZhName: "滚动区域", Category: "Layout", Demo: layoutScrollAreaDemo, Code: layoutScrollAreaCode,
		Keys: "When the content overflows, Tab focuses the area; arrows scroll by a line, Page Up/Down and Space by a page, Home and End to the ends."},
	{ID: "008", Name: "SplitPane", ZhName: "分栏", Category: "Layout", Demo: layoutSplitPaneDemo, Code: layoutSplitPaneCode,
		Keys: "Tab focuses the divider. Left/Right (Up/Down when vertical) move it by 4 units, Home and End to the limits, Enter folds the collapsible pane; an arrow past its minimum folds it, the opposite arrow opens it."},
	{ID: "009", Name: "AspectRatio", ZhName: "宽高比", Category: "Layout", Demo: layoutAspectRatioDemo, Code: layoutAspectRatioCode,
		Keys: "None: AspectRatio never takes the focus."},
	{ID: "010", Name: "Divider", ZhName: "分隔线", Category: "Layout", Demo: layoutDividerDemo, Code: layoutDividerCode,
		Keys: "None: Divider and its ornament never take the focus."},
}

const layoutAppShellCode = `collapsed := ui.NewSignal(false)
layout.AppShell(collapsed, layout.AppShellOptions{
	TitleBar: func() { layout.TitleBar("Court Records", layout.TitleBarOptions{}) },
	Sidebar:  func() { ui.Text("Chronicles") },
	Content:  func() { ui.Text("The Grand Hall") },
})`

const layoutTitleBarCode = `layout.TitleBar("Court Records", layout.TitleBarOptions{
	Trailing: func() {
		input.Button("Share", share, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
	},
})`

const layoutStatusBarCode = `layout.StatusBar(layout.StatusBarOptions{
	Left: func() []layout.StatusItem {
		return []layout.StatusItem{{ID: "sync", Text: "Syncing", ShowProgress: true, Progress: 0.4}}
	},
	Right: func() []layout.StatusItem {
		return []layout.StatusItem{{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true}}
	},
	OnAction: func(id string) {
		if id == "bell" {
			opened++
		}
	},
})`

const layoutContainerCode = `layout.Container(layout.ContainerOptions{MaxWidth: 320, Center: true}, func() {
	ui.Text("A centered column of prose.")
})`

const layoutStackCode = `layout.Stack(layout.StackOptions{Horizontal: true, Gap: layout.SpaceM}, func() {
	input.Button("Save", save, input.ButtonOptions{})
	ui.Show(showDraft, func() {
		input.Button("Draft", draft, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	})
	input.Button("Cancel", cancel, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
})`

const layoutGridCode = `layout.Grid(layout.GridOptions{Columns: []s.Track{s.Fixed(96), s.Fr(1)}}, func() {
	layout.GridCell(layout.GridCellOptions{ColumnSpan: -1}, func() { ui.Text("Header") })
	ui.Text("Name")
	ui.Text("Ada")
})`

const layoutScrollAreaCode = `offset := ui.NewScrollState()
layout.ScrollArea(offset, layout.ScrollAreaOptions{Label: "Log"}, func() {
	for range 50 {
		ui.Text("A line of the log")
	}
}).Style(s.Height(200))`

const layoutSplitPaneCode = `split := ui.NewSignal(layout.SplitPaneState{Size: 160})
layout.SplitPane(split, layout.SplitPaneOptions{MinFirst: 120, Collapsible: layout.SplitPaneFirst},
	func() { ui.Text("Files") },
	func() { ui.Text("Editor") },
).Style(s.Width(s.Fill), s.Height(s.Fill))`

const layoutAspectRatioCode = `ui.Box().Style(s.Size(320, 240)).Children(func() {
	layout.AspectRatio(layout.AspectRatioOptions{Ratio: 16.0 / 9}, func() {
		ui.Text("16 : 9")
	})
})`

const layoutDividerCode = `ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
	layout.Divider(layout.DividerOptions{Ornament: true})
	layout.Divider(layout.DividerOptions{Label: "Chapter II"})
})`
