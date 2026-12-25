# 428 EventPopover · 事件浮层

## 用途

在锚点旁显示事件摘要：时间、地点、重复、参与者与提醒，并提供编辑与删除入口。

## 最小示例

```go
loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
open := ui.NewSignal(false)
view := func() {
	chip := datetime.EventChip(ev.Get, func() { open.Set(true) }, datetime.EventChipOptions{Location: loc})
	datetime.EventPopover(chip, open, ev.Get, datetime.EventPopoverOptions{Location: loc, OnDelete: func() { fmt.Println("delete", ev.Peek().ID) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EventPopover(anchor ui.Element, open *ui.Signal[bool], ev func() CalendarEvent, opts EventPopoverOptions)

type EventPopoverOptions struct {
	// Location is the zone times show in; required.
	Location *time.Location
	Hour12   bool
	// ReadOnly follows and hides the edit and delete actions; nil is false.
	ReadOnly func() bool
	// Disabled follows and keeps the popover closed; nil is false.
	Disabled func() bool
	// OnEdit runs on a click on Edit, which closes the popover.
	OnEdit func()
	// OnDelete runs on a click on Delete, which closes the popover.
	OnDelete func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `ReadOnly` | `func() bool` | false | 隐藏编辑与删除。 |
| `Disabled` | `func() bool` | false | 禁用：不响应点击、拖动与快捷键，弹层随之关闭。 |

## 状态

打开（160 ms 淡入，减少动画时直接显示）、只读、禁用（自动关闭）。

## 事件

交互动作由选项中的回调处理：`OnEdit`、`OnDelete`。

## 键盘操作

- Tab 到达关闭、删除与编辑；Escape 或点击外部关闭。

## 限制

- 浮层尺寸受窗口限制，内容超出时滚动。
