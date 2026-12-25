# 051 Calendar · 日历

## 用途

在页面中直接显示一个月份，用于选择单个日期。支持今日标记、不可选日期与周起始日配置。

## 最小示例

```go
day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
view := func() {
	datetime.Calendar(day, datetime.CalendarOptions{WeekStart: datetime.WeekStartMonday}).
		OnChange(func() { fmt.Println("chosen", day.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Calendar(value *ui.Signal[core.Date], opts CalendarOptions) ui.Element

type CalendarOptions struct {
	// Min and Max follow and bound choosable days; nil or zero is open.
	Min, Max func() core.Date
	// DisableDate follows and marks single days that cannot be chosen.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked; zero uses the system clock.
	Today core.Date
	// Label names the calendar for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min` | `func() core.Date` | 零值 | 最早可选日期；零值不限制。 |
| `Max` | `func() core.Date` | 零值 | 最晚可选日期；零值不限制。 |
| `DisableDate` | `func(core.Date) bool` | nil | 返回 true 的日期不可选，显示删除线。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 首列星期：跟随语言（zh-CN 周一、en-US 周日），或 `WeekStartSunday`/`WeekStartMonday`/`WeekStartSaturday`。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期：加粗并在下方绘制菱形。 |
| `Label` | `string` | 内置“日历” | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、按下、聚焦（键盘焦点环）、选中（酒红填充 + 内嵌细框 + 单选语义）、今日（加粗 + 菱形）、不可选（删除线并由 MyGo 置灰）、非本月（弱化文字）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

翻月不触发事件。

## 键盘操作

- Tab：进入日期格，落在已选日期或上次聚焦的日期。
- ←/→：前后一天；↑/↓：前后一周（自动跳过不可选日期，最多 31 天）。
- PageUp/PageDown：上/下一月；Shift+PageUp/PageDown：上/下一年。
- Home/End：本月第一天/最后一天。
- Enter/Space：选择当前日期。

## 限制

- 不可选日期不能获得焦点；若方向键 31 天内找不到可选日期，视图会翻页但焦点停在原处。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
