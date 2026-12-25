# 213 QuoteReply 引用回复

## 用途

显示被引用消息的作者与单行摘要（多余空白折叠，过长省略）；点击跳转到原消息。

## 最小示例

```go
view := func() {
	chat.QuoteReply("Marie", "Let them eat cake.", func() { fmt.Println("jump to the quoted message") })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func QuoteReply(author, excerpt string, onJump func()) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

左侧 3 DIP AccentText 竖线标明引用；悬停时底色变为 Selection。

## 事件

无。

## 键盘操作

Tab 聚焦，Enter 或 Space 触发。辅助技术读到“回复 作者：摘要”。

## 限制

- 只显示一行摘要，不渲染原消息的格式。
