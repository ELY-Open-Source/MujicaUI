# 240 SearchProgress 搜索进度

## 用途

搜索中关键词与已读来源数；阶段列表；完成后折叠。

## 最小示例

```go
stages := []chat.SearchStage{{ID: "web", Label: "Searching the web", Done: true}, {ID: "read", Label: "Reading sources"}}
view := func() {
	chat.SearchProgress(chat.SearchProgressOptions{
		Query:  func() string { return "Versailles" },
		Read:   func() int { return 3 },
		Total:  func() int { return 8 },
		Stages: func() []chat.SearchStage { return stages },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SearchProgress(opts SearchProgressOptions) ui.Element

type SearchProgressOptions struct {
	// Query is the keyword searched; required.
	Query func() string
	// Read and Total count read and discovered sources.
	Read, Total func() int
	Stages      func() []SearchStage
	// Done folds progress into a summary users can reopen.
	Done func() bool
}
```

`Query` 必填；`Read`、`Total` 满足 0 ≤ Read ≤ Total；`Stages` 每项提供 `Label` 与 `Done`；`Done=false`，完成时自动折叠一次。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

搜索中展开，完成后自动折叠；Done 从 true 切换为 false 时展开下一次搜索；支持键盘焦点与祖先禁用。

## 事件

无。

## 键盘操作

Tab 到折叠标题；Enter、Space 展开或收起。

## 限制

网络搜索由调用方执行，阶段与来源数量由调用方更新。
