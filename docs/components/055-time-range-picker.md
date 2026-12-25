# 055 TimeRangePicker · 时间范围选择器

## 用途

编辑开始与结束时间，校验顺序；跨午夜必须显式开启。

## 最小示例

```go
shift := ui.NewSignal(datetime.TimeRange{Start: datetime.TimeOfDay{Hour: 22}, End: datetime.TimeOfDay{Hour: 6}})
view := func() {
	opts := datetime.TimeRangePickerOptions{Label: "Night shift", AllowOvernight: true}
	datetime.TimeRangePicker(shift, opts).OnChange(func() {
		v := shift.Peek()
		fmt.Println("shift", v.Start, v.End, v.Overnight())
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimeRangePicker(value *ui.Signal[TimeRange], opts TimeRangePickerOptions) ui.Element

type TimeRangePickerOptions struct {
	Seconds bool
	Hour12  bool
	// MinuteStep and SecondStep must divide 60; zero means 1.
	MinuteStep, SecondStep int
	// Min and Max bound both ends; a zero Max means 23:59:59.
	Min, Max TimeOfDay
	// AllowOvernight accepts an end before the start, meaning the next day.
	AllowOvernight bool
	// ReadOnly follows and keeps both ends focusable and copyable but blocks edits.
	ReadOnly func() bool
	// Label names the pair for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Seconds` | `bool` | false | 显示秒。 |
| `Hour12` | `bool` | false | 12 小时制。 |
| `MinuteStep` | `int` | 0（即 1） | 分钟步长。 |
| `SecondStep` | `int` | 0（即 1） | 秒步长。 |
| `Min` | `TimeOfDay` | 00:00:00 | 两端最早时间。 |
| `Max` | `TimeOfDay` | 零值（即 23:59:59） | 两端最晚时间。 |
| `AllowOvernight` | `bool` | false | 允许结束早于开始，表示次日结束，并显示“次日”。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 空 | 整组名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

同 TimePicker；范围不合法时两端都显示错误边框；跨午夜时显示“+1 day / 次日”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- 两端各自按 TimePicker 操作；Tab 从开始移到结束。

## 限制

- 未开启 `AllowOvernight` 时传入跨午夜的值会 panic（编程错误）。
- 开始等于结束视为错误。
- `TimeRange.Overnight()` 报告是否跨午夜。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
