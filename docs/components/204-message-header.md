# 204 MessageHeader 消息头

## 用途

在消息上方显示模型名、时间与状态（发送中、生成中、已发送、失败），状态同时用图标和文字表达。

## 最小示例

```go
view := func() {
	chat.MessageHeader(chat.MessageHeaderOptions{Model: "herald-2", Time: time.Now(),
		Status: func() chat.MessageStatus { return chat.MessageSent }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MessageHeader(opts MessageHeaderOptions) ui.Element

type MessageHeaderOptions struct {
	Model string
	Time  time.Time
	// Status follows; nil is MessageNoStatus.
	Status func() MessageStatus
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Model` | `string` | "" | 模型名，加粗；空则不显示。 |
| `Time` | `time.Time` | 零值 | 时间，按 `15:04` 显示；零值不显示。 |
| `Status` | `func() MessageStatus` | `MessageNoStatus` | `MessageSending`、`MessageStreaming`、`MessageSent`、`MessageFailed`；未知值 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

生成中显示菱形加载标记（减少动画时静止）；失败用 Danger 色并带警示图标。

## 事件

无。

## 键盘操作

不获取焦点。

## 限制

- 时间格式固定为 24 小时制时分，日期由 MessageList 的日期分隔显示。
