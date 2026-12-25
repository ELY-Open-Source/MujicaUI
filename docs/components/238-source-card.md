# 238 SourceCard 来源卡片

## 用途

来源标题、站点、摘要、时间；打开回调。

## 最小示例

```go
var cites chat.CitationState
src := chat.Source{Title: "Hall of Mirrors", URL: "https://example.org/hall", Snippet: "Seventeen arches."}
view := func() {
	chat.SourceCard(1, src, &cites, func() { fmt.Println("open", src.URL) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SourceCard(n int, src Source, st *CitationState, onOpen func()) ui.Element
```

`n` 为引用编号；`src.Title`、`src.URL` 必填，`Site`、`Snippet`、`Published` 可选；`st` 与正文引用共享。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

无。

## 键盘操作

Tab 到卡片；Enter、Space 请求打开。

## 限制

打开 URL 由调用方处理；组件返回事件。
