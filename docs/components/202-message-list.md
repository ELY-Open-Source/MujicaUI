# 202 MessageList 消息列表

## 用途

虚拟化的消息列表，基于 MyGo `ui.List`：只构建可见消息，以稳定消息 ID 保持位置；从底部开始并跟随新消息，用户上翻后停止跟随，并显示新消息提示；可按日期插入分隔。

## 最小示例

```go
var list chat.MessageListState
ids := []string{"m1", "m2", "m3"}
view := func() {
	chat.MessageList(&list, ids, func(id string) string { return id }, chat.MessageListOptions[string]{},
		func(id string) { ui.Text("Message " + id) })
	ui.Text(func() string { return fmt.Sprint("unread ", list.Unread()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MessageList[T any, K comparable, V ui.ListValue[T]](st *MessageListState, items V, key func(item T) K, opts MessageListOptions[T], row func(item T)) ui.Element

type MessageListOptions[T any] struct {
	// Date returns a message's time; set, a separator heads each new day.
	Date func(item T) time.Time
	// Label returns a message's text for assistive technology and typing to find.
	Label func(item T) string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Date` | `func(item T) time.Time` | nil | 设置后在每个新日期的第一条消息前显示“今天 / 昨天 / 日期”分隔。 |
| `Label` | `func(item T) string` | nil | 消息的无障碍名称，也用于键入定位。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

跟随底部；离开底部时底部居中出现 ScrollToBottomButton（含未读数）；点击后回到底部并清零。

## 事件

无。

## 键盘操作

列表获得焦点后，滚轮、方向键与 PageUp/PageDown 滚动；回到最新按钮可用 Tab 聚焦，Enter 或 Space 触发。

## 限制

- 不检查 ID 是否重复（逐帧检查 10 万条代价过高）；重复 ID 会让两条消息共享状态。
- 消息高度由 MyGo 在显示时测量，未显示消息按已测高度估算，长距离跳转时滚动条可能微调。
