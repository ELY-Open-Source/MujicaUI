# 256 SharedConversationView · 分享会话视图

## 用途

只读显示他人分享的会话，带分享者与时间，提供复制链接回调。

## 最小示例

```go
msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}, {Role: chat.SessionAssistant, Text: "Good day."}}
view := func() {
	c := ui.Current()
	chat.SharedConversationView(msgs, func() { c.WriteClipboard("https://example.com/share/1") },
		chat.SharedConversationViewOptions{Title: "Greeting", SharedBy: "Ann"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SharedConversationView[V ui.ListValue[SessionMessage]](messages V, onCopyLink func(), opts SharedConversationViewOptions) ui.Element

type SharedConversationViewOptions struct {
	Title    string
	SharedBy string
	SharedAt time.Time
}
```

`SessionMessage`：`Role`（`SessionUser`、`SessionAssistant`、`SessionSystem`）、`Author`、`Text`、`Time`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | 必填 | 会话标题。 |
| `SharedBy` | `string` | "" | 分享者，空显示“未知”。 |
| `SharedAt` | `time.Time` | 零值 | 分享时间，零值不显示。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

标题区、只读标记（锁形图标）、用户消息（描边气泡）、助手消息、禁用。

## 事件

无。

## 键盘操作

- Tab：复制链接按钮，再到消息列表；消息文字可选择复制。

## 限制

- 消息以纯文本显示，不渲染 Markdown（Markdown 渲染属于 MarkdownView 组件）。
- 消息列表虚拟化，只构建可见消息。
