# 056 DateTimePicker · 日期时间选择器

## 用途

在调用方指定的时区中编辑日期和时间，确认后写入 `time.Time`。

## 最小示例

```go
tokyo, err := time.LoadLocation("Asia/Tokyo")
if err != nil {
	panic(err)
}
meeting := ui.NewSignal(time.Time{})
view := func() {
	opts := datetime.DateTimePickerOptions{Label: "Meeting", Location: tokyo, MinuteStep: 15}
	datetime.DateTimePicker(meeting, opts).OnChange(func() { fmt.Println("meeting", meeting.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DateTimePicker(value *ui.Signal[time.Time], opts DateTimePickerOptions) ui.Element

type DateTimePickerOptions struct {
	// Location is the time zone the user edits in; required.
	Location *time.Location
	// Layout follows: the Go layout of the date part; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound the instant; nil or zero leaves a side open.
	Min, Max   func() time.Time
	Seconds    bool
	Hour12     bool
	MinuteStep int
	WeekStart  WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
	// OnCancel runs as the popup closes without Confirm.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 用户编辑所用时区；为 nil 时 panic。 |
| `Layout` | `func() string` | `2006-01-02` | 日期部分的 Go 时间布局，用于显示与错误说明。 |
| `Min` | `func() time.Time` | 零值 | 最早时刻。 |
| `Max` | `func() time.Time` | 零值 | 最晚时刻。 |
| `Seconds` | `bool` | false | 显示秒。 |
| `Hour12` | `bool` | false | 12 小时制。 |
| `MinuteStep` | `int` | 0（即 1） | 分钟步长。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日。 |
| `Today` | `core.Date` | 零值（系统时钟） | 今日标记与空值时的默认日期。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 内置占位文字 | 辅助技术名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

触发器显示该时区下的时间与时区缩写。弹层：日历、时间段、时区名、错误说明、“取消/确定”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCancel`。

## 键盘操作

- Enter/Space/↓：打开。
- 日历与时间段按键同 DatePicker、TimePicker。
- Tab 到“取消”“确定”。
- Escape：取消。

## 限制

- 夏令时跳过的时间（如纽约 2026-03-08 02:30）和重复的时间（如 2026-11-01 01:30）都会提示，不会自动移到相邻时刻或选择其中之一。
- 空值（零 `time.Time`）打开时默认今天 00:00。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
