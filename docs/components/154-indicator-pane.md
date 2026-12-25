# 154 IndicatorPane

## 用途

副图 MACD、RSI、KDJ、OBV；多副图堆叠与高度调整。

## 最小示例

```go
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	panes := ui.NewSignalFunc(chart.IndicatorPanes{Panes: []chart.IndicatorPaneSpec{{Kind: chart.IndicatorRSI, Params: []float64{2}}}}, nil)
	view := func() {
		chart.IndicatorPane(candles, window, panes, chart.IndicatorPaneOptions{Height: 200, Label: "BTC"})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IndicatorPane[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], panes *ui.Signal[IndicatorPanes], opts IndicatorPaneOptions) ui.Element

type IndicatorPaneOptions struct {
	// Height defaults to 140 per pane.
	Height float32
	// Label prefixes each pane's accessible name, as the symbol.
	Label  string
	Status func() data.DataStatus
	Error  func() string
	Empty  func() string
	// OnRemove runs after a pane was closed, with its index.
	OnRemove func(i int)
	// OnResize runs on finished height changes, for saving.
	OnResize func()
	// OnPoint runs as a pane's readout moves to another mark; -1 is none.
	OnPoint func(pane, i int)
}
```

Panes 为 MACD、RSI、KDJ、OBV 配置；Sizes 保存高度比例；Height 默认每副图 140 DIP，最小高度覆盖标题、图例、读数和 40 DIP 绘图区；Label 为无障碍名称前缀；Status、Error、Empty 设置等尺寸占位。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRemove`、`OnResize`、`OnPoint`。

## 键盘操作

Tab 聚焦图表；方向键移动数据读数并朗读；Home/End 到首尾；Escape 清除读数。主图与副图通过 +/- 缩放、Shift+左右方向键平移。 

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
