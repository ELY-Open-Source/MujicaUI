# 021 Button 按钮

## 用途

触发一个操作。提供主按钮、次按钮、描边、无底色和危险五种变体，可带图标，可显示加载与禁用。基于 MyGo `ui.ButtonBase`。

## 最小示例

```go
view := func() {
	save := func() { fmt.Println("saved") }
	input.Button("Save", save, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("check") }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Button[L ui.StringValue](label L, onClick func(), opts ButtonOptions) ui.Element

type ButtonOptions struct {
	// Variant follows; nil is Primary.
	Variant func() ButtonVariant
	// Icon follows and goes before the label; nil shows none.
	Icon func() *ui.SVG
	// Loading follows: it shows a spinner, keeps the size and blocks clicks.
	Loading func() bool
	// Label names an icon-only button for assistive technology; required without a label.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Variant` | `func() ButtonVariant` | `Primary` | `Primary`、`Secondary`、`Outline`、`Ghost`、`Danger`。 |
| `Icon` | `func() *ui.SVG` | `nil` | 文字前的 16 DIP 图标。 |
| `Loading` | `func() bool` | `false` | 加载标记出现在前置 16 DIP 图标位置，文字保持可见；有图标时替换图标，纯文字时从左右内边距中让出该位置，宽度不变；阻止点击。 |
| `Label` | `string` | `""` | 无障碍名称；`label` 为空时必填。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停（底色加深或出现浅底）、按下、键盘聚焦（2 DIP 酒红焦点环，外留 2 DIP）、加载、禁用（MyGo 统一减淡）。高度不低于当前密度的控件高度（28/36/44 DIP）。

## 事件

加载与禁用时始终为假。

## 键盘操作

Tab / Shift+Tab 聚焦；Enter 或 Space 触发。

## 限制

- 加载标记在减少动画模式下静止显示。
- 危险变体的悬停与按下色由 `DangerFill` 混合黑色得到，未单独定义变量。
