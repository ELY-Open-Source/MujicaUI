# 364 TaskDetailPanel · 任务详情侧栏

## 用途

任务详情侧栏用于项目管理界面。

## 最小示例

```go
statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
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
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TaskDetailPanel(task *ui.Signal[Task], opts TaskDetailPanelOptions) ui.Element

type TaskDetailPanelOptions struct {
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	// Activity builds the caller's activity log below the fields.
	Activity func()
	// Today anchors the due date; zero uses the system clock.
	Today core.Date
	// OnClose runs on Close or Escape.
	OnClose func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnClose`。

由调用方控制侧栏显隐。

## 键盘操作

Tab 在字段间移动；选择框使用方向键和 Enter；Escape 返回关闭事件；子任务 Enter 新增。

## 限制

组件是可嵌入的侧栏内容；容器负责布局与滚动。活动记录通过 `Activity` 插槽构建；外部原地更改后递增 `Version`。
