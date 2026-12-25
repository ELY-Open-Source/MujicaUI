# 058 YearPicker · 年份选择器

## 用途

按十年分页浏览并选择年份。

## 最小示例

```go
year := ui.NewSignal(2026)
view := func() {
	opts := datetime.YearPickerOptions{Label: "Vintage", Min: 1990, Max: 2030}
	datetime.YearPicker(year, opts).OnChange(func() { fmt.Println("year", year.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func YearPicker(value *ui.Signal[int], opts YearPickerOptions) ui.Element

type YearPickerOptions struct {
	// Min and Max bound the years chosen; zero leaves a side open.
	Min, Max int
	// DisableYear marks years that cannot be chosen; it may read signals.
	DisableYear func(int) bool
	Clearable   bool
	// Today marks the current year; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup and clearing.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min` | `int` | 0 | 最早年份；0 不限制。 |
| `Max` | `int` | 0 | 最晚年份；0 不限制。 |
| `DisableYear` | `func(int) bool` | nil | 不可选年份。 |
| `Clearable` | `bool` | false | 有值时显示清空按钮。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记当前年份。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 内置“选择年份” | 辅助技术名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、选中（酒红填充 + 内嵌细框）、当前年（加粗 + 菱形）、不可选、相邻十年（弱化）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter/Space/↓：打开。
- ←/→：前后一年；↑/↓：前后三年。
- PageUp/PageDown：上/下一个十年。
- Home/End：页首/页尾。
- Enter：选择并关闭；Escape：关闭。

## 限制

- 只支持公元 1 年及以后；值为负数时 panic。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
- `Today` 为零值时读取 `c.Now()`（系统本地时区）；需要固定“今天”（测试、跨时区应用）时显式传入。
