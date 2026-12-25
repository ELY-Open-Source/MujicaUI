# 424 AgendaView · 日程列表

## 用途

按日分组的日程列表，日期标题在滚动时固定在顶部；只构建可见行，适合大量事件。

## 最小示例

```go
loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
from := core.Date{Year: 2026, Month: time.October, Day: 12}
view := func() {
	datetime.AgendaView(events, datetime.AgendaViewOptions{Location: loc,
		From:   func() core.Date { return from },
		Days:   func() int { return 14 },
		OnOpen: func(id string) { fmt.Println("open", id) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AgendaView[V ui.ListValue[CalendarEvent]](events V, opts AgendaViewOptions) ui.Element

type AgendaViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version func() int
	// From follows and is the first day listed; nil or zero means today.
	From func() core.Date
	// Days follows and is how many days are listed; nil or zero means 30.
	Days func() int
	// Today is marked; zero uses the system clock.
	Today  core.Date
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Version` | `func() int` | 0 | 事件在原切片内被修改时须改变；换新切片会被自动发现。 |
| `From` | `func() core.Date` | 零值（今天） | 列表的第一天。 |
| `Days` | `func() int` | 0（即 30） | 列出的天数。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、今日标题（强调色 + “今天”）、空状态、禁用。

## 事件

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

- Tab 进入列表，↑/↓ 在事件间移动，Enter 打开。

## 限制

- 跨越多天的事件在每一天下各列一次。
- 时间按调用方给定的 `Location` 计算与显示；夏令时跳过或重复的墙上时间会报告，不自动移动。
