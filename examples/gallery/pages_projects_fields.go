package main

var projectsFieldPages = []page{
	{ID: "369", Name: "BurndownChart", ZhName: "燃尽图", Category: projectsCategory, Demo: projectsDemoBurndownChart, Keys: "Tab 聚焦图例与图表；Space 切换图例；方向键逐日读取；Home/End 首尾；Escape 清除读数。", Code: `remaining := []float64{40, 32, 25, 18}
opts := project.BurndownChartOptions{Frame: chart.ChartFrame{
	Label:    "Release burndown",
	OnPoint:  func(i int) { log.Println("point", i) },
	OnToggle: func(name string) { log.Println("series", name) },
	OnRetry:  func() { log.Println("retry") },
}, Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}, Total: 40}
view := func() {
	core.Use(nil, func() {
		project.BurndownChart(remaining, opts)
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "370", Name: "PriorityIndicator", ZhName: "优先级指示", Category: projectsCategory, Demo: projectsDemoPriorityIndicator, Keys: "静态展示，通过无障碍名称读取完整等级。", Code: `priority := ui.NewSignal(project.PriorityHigh)
view := func() {
	core.Use(nil, func() {
		project.PriorityIndicator(priority.Get, project.PriorityIndicatorOptions{})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "371", Name: "StatusSelect", ZhName: "状态选择", Category: projectsCategory, Demo: projectsDemoStatusSelect, Keys: "Enter/Space 或上下键打开；上下、Home/End 定位；Enter 确认；Escape 关闭。", Code: `statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
value := ui.NewSignal("todo")
view := func() {
	core.Use(nil, func() {
		project.StatusSelect(value, statuses, project.StatusSelectOptions{}).OnChange(func() {
			log.Println("status", value.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "372", Name: "AssigneePicker", ZhName: "负责人选择", Category: projectsCategory, Demo: projectsDemoAssigneePicker, Keys: "Enter/Space 打开；输入搜索；下键进入选项；Space/Enter 勾选；Backspace 移除最后一项；Escape 关闭。", Code: `members := []project.ProjectMember{{ID: "ann", Name: "Ann"}, {ID: "ben", Name: "Ben"}}
ids := ui.NewSignalFunc([]string{"ann"}, nil)
view := func() {
	core.Use(nil, func() {
		project.AssigneePicker(ids, members, project.AssigneePickerOptions{Max: 2}).OnChange(func() {
			log.Println("assignees", ids.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "373", Name: "DueDatePicker", ZhName: "截止日期选择", Category: projectsCategory, Demo: projectsDemoDueDatePicker, Keys: "Tab 到快捷项、日期输入与日历按钮；Enter 选择；日历方向键移动；Escape 关闭。", Code: `due := ui.NewSignal(core.Date{})
view := func() {
	core.Use(nil, func() {
		picker, _ := project.DueDatePicker(due, project.DueDatePickerOptions{})
		picker.OnChange(func() { log.Println("due", due.Peek()) })
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "374", Name: "LabelManager", ZhName: "标签管理", Category: projectsCategory, Demo: projectsDemoLabelManager, Keys: "Tab 移动；Space 勾选；新增输入 Enter 创建；编辑颜色按钮打开编辑；Enter 保存名称；Escape 结束编辑。", Code: `labels := ui.NewSignalFunc([]project.TaskLabel{{ID: "ui", Name: "UI", Color: datetime.EventInfo}}, nil)
selected := ui.NewSignalFunc([]string{}, nil)
view := func() {
	core.Use(nil, func() {
		project.LabelManager(labels, selected, project.LabelManagerOptions{}).OnChange(func() {
			log.Println("labels changed", len(labels.Peek()), selected.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
}
