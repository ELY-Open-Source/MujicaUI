# 183 PayoffDiagram

## 用途

到期损益图。

## 最小示例

```go
legs := []finance.OptionLeg{{Kind: finance.LegCall, Strike: 100, Premium: 3, Quantity: 1}}
view := func() {
	core.Use(nil, func() {
		finance.PayoffDiagram(legs, finance.PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Call payoff", OnPoint: func(i int) { fmt.Println(i) }},
			Spot: func() float64 { return 103 }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PayoffDiagram[V ui.ListValue[OptionLeg]](legs V, opts PayoffDiagramOptions) ui.Element

type PayoffDiagramOptions struct {
	Frame chart.ChartFrame
	// Spot follows; zero marks none.
	Spot      func() float64
	Low, High float64
	Points    int
	Format    func(v float64) string
}
```

`legs` 为认购、认沽或标的组合；负数量表示卖出。`Frame.Label` 必填，`Height` 默认 240；`Spot` 默认 0；`Low/High` 默认行权价上下 30%；`Points` 默认 101；`Format` 可覆盖读数。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界；图表的 Frame 支持加载、空、失败占位。

## 事件

无。

## 键盘操作

Tab 聚焦；方向键、Home/End 逐点读数；Escape 清除。

## 限制

计算到期损益，合约乘数由 Quantity 表达；价格采样数量由 Points 指定。
