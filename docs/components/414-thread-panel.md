# 414 ThreadPanel 话题侧栏

## 用途

在侧栏展示原消息与虚拟化回复列表，提供回复输入、发送和关闭。

## 最小示例

```go
open := ui.NewSignal(true)
root := messaging.ChatEntry{ID: "r", Author: "Sakiko", Text: "Set list for Friday?"}
replies := ui.NewSignalFunc([]messaging.ChatEntry(nil), nil)
view := func() {
	messaging.ThreadPanel(open, root, replies, func(text string) {
		replies.Set(append(replies.Peek(), messaging.ChatEntry{ID: text, Author: "Me", Text: text, Own: true}))
	}, messaging.ThreadPanelOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ThreadPanel[V ui.ListValue[ChatEntry]](open *ui.Signal[bool], root ChatEntry, replies V, onSend func(text string), opts ThreadPanelOptions) ui.Element

type ThreadPanelOptions struct {
	// Width is the panel's width; zero means 360.
	Width float32
}
```

回复 ID 必须稳定唯一。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 访问关闭、回复和发送；Enter 发送回复；Escape 关闭面板。

## 限制

回复发送和持久化由调用方完成；原消息区限高滚动，回复列表独立滚动。
