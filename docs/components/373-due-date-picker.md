# 373 DueDatePicker · 截止日期选择

## 用途

截止日期选择用于项目管理界面。

## 最小示例

```go
due := ui.NewSignal(core.Date{})
view := func() {
	core.Use(nil, func() {
		picker, _ := project.DueDatePicker(due, project.DueDatePickerOptions{})
		picker.OnChange(func() { log.Println("due", due.Peek()) })
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DueDatePicker(value *ui.Signal[core.Date], opts DueDatePickerOptions) (root, in ui.Element)

type DueDatePickerOptions struct {
	// Done follows and stops a past date from showing as overdue.
	Done      func() bool
	WeekStart datetime.WeekStart
	// Today anchors shortcuts and overdue marks; zero uses today.
	Today core.Date
	Label string
}
```

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到快捷项、日期输入与日历按钮；Enter 选择；日历方向键移动；Escape 关闭。

## 限制

零日期表示清空；Next week 选择下一个周起始日。`Done` 让已完成任务显示普通日期。
