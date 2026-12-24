package main

const projectsCategory = "Projects"

var projectsPages = append(append(projectsTaskPages, projectsFieldPages...), projectsTimePages...)

var projectsTaskPages = []page{
	{ID: "361", Name: "KanbanBoard", ZhName: "任务看板", Category: projectsCategory, Demo: projectsDemoKanbanBoard, Keys: "Tab 聚焦卡片；Enter/Space 打开；Alt+左右跨列；Alt+上下排序；可拖放到卡片之前或列末。", Code: `statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
view := func() {
	core.Use(nil, func() {
		project.KanbanBoard(tasks, project.KanbanBoardOptions{
			Columns: func() []project.KanbanColumn {
				return []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}
			}, Statuses: statuses,
			OnMove: func(move project.KanbanMove) { log.Println("move", move.ID, move.To, move.Index) },
			OnOpen: func(id string) { log.Println("open", id) },
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "362", Name: "TaskList", ZhName: "任务列表", Category: projectsCategory, Demo: projectsDemoTaskList, Keys: "Tab 在筛选器和任务控件间移动；空格切换完成；Enter 打开；F2 编辑标题。", Code: `statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
filter := ui.NewSignal(project.TaskShowAll)
view := func() {
	core.Use(nil, func() {
		project.TaskList(tasks, filter, project.TaskListOptions{
			GroupBy:  func() project.TaskGrouping { return project.TaskGroupStatus },
			Statuses: statuses,
			OnEdit:   func(id string) { log.Println("edit", id) },
			OnOpen:   func(id string) { log.Println("open", id) },
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "363", Name: "TaskItem", ZhName: "任务行", Category: projectsCategory, Demo: projectsDemoTaskItem, Keys: "Tab 在复选框和标题间移动；空格切换完成；Enter 打开；F2 或双击开始编辑；Enter 保存；Escape 取消。", Code: `task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
view := func() {
	core.Use(nil, func() {
		item := project.TaskItem(task, project.TaskItemOptions{
			OnOpen: func() { log.Println("open", task.Peek().ID) },
		})
		item.OnChange(func() { log.Println("edit", task.Peek().ID) })
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "364", Name: "TaskDetailPanel", ZhName: "任务详情侧栏", Category: projectsCategory, Demo: projectsDemoTaskDetailPanel, Keys: "Tab 在字段间移动；选择框使用方向键和 Enter；Escape 返回关闭事件；子任务 Enter 新增。", Code: `statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
view := func() {
	core.Use(nil, func() {
		panel := project.TaskDetailPanel(task, project.TaskDetailPanelOptions{
			Statuses: statuses,
			Activity: func() { ui.Text("Release planned") },
			OnClose:  func() { log.Println("close", task.Peek().ID) },
		})
		panel.OnChange(func() { log.Println("task edited", task.Peek().ID) })
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "365", Name: "SubtaskList", ZhName: "子任务列表", Category: projectsCategory, Demo: projectsDemoSubtaskList, Keys: "Tab 移动；Space 切换完成；新增输入框 Enter 提交；Alt+上下排序；拖动握柄排序。", Code: `subtasks := ui.NewSignalFunc([]project.Subtask{{ID: "one", Title: "Review", Done: true}, {ID: "two", Title: "Ship"}}, nil)
view := func() {
	core.Use(nil, func() {
		project.SubtaskList(subtasks, project.SubtaskListOptions{}).OnChange(func() {
			log.Println("subtasks changed", len(subtasks.Peek()))
		})
	})
}
ui.Render(view, 1000, 700, 1)`},
	{ID: "368", Name: "SprintBoard", ZhName: "迭代看板", Category: projectsCategory, Demo: projectsDemoSprintBoard, Keys: "看板卡片支持 Tab、Enter/Space、Alt+方向键与拖放。", Code: `statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
sprint := project.Sprint{Name: "Release sprint", Goal: "Ship", Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}}
view := func() {
	core.Use(nil, func() {
		project.SprintBoard(sprint, tasks, project.SprintBoardOptions{Board: project.KanbanBoardOptions{
			Columns: func() []project.KanbanColumn {
				return []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}
			}, Statuses: statuses,
			OnMove: func(move project.KanbanMove) { log.Println("move", move.ID, move.To) },
			OnOpen: func(id string) { log.Println("open", id) },
		}})
	})
}
ui.Render(view, 1000, 700, 1)`},
}
