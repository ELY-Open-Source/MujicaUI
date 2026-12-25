# 043 InputGroup

输入组合。

## 用途

把单行输入框与前后缀文字、按钮放进同一个边框，例如网址前缀、单位、清空或搜索按钮。每个按钮保留独立焦点。

## 最小示例

```go
site := ui.NewSignal("")
view := func() {
	c := ui.Current()
	input.InputGroup(site, input.InputGroupOptions{
		Prefix: "https://", Label: "Site",
		Buttons:  []input.InputGroupButton{{ID: "open", Label: "Open"}},
		OnAction: func(string) { c.OpenURL("https://" + site.Peek()) },
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func InputGroup(value *ui.Signal[string], opts InputGroupOptions) (root, in ui.Element)

type InputGroupOptions struct {
	// Prefix and Suffix are fixed text beside the input, such as "https://".
	Prefix, Suffix string
	Buttons        []InputGroupButton
	Placeholder    string
	// Label names the input when it is not inside a FormField.
	Label string
	// ReadOnly follows and shows the value as selectable text that cannot change.
	ReadOnly func() bool
	// Invalid follows and draws the border in the danger color.
	Invalid func() bool
	// OnAction gets the ID of a button clicked.
	OnAction func(id string)
	// OnSubmit runs on Enter in the input.
	OnSubmit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Prefix / Suffix` | `string` | "" | 输入框前后的固定文字。 |
| `Buttons` | `[]InputGroupButton` | nil | 按钮：Label（必填，文字或无障碍名称）、Icon、IconOnly、Leading（放在输入框前）、Disabled。 |
| `Placeholder` | `string` | "" | 占位文字。 |
| `Label` | `string` | "" | 不在 FormField 内时为输入框命名。 |
| `Disabled` | `func() bool` | false | 禁用整个组合。 |
| `ReadOnly` | `func() bool` | false | 值显示为可选择、可复制、可聚焦的文字，不能修改；按钮仍可用。 |
| `Invalid` | `func() bool` | false | 边框显示危险色。 |

## 状态

默认、悬停（边框加深）、聚焦（强调色边框与焦点环）、禁用、只读、错误。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

`Input` 为可聚焦的输入元素。

## 键盘操作

输入框与每个按钮都是独立的 Tab 停靠点；按钮响应 Enter 和 Space；输入框保留选择、剪贴板、撤销与输入法。

## 限制

- MyGo 没有公开的只读输入框，ReadOnly 改用可选择文字实现，宽度与输入框一致。
- IconOnly 按钮必须提供 Icon，Label 作为无障碍名称；缺失时 panic。
