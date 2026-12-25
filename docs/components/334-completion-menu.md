# 334 CompletionMenu · 补全菜单

## 用途

在编辑器下方显示补全候选：类型徽记、详情与说明；方向键选择，Tab 或 Enter 接受，焦点始终留在编辑器。

## 最小示例

```go
text := ui.NewSignal("se")
open := ui.NewSignal(true)
items := []code.Completion{{ID: "seal", Label: "Seal", Kind: code.SymbolMethod, Detail: "func()"}, {ID: "search", Label: "Search", Kind: code.SymbolFunction}}
chosen := ui.NewSignal("seal")
view := func() {
	_, in := input.TextInput(text, input.TextInputOptions{Label: "Code"})
	code.CompletionMenu(in, open, items, chosen, func(it code.Completion) { text.Set(it.Label) }, code.CompletionMenuOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CompletionMenu[V ui.ListValue[Completion]](anchor ui.Element, open *ui.Signal[bool], items V, chosen *ui.Signal[string], onAccept func(Completion), opts CompletionMenuOptions)

type CompletionMenuOptions struct {
	// Disabled follows and keeps the menu closed.
	Disabled func() bool
}
```

候选为空、禁用或编辑器禁用时自动关闭。列表虚拟化，最多显示 8 行后滚动；窗口下方空间不足时在上方弹出。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Completion.Label` | `string` | 必填 | 候选文字。 |
| `Completion.Kind` | `SymbolKind` | `SymbolFunction` | 类型徽记；越界 panic。 |
| `Completion.Detail`, `Doc` | `string` | "" | 右侧详情与当前候选的说明。 |
| `CompletionMenuState.Selected` | `int` | 0 | 当前候选。 |
| `Disabled` | `func() bool` | false | 关闭菜单。 |

## 状态

当前候选 Selection 背景与菱形；弹层 160 ms 淡入（减少动画时直接显示）。

## 事件

无。

## 键盘操作

- ↓/↑：循环移动；Tab 或 Enter：接受；Escape：关闭。点击候选也接受。

## 限制

- 打开期间编辑器自身设置的 `HandleInput` 会被覆盖。
