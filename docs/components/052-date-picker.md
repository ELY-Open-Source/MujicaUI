# 052 DatePicker · 日期选择器

## 用途

可键入的日期输入框，带日历弹层。用于表单中录入单个日期。

## 最小示例

```go
due := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
view := func() {
	first := core.Date{Year: 2026, Month: time.January, Day: 1}
	root, _ := datetime.DatePicker(due, datetime.DatePickerOptions{Label: "Due date", Clearable: true,
		Min: func() core.Date { return first }})
	root.OnChange(func() { fmt.Println("due", due.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DatePicker(value *ui.Signal[core.Date], opts DatePickerOptions) (root, in ui.Element)

type DatePickerOptions struct {
	// Layout follows: the Go time layout typed and shown; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound the dates accepted; nil or zero leaves a side open.
	Min, Max func() core.Date
	// DisableDate marks single days that cannot be chosen; it may read signals.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// Clearable shows a clear button and accepts empty text as no date.
	Clearable bool
	// Placeholder shows in the empty field; empty uses the built-in copy.
	Placeholder string
	// ReadOnly follows and keeps the text focusable and copyable but blocks edits and the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Layout` | `func() string` | `2006-01-02` | Go 时间布局，用于显示与解析输入。 |
| `Min` | `func() core.Date` | 零值 | 最早可接受日期。 |
| `Max` | `func() core.Date` | 零值 | 最晚可接受日期。 |
| `DisableDate` | `func(core.Date) bool` | nil | 不可选日期；键入此类日期会报告错误。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 弹层日历的周起始日。 |
| `Today` | `core.Date` | 零值（系统时钟） | 弹层日历中的今日标记；空值时弹层打开到此月份。 |
| `Clearable` | `bool` | false | 显示清空按钮；清空输入后提交表示“无日期”。 |
| `Placeholder` | `string` | 内置“选择日期” | 空输入框的占位文字。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 占位文字 | 辅助技术名称。 |

## 状态

默认、悬停（边框加深）、聚焦（焦点色边框）、只读（背景与边框减弱，可选择复制）、错误（危险色边框 + 下方说明，输入保留）、禁用。弹层内日历状态同 Calendar。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- 键入日期后 Enter 提交；Tab 离开时也会提交。
- ↓ 或 Alt+↓：打开日历；日历内按键同 Calendar，Enter 选择后关闭并写入。
- Escape：关闭日历，不改值。

## 限制

- 无效或越界的输入（如 2026-02-30）显示具体错误并保留原文，不会被修正为相邻日期。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
