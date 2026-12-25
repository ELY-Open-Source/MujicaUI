# 253 StopGeneratingButton · 停止生成按钮

## 用途

生成回复时显示的停止按钮，并提供 Cmd+.（其他平台 Ctrl+.）快捷键；生成结束后不显示。

## 最小示例

```go
generating := ui.NewSignal(true)
view := func() {
	chat.StopGeneratingButton(func() { generating.Set(false) }, chat.StopGeneratingButtonOptions{Generating: generating.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func StopGeneratingButton(onStop func(), opts StopGeneratingButtonOptions) ui.Element

type StopGeneratingButtonOptions struct {
	// Generating shows the button; it hides once generation ends. Nil is not generating.
	Generating func() bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Generating` | `func() bool` | false | 正在生成时显示。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认（方块图标 + 文字 + 快捷键提示）、悬停、聚焦、禁用、隐藏。

## 事件

无。

## 键盘操作

- Enter/Space：停止。
- Cmd+.（macOS）/ Ctrl+.（Windows、Linux）：窗口级快捷键，焦点所在控件未占用该键时生效。

## 限制

- 快捷键用 MyGo 窗口快捷键注册，焦点控件若注册了同一组合键会优先获得。
