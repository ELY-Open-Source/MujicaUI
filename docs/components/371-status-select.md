# 371 StatusSelect · 状态选择

## 用途

状态选择用于项目管理界面。

## 最小示例

```go
statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
value := ui.NewSignal("todo")
view := func() {
	core.Use(nil, func() {
		project.StatusSelect(value, statuses, project.StatusSelectOptions{}).OnChange(func() {
			log.Println("status", value.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func StatusSelect(value *ui.Signal[string], statuses []WorkflowStatus, opts StatusSelectOptions) ui.Element

type StatusSelectOptions struct {
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter/Space 或上下键打开；上下、Home/End 定位；Enter 确认；Escape 关闭。

## 限制

状态 ID 唯一且非空；当前值须属于状态列表。状态按五个工作流阶段分组。
