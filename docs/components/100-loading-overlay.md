# 100 LoadingOverlay 加载遮罩

## 用途

在一个容器范围内显示加载遮罩：被覆盖的内容不接收指针、按键和焦点，防止重复操作；窗口其余部分照常可用。显示说明文字与可选取消操作。

## 最小示例

```go
loading := ui.NewSignal(true)
feedback.LoadingOverlay(loading, feedback.LoadingOverlayOptions{Cancel: "Cancel", OnCancel: func() { loading.Set(false) }}, func() {
	ui.Text("Quarterly report")
	input.Button("Export", func() {}, input.ButtonOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LoadingOverlay[V ui.BoolValue](loading V, opts LoadingOverlayOptions, content func()) ui.Element

type LoadingOverlayOptions struct {
	// Label explains the wait; empty uses "Loading…".
	Label string
	// Cancel labels a button that runs OnCancel; empty shows none.
	Cancel string
	// OnCancel runs on the cancel button or Escape while loading.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | 内置“Loading… / 正在加载…” | 说明文字。 |
| `Cancel` | `string` | `""` | 取消按钮文字；为空时不显示。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 加载时内容不能操作并变淡，上方为半透明背景与居中面板。
- 开始加载时播报说明；焦点原在内容内时移到取消按钮（无取消时移到可聚焦的说明面板），焦点不会离开该区域。
- 遮罩淡入淡出，减少动画时直接切换。

## 事件

交互动作由选项中的回调处理：`OnCancel`。

`Canceled`：点击取消，或焦点在面板内时按 Escape。

## 键盘操作

Tab 到达取消按钮；Enter、Space 或 Escape 取消。被覆盖的控件不进入 Tab 序列。

## 限制

- 只遮盖容器自身范围；整窗阻塞请使用模态对话框。
