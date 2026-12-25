# 423 CalendarDayView · 日视图

## 用途

单日时间网格；重叠事件按列并排，交互与周视图相同。

## 最小示例

```go
loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
view := func() {
	datetime.CalendarDayView(day, events, datetime.CalendarDayViewOptions{Location: loc, OnOpen: func(id string) { fmt.Println("open", id) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CalendarDayView[V ui.ListValue[CalendarEvent]](day *ui.Signal[core.Date], events V, opts CalendarDayViewOptions) ui.Element

type CalendarDayViewOptions struct {
	// Location is the zone the day is cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version func() int
	// SlotMinutes is the grid step; zero means 30.
	SlotMinutes int
	// Today is marked; zero uses the system clock.
	Today core.Date
	// Now places the current-time line; zero uses the system clock.
	Now    time.Time
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
	// OnEventChange gets the move, resize or creation the user makes; the caller applies it to its events.
	OnEventChange func(CalendarChange)
	// OnDay gets the day the user activates.
	OnDay func(core.Date)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Version` | `func() int` | 0 | 事件在原切片内被修改时须改变；换新切片会被自动发现。 |
| `SlotMinutes` | `int` | 0（即 30） | 拖动与键盘的时间格长度，须整除一小时。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Now` | `time.Time` | 零值（系统时钟） | 当前时间线的位置。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

同周视图。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnEventChange`、`OnDay`。

## 键盘操作

- 同周视图。

## 限制

- 与周视图共用网格实现。
- 时间按调用方给定的 `Location` 计算与显示；夏令时跳过或重复的墙上时间会报告，不自动移动。
- 事件由调用方持有：视图只通过 `OnEventChange` 报告移动、调整与新建，由调用方写回数据。
