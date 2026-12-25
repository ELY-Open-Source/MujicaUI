# 425 YearView · 年视图

## 用途

十二个月的小日历，每天下方用 1～3 个点表示事件密度，读屏会读出事件数量。

## 最小示例

```go
loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
year := ui.NewSignal(2026)
view := func() {
	datetime.YearView(year, events, datetime.YearViewOptions{Location: loc, OnDay: func(day core.Date) { fmt.Println("go to", day) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func YearView[V ui.ListValue[CalendarEvent]](year *ui.Signal[int], events V, opts YearViewOptions) ui.Element

type YearViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
	// Today is marked; zero uses the system clock.
	Today core.Date
	Label string
	// OnDay gets the day the user activates.
	OnDay func(core.Date)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Version` | `func() int` | 0 | 事件在原切片内被修改时须改变；换新切片会被自动发现。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日：跟随语言或周日、周一、周六。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、今日（底色 + 加粗）、密度点（1～2 项一点、3～5 项两点、6 项以上三点）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnDay`。

## 键盘操作

- Tab 进入日期，←/→ 移动一天，↑/↓ 移动一周，PageUp/PageDown 移动一月，可跨年。
- Enter 选择。

## 限制

- 密度不只靠颜色：用点数区分，并写入标签。
- 时间按调用方给定的 `Location` 计算与显示；夏令时跳过或重复的墙上时间会报告，不自动移动。
