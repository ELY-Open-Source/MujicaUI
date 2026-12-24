package main

const overlayCategory = "Overlays"

var overlayPages = []page{
	{ID: "081", Name: "Dialog", ZhName: "对话框", Category: overlayCategory, Demo: dialogDemo, Code: dialogCode,
		Keys: "Tab / Shift+Tab 在对话框内循环；Escape 关闭（可关闭此规则）；关闭后焦点回到触发按钮。"},
	{ID: "082", Name: "AlertDialog", ZhName: "警示对话框", Category: overlayCategory, Demo: alertDialogDemo, Code: alertDialogCode,
		Keys: "打开时焦点在取消；Enter 只触发聚焦的按钮，输入框中的 Enter 不确认；Escape 等同取消；点击遮罩无效。"},
	{ID: "083", Name: "Drawer", ZhName: "抽屉", Category: overlayCategory, Demo: drawerDemo, Code: drawerCode,
		Keys: "模态：焦点限制在抽屉内并在关闭后恢复；Escape 关闭。非模态：窗口仍可操作，Escape 关闭。"},
	{ID: "084", Name: "Popover", ZhName: "弹出框", Category: overlayCategory, Demo: popoverDemo, Code: popoverCode,
		Keys: "Tab 从锚点进入弹层；Escape 或外部点击关闭并把焦点还给锚点。"},
	{ID: "085", Name: "Tooltip", ZhName: "文字提示", Category: overlayCategory, Demo: tooltipDemo, Code: tooltipCode,
		Keys: "键盘聚焦或悬停超过延迟后显示；Escape 隐藏；移开或失焦隐藏。"},
	{ID: "086", Name: "HoverCard", ZhName: "悬停卡片", Category: overlayCategory, Demo: hoverCardDemo, Code: hoverCardCode,
		Keys: "键盘聚焦锚点后显示，Tab 进入卡片；Escape 关闭。"},
	{ID: "087", Name: "DropdownMenu", ZhName: "下拉菜单", Category: overlayCategory, Demo: dropdownMenuDemo, Code: dropdownMenuCode,
		Keys: "Enter / Space / ↓ 打开；↑↓ Home End 移动；→ 打开子菜单，← 关闭；Enter 选择；Escape 关闭最上层；Tab 在任一层关闭整个菜单。"},
	{ID: "088", Name: "ContextMenu", ZhName: "右键菜单", Category: overlayCategory, Demo: contextMenuDemo, Code: contextMenuCode,
		Keys: "右键在指针处打开；焦点在区域内时按 Menu 键或 Shift+F10 在区域下方打开；其余按键同下拉菜单。"},
	{ID: "089", Name: "Popconfirm", ZhName: "气泡确认", Category: overlayCategory, Demo: popconfirmDemo, Code: popconfirmCode,
		Keys: "打开后焦点在确认（Danger 时在取消）；Enter 触发聚焦的按钮；Escape 或外部点击取消。"},
	{ID: "090", Name: "Overlay", ZhName: "覆盖层", Category: overlayCategory, Demo: overlayDemo, Code: overlayCode,
		Keys: "Escape 关闭；模态时焦点限制在覆盖层内，点击遮罩关闭。"},
}

const dialogCode = `open := ui.NewSignal(true)
name := ui.NewSignal("Ophelia")
view := func() {
	core.Use(nil, func() {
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
			ui.TextInput(name)
		})
	})
}
ui.Render(view, 400, 300, 1)`

const alertDialogCode = `open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		input.Button("Delete archive", func() { open.Set(true) },
			input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
		overlay.AlertDialog(open, overlay.AlertDialogOptions{
			Title:       func() string { return "Delete the archive?" },
			Description: func() string { return "Twelve letters will be destroyed." },
			ConfirmText: func() string { return "archive" },
			OnAction:    func(id string) { fmt.Println("deleted") },
		})
	})
}
ui.Render(view, 400, 300, 1)`

const drawerCode = `open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		input.Button("Filters", func() { open.Set(true) }, input.ButtonOptions{})
		overlay.Drawer(open, overlay.DrawerOptions{Title: func() string { return "Filters" }, Side: overlay.DrawerRight, Size: 320}, func() {
			ui.Text("Guests are placed by rank.")
		})
	})
}
ui.Render(view, 400, 300, 1)`

const popoverCode = `open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		b := input.Button("Guests", func() { open.Set(!open.Peek()) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		overlay.Popover(b, open, overlay.PopoverOptions{Title: func() string { return "Guest list" }}, func() {
			ui.Text("Twelve guests confirmed.")
		})
	})
}
ui.Render(view, 400, 300, 1)`

const tooltipCode = `view := func() {
	core.Use(nil, func() {
		b := input.Button("Seal", seal, input.ButtonOptions{})
		overlay.Tooltip(b, "Seal the letter with wax", overlay.TooltipOptions{})
	})
}
ui.Render(view, 400, 300, 1)`

const hoverCardCode = `view := func() {
	core.Use(nil, func() {
		b := input.Button("Lady Sakiko", profile, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		overlay.HoverCard(b, overlay.HoverCardOptions{}, func() {
			ui.Text("Keyboardist of the court.")
		})
	})
}
ui.Render(view, 400, 300, 1)`

const dropdownMenuCode = `pinned := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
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
	})
}
ui.Render(view, 400, 300, 1)`

const contextMenuCode = `view := func() {
	core.Use(nil, func() {
		row := ui.Row().Style(s.Padding(12)).Children(func() {
			ui.Text("Letter to the Countess")
		})
		overlay.ContextMenu(row, overlay.ContextMenuOptions{}, func(m *overlay.PopupMenu) {
			m.Item("Reply", overlay.PopupMenuItemOptions{}, func() { fmt.Println("reply") })
			m.Item("Delete", overlay.PopupMenuItemOptions{}, func() { fmt.Println("delete") })
		})
	})
}
ui.Render(view, 400, 300, 1)`

const popconfirmCode = `open := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
		b := input.Button("Archive", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		overlay.Popconfirm(b, open, overlay.PopconfirmOptions{
			Title:    func() string { return "Archive this letter?" },
			OnAction: func(id string) { fmt.Println("archived") },
		})
	})
}
ui.Render(view, 400, 300, 1)`

const overlayCode = `open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		overlay.Overlay(open, overlay.OverlayOptions{Place: overlay.OverlayBottomRight, Label: "Now playing"}, func() {
			ui.Text("Symbol I: △")
		})
	})
}
ui.Render(view, 400, 300, 1)`
