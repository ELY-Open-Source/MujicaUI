# 420 SnoozePicker 稍后提醒

## 用途

选择快捷提醒时间，或通过日期时间输入设定自定义提醒。

## 最小示例

```go
until := ui.NewSignal(time.Time{})
view := func() {
	messaging.SnoozePicker(until, messaging.SnoozePickerOptions{}).OnChange(func() {
		_ = until.Peek() // hide the mail until then
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SnoozePicker(until *ui.Signal[time.Time], opts SnoozePickerOptions) ui.Element

type SnoozePickerOptions struct {
	// Location is the user's time zone; nil means local.
	Location *time.Location
	// MorningHour follows; nil or zero means 9, valid values are 0–23.
	MorningHour func() int
	// Now defaults to the window's clock.
	Now time.Time
}
```

`until *time.Time` 保存提醒时间。`SnoozeChoices` 的 morning 参数直接接受 0–23。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入；上下方向键选择快捷项；Enter / Space 激活；自定义时间沿用 DateTimePicker 的输入、确认和取消操作。

## 限制

组件返回时间，提醒调度与邮件隐藏由调用方处理；本地日期按日历构造以保留夏令时后的早晨时刻。
