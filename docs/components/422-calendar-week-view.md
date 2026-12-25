# 422 CalendarWeekView · 周视图

## 用途

一周的时间网格，顶部为全天行。在空白处拖动新建事件，拖动事件块移动，拖动底边调整时长；重叠事件按列并排。

## 最小示例

```go
loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
week := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
view := func() {
	datetime.CalendarWeekView(week, events, datetime.CalendarWeekViewOptions{Location: loc, SlotMinutes: 15, OnEventChange: func(ch datetime.CalendarChange) {
		if ch.Kind == datetime.CalendarCreate {
			fmt.Println("new event", ch.Start, ch.End)
		}
	}})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CalendarWeekView[V ui.ListValue[CalendarEvent]](week *ui.Signal[core.Date], events V, opts CalendarWeekViewOptions) ui.Element

type CalendarWeekViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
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
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日：跟随语言或周日、周一、周六。 |
| `SlotMinutes` | `int` | 0（即 30） | 拖动与键盘的时间格长度，须整除一小时。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Now` | `time.Time` | 零值（系统时钟） | 当前时间线的位置。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦列（时间格光标：选中底色 + 内嵌框）、拖动中（新建区域虚线框、被拖事件内嵌框）、今日表头、当前时间线、禁用；无法表示的时间显示错误。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnEventChange`、`OnDay`。

## 键盘操作

- Tab 聚焦某一天的列，↑/↓ 移动时间格光标，Enter 新建一格长的事件。
- 事件块上 Alt+↑/↓ 按格移动，Alt+←/→ 移动一天，Alt+Shift+↑/↓ 调整结束时间。

## 限制

- 调整时长的底边手柄只有 6 DIP 高，低于 28 DIP 命中区域要求；同样的操作可用事件块上的 Alt+Shift+↑/↓ 完成。
- 网格高 24 小时，默认滚动到 8:00；跨越 24 小时以上的事件放在全天行。
- 时间按墙上时间排布，夏令时当天的重复或缺失小时不改变格高。
- 时间按调用方给定的 `Location` 计算与显示；夏令时跳过或重复的墙上时间会报告，不自动移动。
- 事件由调用方持有：视图只通过 `OnEventChange` 报告移动、调整与新建，由调用方写回数据。
