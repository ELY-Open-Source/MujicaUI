# 057 MonthPicker · 月份选择器

## 用途

按年份分页选择月份。

## 最小示例

```go
month := ui.NewSignal(datetime.YearMonth{})
view := func() {
	opts := datetime.MonthPickerOptions{Label: "Billing month", Clearable: true}
	datetime.MonthPicker(month, opts).OnChange(func() { fmt.Println("month", month.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MonthPicker(value *ui.Signal[YearMonth], opts MonthPickerOptions) ui.Element

type MonthPickerOptions struct {
	// Min and Max bound the months chosen; zero leaves a side open.
	Min, Max YearMonth
	// DisableMonth marks months that cannot be chosen; it may read signals.
	DisableMonth func(YearMonth) bool
	Clearable    bool
	// Today marks the current month; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup and clearing.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min` | `YearMonth` | 零值 | 最早月份。 |
| `Max` | `YearMonth` | 零值 | 最晚月份。 |
| `DisableMonth` | `func(YearMonth) bool` | nil | 不可选月份。 |
| `Clearable` | `bool` | false | 有值时显示清空按钮。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记当前月份。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 内置“选择月份” | 辅助技术名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、选中（酒红填充 + 内嵌细框）、当前月（加粗 + 菱形）、不可选（删除线）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter/Space/↓：打开。
- ←/→：前后一月；↑/↓：前后三月（一行）。
- PageUp/PageDown：上/下一年。
- Home/End：一月/十二月。
- Enter：选择并关闭；Escape：关闭。

## 限制

- 键盘移到不可选月份时焦点保持在原处，可继续移动。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
