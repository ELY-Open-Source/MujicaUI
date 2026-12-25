# 237 CitationBadge 引用编号

## 用途

行内引用编号；悬停预览来源；点击定位来源。

## 最小示例

```go
var cites chat.CitationState
src := chat.Source{Title: "The Palace of Versailles", URL: "https://example.com/versailles"}
view := func() {
	chat.CitationBadge(1, src, &cites).OnChange(func() {
		fmt.Println("show source", cites.Active.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CitationBadge(n int, src Source, st *CitationState) ui.Element
```

`n` 为从 1 开始的引用编号；`src.Title`、`src.URL` 必填；`st` 为与来源卡片共享的 CitationState；`Active=0` 表示尚未选中。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

无。

## 键盘操作

Tab 到引用；Enter、Space 定位；悬停或键盘焦点 500 毫秒后预览；Escape 关闭预览。

## 限制

编号按调用方引用顺序映射；预览内容来自调用方。
