# 214 MessageActions 消息操作

## 用途

消息下方的操作工具栏：复制、重新生成、编辑、赞、踩、朗读、分享，按角色显示：用户消息为复制、编辑；助手消息为复制、重新生成、赞、踩、朗读、分享；系统消息为复制；错误消息为复制、重新生成。

## 最小示例

```go
rating := ui.NewSignal(chat.FeedbackNone)
view := func() {
	chat.MessageActions(chat.MessageAssistant, func(a chat.MessageAction) { fmt.Println("action", a) },
		chat.MessageActionsOptions{Feedback: rating})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MessageActions(role MessageRole, onAction func(action MessageAction), opts MessageActionsOptions) ui.Element

type MessageActionsOptions struct {
	// Feedback holds the rating; nil hides like and dislike.
	Feedback *ui.Signal[MessageFeedback]
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Feedback` | `*ui.Signal[MessageFeedback]` | nil | 赞踩状态；nil 时不显示赞与踩。再次点击已选的赞或踩会取消。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

赞或踩选中时为按下状态：Selection 底色、AccentText 边框与图标；辅助技术读到切换按钮的按下状态。

## 事件

复制、朗读与分享由调用方执行。

## 键盘操作

整个工具栏是一个 Tab 停靠点，Left/Right 在操作间移动，Home、End 到首末；Enter 或 Space 触发。

## 限制

- 不内置复制内容与朗读：调用方收到操作后自行处理。
