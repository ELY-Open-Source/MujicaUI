# 481 SplitButton 拆分按钮

## 用途

主操作与下拉菜单合为一体：左半执行主操作，右半打开 `PopupMenu` 列出相关操作。两半各自获得焦点。

## 最小示例

```go
view := func() {
	overlay.SplitButton("Save", func() { fmt.Println("save") }, overlay.SplitButtonOptions{}, func(m *overlay.PopupMenu) {
		m.Item("Save as…", overlay.PopupMenuItemOptions{}, func() { fmt.Println("save as") })
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SplitButton[L ui.StringValue](label L, onClick func(), opts SplitButtonOptions, build func(m *PopupMenu)) ui.Element

type SplitButtonOptions struct {
	// Variant is Primary (the zero value) or Secondary.
	Variant input.ButtonVariant
	Icon    *ui.SVG
	// MenuLabel names the menu half; empty uses "More options".
	MenuLabel string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Variant` | `input.ButtonVariant` | `Primary` | 只接受 `Primary` 或 `Secondary`，其余 panic。 |
| `Icon` | `*ui.SVG` | `nil` | 主操作图标。 |
| `MenuLabel` | `string` | “More options” | 菜单半的无障碍名称。 |
| `Disabled` | `func() bool` | `false` | 两半都不可用，打开的菜单关闭。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

两半分别有悬停、按下、焦点环；菜单打开时右半保持按下色。禁用时 MyGo 统一减淡。

## 事件

无。

## 键盘操作

Tab 依次聚焦主操作与菜单按钮；Enter/Space 触发主操作；在菜单按钮上 Enter、Space 或 Down 打开菜单，方向键选择，Escape 关闭。

## 限制

菜单宽度至少等于整个按钮组；菜单内容由调用方提供。
