# 431 AvailabilityPicker · 空闲时段选择

## 用途

按天与时间的网格，拖动涂抹自己的空闲时段，并显示其他人在每个时段的空闲人数。

## 最小示例

```go
days := []core.Date{{Year: 2026, Month: time.October, Day: 12}, {Year: 2026, Month: time.October, Day: 13}}
mine := ui.NewSignalFunc([][]bool{make([]bool, 18), make([]bool, 18)}, nil)
view := func() {
	datetime.AvailabilityPicker(mine, datetime.AvailabilityPickerOptions{Days: days}).OnChange(func() { fmt.Println("availability changed") })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AvailabilityPicker(mine *ui.Signal[[][]bool], opts AvailabilityPickerOptions) ui.Element

type AvailabilityPickerOptions struct {
	// Days are the grid's columns; required.
	Days []core.Date
	// From and To are hours; zero means 9 to 18.
	From, To int
	// SlotMinutes must divide an hour; zero means 30.
	SlotMinutes int
	// Others follow and are counted as free per slot; nil is nobody.
	Others func() []AvailabilityPerson
	Hour12 bool
	Label  string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Days` | `[]core.Date` | 必填 | 网格的列。 |
| `From / To` | `int` | 9 / 18 | 起止小时，0 ≤ From < To ≤ 24。 |
| `SlotMinutes` | `int` | 0（即 30） | 时段长度。 |
| `Others` | `func() []AvailabilityPerson` | nil | 其他人的空闲表，维度须与值一致。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、自己空闲（选中底色 + 勾）、他人空闲（数量 + 条形）、全员可行（加粗强调）、键盘光标（内嵌框）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 聚焦网格，方向键移动光标，Space 或 Enter 切换。

## 限制

- 值的维度为 [天][时段]，与选项不符时 panic。
