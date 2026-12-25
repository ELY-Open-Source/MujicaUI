# 361 KanbanBoard · 任务看板

## 用途

任务看板用于项目管理界面。

## 最小示例

```go
statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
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
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func KanbanBoard(tasks *ui.Signal[[]Task], opts KanbanBoardOptions) ui.Element

type KanbanBoardOptions struct {
	// Columns follows.
	Columns  func() []KanbanColumn
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	Label    string
	// OnMove runs after a card moves.
	OnMove func(move KanbanMove)
	// OnOpen runs as the user activates a card.
	OnOpen func(id string)
}
```

`Columns` 至少一列；`Statuses` 提供其状态；`Members`、`Labels` 解析关联 ID。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnMove`、`OnOpen`。

## 键盘操作

Tab 聚焦卡片；Enter/Space 打开；Alt+左右跨列；Alt+上下排序；可拖放到卡片之前或列末。

## 限制

修改原切片任务时递增 `Version`。列按 `Columns` 顺序排列；`WIP=0` 表示自由容量。网络与持久化由调用方处理。
