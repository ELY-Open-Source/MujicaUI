# 189 MarketOverview

## 用途

市场概览。

## 最小示例

```go
indices := []finance.IndexQuote{{ID: "spx", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}}
view := func() {
	core.Use(nil, func() {
		finance.MarketOverview(indices, finance.MarketOverviewOptions{
			Breadth: func() finance.MarketBreadth {
			return finance.MarketBreadth{Advancing: 2100, Declining: 1400, Unchanged: 300}
		},
			OnChoose: func(id string) { fmt.Println(id) }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MarketOverview[V ui.ListValue[IndexQuote]](indices V, opts MarketOverviewOptions) ui.Element

type MarketOverviewOptions struct {
	Breadth  func() MarketBreadth
	AsOf     func() time.Time
	Decimals int
	// OnChoose runs with the ID of the index clicked.
	OnChoose func(id string)
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

交互动作由选项中的回调处理：`OnChoose`。

## 键盘操作

Tab 到达指数卡片；Enter/Space 选择。

## 限制

提供展示与点击事件；行情获取由调用方负责。
