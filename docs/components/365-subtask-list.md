# 365 SubtaskList · 子任务列表

## 用途

子任务列表用于项目管理界面。

## 最小示例

```go
subtasks := ui.NewSignalFunc([]project.Subtask{{ID: "one", Title: "Review", Done: true}, {ID: "two", Title: "Ship"}}, nil)
view := func() {
	core.Use(nil, func() {
		project.SubtaskList(subtasks, project.SubtaskListOptions{}).OnChange(func() {
			log.Println("subtasks changed", len(subtasks.Peek()))
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SubtaskList(subs *ui.Signal[[]Subtask], opts SubtaskListOptions) ui.Element

type SubtaskListOptions struct {
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 移动；Space 切换完成；新增输入框 Enter 提交；Alt+上下排序；拖动握柄排序。

## 限制

新增 ID 按 `sub-N` 生成；原有 ID 必须唯一且非空。空白新增内容保留输入。列表虚拟化，最多显示八行高度。
