# 184 Watchlist

## 用途

自选列表。

## 最小示例

```go
selected := ui.NewSignal("")
groups := []finance.WatchGroup{
	{ID: "tech", Name: "Technology", Items: []finance.WatchItem{{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Price: 227.5, Change: 2.7, ChangePercent: 1.2}}},
	{ID: "energy", Name: "Energy", Items: []finance.WatchItem{{ID: "XOM", Symbol: "XOM", Price: 117.4}}},
}
view := func() {
	finance.Watchlist(selected, groups, finance.WatchlistOptions{
		OnSubmit: func(item finance.WatchItem) { fmt.Println("open", item.Symbol) },
		OnMove:   func(rows []int, to int) { fmt.Println("move", rows, to) },
	}).OnChange(func() { fmt.Println(selected.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Watchlist[V ui.ListValue[WatchGroup]](selected *ui.Signal[string], groups V, opts WatchlistOptions) ui.Element

type WatchlistOptions struct {
	// Decimals of prices; zero means 2.
	Decimals int
	// Group is the shown group's ID, empty for the first; nil keeps it inside.
	Group *ui.Signal[string]
	// Hidden names the columns not shown; nil keeps it inside.
	Hidden *ui.Set[WatchColumn]
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item WatchItem)
	// OnMove asks to move the items at rows before index to.
	OnMove func(rows []int, to int)
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`、`OnMove`。

## 键盘操作

Tab 切换分组或列菜单；上下、Home/End 选择；Enter 确认；菜单 Space 开关列。

## 限制

拖动仅返回 Moved；调用方应用 Rows/To 调整顺序；刷新采用稳定 Symbol。
