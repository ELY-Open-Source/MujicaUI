# 421 CalendarMonthView · 月视图

## 用途

按月显示事件格。每天最多显示若干行事件，其余折叠为“+N”，点击后在浮层中列出；事件可拖到其他日期改期。同一天时间重叠的事件并排放在同一行。

## 最小示例

```go
loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
month := ui.NewSignal(datetime.YearMonth{Year: 2026, Month: time.October})
view := func() {
	datetime.CalendarMonthView(month, events, datetime.CalendarMonthViewOptions{Location: loc,
		OnEventChange: func(ch datetime.CalendarChange) { fmt.Println("move", ch.ID, "to", ch.Start) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CalendarMonthView[V ui.ListValue[CalendarEvent]](month *ui.Signal[YearMonth], events V, opts CalendarMonthViewOptions) ui.Element

type CalendarMonthViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
	// MaxPerDay is rows shown before "+N"; zero means 3.
	MaxPerDay int
	// Today is marked; zero uses the system clock.
	Today  core.Date
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
	// OnEventChange gets the move the user makes; the caller applies it to its events.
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
| `MaxPerDay` | `int` | 0（即 3） | 每天显示的事件行数，超出部分折叠为“+N”。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦（焦点环）、今日（圆形底色 + 加粗）、非本月（弱化）、拖动经过的日期（选中底色 + 内嵌框）、禁用；改期失败时下方显示错误。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnEventChange`、`OnDay`。

## 键盘操作

- Tab 到达日期数字与事件块，方向键在其间移动。
- Enter 或 Space 打开事件或选择日期。
- 事件块上 Alt+←/→ 移动一天，Alt+↑/↓ 移动一周。
- Escape 关闭“+N”浮层。

## 限制

- 拖动改期使用 MyGo 的 `Drag`/`Drop`；拖动预览是 MyGo 绘制的元素副本。
- 时间按调用方给定的 `Location` 计算与显示；夏令时跳过或重复的墙上时间会报告，不自动移动。
- 事件由调用方持有：视图只通过 `OnEventChange` 报告移动、调整与新建，由调用方写回数据。
