# 363 TaskItem · 任务行

## 用途

任务行用于项目管理界面。

## 最小示例

```go
task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
view := func() {
	core.Use(nil, func() {
		item := project.TaskItem(task, project.TaskItemOptions{
			OnOpen: func() { log.Println("open", task.Peek().ID) },
		})
		item.OnChange(func() { log.Println("edit", task.Peek().ID) })
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TaskItem(task *ui.Signal[Task], opts TaskItemOptions) ui.Element

type TaskItemOptions struct {
	Members []ProjectMember
	// Today anchors the overdue mark; zero uses the system clock.
	Today core.Date
	// OnOpen runs as the user activates the title.
	OnOpen func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

Tab 在复选框和标题间移动；空格切换完成；Enter 打开；F2 或双击开始编辑；Enter 保存；Escape 取消。

## 限制

任务标题保存时去除首尾空白；空标题保留编辑态。业务字段来自调用方。
