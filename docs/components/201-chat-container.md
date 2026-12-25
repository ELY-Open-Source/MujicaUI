# 201 ChatContainer 对话容器

## 用途

整页对话布局：左侧可选侧栏插槽，右侧为消息区与底部输入区。消息区就是 MessageList：新消息到来时自动滚到底部，用户向上翻看时停止跟随，并在底部显示回到最新按钮。

## 最小示例

```go
var thread chat.MessageListState
msgs := []string{"Hello", "Bonjour"}
view := func() {
	chat.ChatContainer(&thread, msgs, func(m string) string { return m }, chat.ChatContainerOptions[string]{
		Input: func() { ui.Text("Composer goes here") },
	}, func(m string) { ui.Text(m) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChatContainer[T any, K comparable, V ui.ListValue[T]](st *MessageListState, items V, key func(item T) K, opts ChatContainerOptions[T], row func(item T)) ui.Element

type ChatContainerOptions[T any] struct {
	// List configures the message area.
	List MessageListOptions[T]
	// Input builds the input area under the messages.
	Input func()
	// Sidebar builds a side column, as a session list; nil shows none.
	Sidebar func()
	// SidebarWidth is the side column's width in DIPs; zero means 260.
	SidebarWidth float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `n / row` | `int / func(i int)` | 必填 | 消息数量与第 i 条消息的构建函数；只构建可见消息。 |
| `List` | `MessageListOptions[T]` | `ID` 必填 | 传给消息列表的选项，见 202。 |
| `Input` | `func()` | nil | 输入区插槽，位于消息区下方，带上边线。 |
| `Sidebar` | `func()` | nil | 侧栏插槽；nil 时不显示侧栏。 |
| `SidebarWidth` | `float32` | 260 | 侧栏宽度 DIP；负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

消息区跟随底部 / 用户上翻后停止跟随；离开底部时出现带未读数的回到最新按钮。

## 事件

无。

## 键盘操作

Tab 在侧栏、消息与输入区之间移动；消息区获得焦点后滚轮与 PageUp/PageDown（Linux、Windows）滚动。

## 限制

- 侧栏宽度固定，不提供拖动调整；需要时用 SplitPane（008）包裹。
