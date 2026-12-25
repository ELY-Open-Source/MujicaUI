# 228 ContextMentionMenu 上下文提及菜单

## 用途

输入“@”选择文件、文档、网页等上下文；分组；异步结果。

## 最小示例

```go
text := ui.NewSignal("")
items := []chat.ContextItem{{ID: "guests", Label: "guests.csv", Kind: chat.ContextFile}}
view := func() {
	ui.Column().Children(func() {
		composer, in := chat.PromptComposer(text, func() {}, chat.PromptComposerOptions{})
		chat.ContextMentionMenu(composer, in, text, items, func(item chat.ContextItem) {
			fmt.Println(item.Label)
		}, chat.ContextMentionOptions{})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ContextMentionMenu[V ui.ListValue[ContextItem]](composer, in ui.Element, value *ui.Signal[string], items V, onChoose func(item ContextItem), opts ContextMentionOptions)

type ContextMentionOptions struct {
	// Loading follows caller-owned asynchronous fetching.
	Loading func() bool
	// OnQuery takes the mention text as it opens or changes, to request fresh results.
	OnQuery func(query string)
}
```

`composer` 与 `value` 关联当前编辑器；`items` 每项 `ID`、`Label` 必填，`Detail` 可选，`Kind` 为 ContextFile、ContextDoc 或 ContextWeb；`Loading=false`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

交互动作由选项中的回调处理：`OnQuery`。

QueryChanged() 请求新查询；Query() 返回查询文本；Chosen() 返回上下文并移除尾部提及文字。

## 键盘操作

编辑器内 Up/Down 选择，Enter 或 Tab 附加，Escape 关闭。

## 限制

异步结果由调用方提供并调用 c.Invalidate()，调用方负责淘汰过期请求。
