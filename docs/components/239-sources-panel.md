# 239 SourcesPanel 来源面板

## 用途

来源列表；按引用顺序；与正文引用联动高亮。

## 最小示例

```go
var cites chat.CitationState
sources := []chat.Source{{Title: "Hall of Mirrors", URL: "https://example.org/hall"}}
view := func() {
	chat.SourcesPanel(sources, &cites, func(n int) { fmt.Println("open", sources[n-1].URL) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SourcesPanel[V ui.ListValue[Source]](sources V, st *CitationState, onOpen func(n int)) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

Opened() 返回从 1 开始的来源编号。

## 键盘操作

Tab 到可见来源；Enter、Space 请求打开；滚轮滚动；Active 变化定位来源。

## 限制

使用虚拟列表，只构建可见来源；调用方保证引用编号和来源顺序一致。
