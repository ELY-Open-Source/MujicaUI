# 053 DateRangePicker · 日期范围选择器

## 用途

在弹层中先选开始日期、再选结束日期，悬停时预览范围，确认后写入。

## 最小示例

```go
stay := ui.NewSignal(datetime.DateRange{})
view := func() {
	datetime.DateRangePicker(stay, datetime.DateRangePickerOptions{Label: "Stay"}).OnChange(func() {
		v := stay.Peek()
		fmt.Println("stay", v.Start, v.End, v.Days())
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DateRangePicker(value *ui.Signal[DateRange], opts DateRangePickerOptions) ui.Element

type DateRangePickerOptions struct {
	// Layout follows: the Go time layout shown; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound both ends; nil or zero leaves a side open.
	Min, Max func() core.Date
	// DisableDate marks days that neither end nor the span may include; it may read signals.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
	// OnCancel runs as the popup closes without Confirm or Clear.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Layout` | `func() string` | `2006-01-02` | 触发器与摘要中的日期格式。 |
| `Min` | `func() core.Date` | 零值 | 两端最早日期。 |
| `Max` | `func() core.Date` | 零值 | 两端最晚日期。 |
| `DisableDate` | `func(core.Date) bool` | nil | 不可选日期；范围内包含此类日期时拒绝并提示。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日。 |
| `Today` | `core.Date` | 零值（系统时钟） | 今日标记与空值时的起始月份。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 内置“日期范围” | 辅助技术名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

触发器：默认、悬停、聚焦、禁用。弹层：起止日期酒红填充，中间日期浅色带；选择结束前随指针或焦点预览范围；错误说明；“确定”在两端选齐前禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCancel`。

## 键盘操作

- Enter/Space/↓：打开弹层。
- 日历内方向键移动，Enter 依次选择开始与结束。
- 早于开始日期的选择会重新开始范围。
- Tab 到“清空”“取消”“确定”。
- Escape：放弃草稿。

## 限制

- 弹层一次显示一个月；跨月范围通过翻页完成。
- `DateRange` 为闭区间，`Days()` 计入两端。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
