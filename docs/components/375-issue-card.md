# 375 IssueCard · 任务卡片

## 用途

任务卡片用于项目管理界面。

## 最小示例

```go
statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
view := func() {
	core.Use(nil, func() {
		project.IssueCard(task.Get, project.IssueCardOptions{
			Statuses: statuses,
			OnOpen:   func() { log.Println("open", task.Peek().ID) },
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IssueCard(task func() Task, opts IssueCardOptions) ui.Element

type IssueCardOptions struct {
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	// Selected follows and marks the card; nil is unselected.
	Selected func() bool
	// OnOpen runs as the user activates the card.
	OnOpen func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

Tab 聚焦；Enter/Space 激活。

## 限制

长标题最多两行；头像组折叠到三个；字段与关联数据由调用方提供。
