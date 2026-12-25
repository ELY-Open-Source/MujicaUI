# 029 Checkbox 复选框

## 用途

切换布尔值，支持选中、未选、半选；点击方框或标签都会切换。`CheckboxGroup` 提供组内全选（对应 MyGo CheckboxGroup）。基于 `ui.CheckboxBase`。

## 最小示例

```go
mail, calendar := ui.NewSignal(true), ui.NewSignal(false)
items := []input.CheckboxItem{
	{ID: "mail", Label: "Mail", Value: mail},
	{ID: "calendar", Label: "Calendar", Value: calendar},
}
view := func() {
	core.Use(nil, func() {
		input.CheckboxGroup("Notifications", items).OnChange(func() {
			fmt.Println("mail", mail.Peek(), "calendar", calendar.Peek())
		})
	})
}
```

签名：

```go
func Checkbox(c *ui.Context, value *bool, label string, opts CheckboxOptions) ui.Element
func CheckboxGroup(c *ui.Context, label string, items []CheckboxItem, opts CheckboxGroupOptions) ChoiceResult
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Checkbox[L ui.StringValue](value *ui.Signal[bool], label L, opts CheckboxOptions) ui.Element

type CheckboxOptions struct {
	// Indeterminate follows and shows the mixed mark; nil is false.
	Indeterminate func() bool
}
```

`CheckboxOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Indeterminate` | `func() bool` | `false` | 显示半选横线；此时点击总是变为选中。是否半选由调用方决定。 |
| `Disabled` | `func() bool` | `false` | 禁用。 |

`CheckboxGroupOptions`：`Disabled bool`。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

未选（Surface 底、ControlBorder 边）、悬停与按下（AccentText 边）、选中（酒红底、象牙白勾；悬停与按下时底色加深、边框变为正文色）、半选（酒红底、象牙白横线）、键盘聚焦（方框外焦点环）、禁用。行高不低于密度控件高度。

全选框：全部选中为选中，部分选中为半选，全不选为未选。点击时若可用项未全选则全部勾选，否则全部清除；禁用项保持不变。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦（每个复选框一个停靠点）；Space 切换。
