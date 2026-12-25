# 185 SymbolSearch

## 用途

代码搜索。

## 最小示例

```go
query, market := ui.NewSignal(""), ui.NewSignal("")
rows := []finance.MarketSymbol{{ID: "AAPL", Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}}
view := func() {
	finance.SymbolSearch(query, rows, func(picked finance.MarketSymbol) { fmt.Println(picked.Code) }, finance.SymbolSearchOptions{
		Markets: []string{"NASDAQ", "NYSE"}, Market: market, Recent: func() []finance.MarketSymbol { return rows },
	}).OnChange(func() { fmt.Println(query.Peek(), market.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SymbolSearch[V ui.ListValue[MarketSymbol]](query *ui.Signal[string], results V, onPick func(MarketSymbol), opts SymbolSearchOptions) ui.Element

type SymbolSearchOptions struct {
	// Markets are the filter choices; nil hides the filter.
	Markets []string
	// Market is the chosen filter, empty for all; nil keeps it inside.
	Market *ui.Signal[string]
	// Recent shows while the query is empty.
	Recent func() []MarketSymbol
	// Loading and Error are the caller's search for the query.
	Loading func() bool
	Error   func() string
	OnRetry func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、禁用；异步结果支持加载、失败和空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 聚焦输入与市场；Down 进入结果；Tab 到达结果按钮，Enter 选择。

## 限制

调用方处理搜索、市场过滤和最近记录；组件提供异步加载、失败和重试界面。
