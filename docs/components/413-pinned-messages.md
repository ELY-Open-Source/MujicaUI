# 413 PinnedMessages 置顶消息

## 用途

展示虚拟化置顶消息列表，发出跳转和取消置顶事件。

## 最小示例

```go
pins := ui.NewSignalFunc([]messaging.ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}}, nil)
view := func() {
	messaging.PinnedMessages(pins, messaging.PinnedMessagesOptions{
		OnUnpin: func(id string) { pins.Set(nil) }, // unpin it
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PinnedMessages[V ui.ListValue[ChatEntry]](pins V, opts PinnedMessagesOptions) ui.Element

type PinnedMessagesOptions struct {
	// Height caps the list; zero means 320.
	Height float32
	// OnJump requests navigation to a pin.
	OnJump func(id string)
	// OnUnpin requests removing a pin.
	OnUnpin func(id string)
}
```

`pins []ChatEntry` 的 ID 与 Author 必填。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

交互动作由选项中的回调处理：`OnJump`、`OnUnpin`。

## 键盘操作

Tab 访问跳转与取消置顶；方向键移动；Enter / Space 激活。

## 限制

调用方维护置顶消息；列表行只构建可见部分。
