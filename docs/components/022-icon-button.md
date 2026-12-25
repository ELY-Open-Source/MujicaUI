# 022 IconButton 图标按钮

## 用途

只显示图标的方形按钮，用于工具栏与紧凑操作。操作名称必填，供辅助技术朗读，并作为默认提示文字。建立在 Button 之上。

## 最小示例

```go
view := func() {
	open := func() { fmt.Println("open settings") }
	input.IconButton(icons.Must("settings"), "Settings", open, input.IconButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IconButton[I ui.SVGValue, L ui.StringValue](icon I, label L, onClick func(), opts IconButtonOptions) ui.Element

type IconButtonOptions struct {
	// Variant follows; nil is Primary, as for Button.
	Variant func() ButtonVariant
	// Tooltip shows on hover; empty uses the button's name.
	Tooltip string
	// Loading follows: it shows a spinner and blocks clicks.
	Loading func() bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Variant` | `func() ButtonVariant` | `Primary` | 与 Button 相同的五种变体；工具栏通常用 `Ghost`。 |
| `Tooltip` | `string` | 操作名称 | 悬停约 600 毫秒后显示的提示。 |
| `Loading` | `func() bool` | `false` | 显示加载标记并阻止点击。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

同 Button：悬停、按下、聚焦、加载、禁用。边长等于当前密度的控件高度，不小于 28 DIP。

## 事件

无。

## 键盘操作

Tab 聚焦；Enter 或 Space 触发。

## 限制

- 禁用时不显示提示：MyGo 的 `Hovered` 对禁用元素返回 false，提示随之不出现；名称仍作为无障碍描述保留。
