# 149 ChartSync

## 用途

多图十字光标与时间范围同步；可逐图解除。

## 最小示例

```go
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	var sync chart.ChartSync
	view := func() {
		sync.Link("price")
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Sync: &sync, SyncID: "price"})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CandlestickChart[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], opts CandlestickOptions) ui.Element

type CandlestickOptions struct {
	Frame ChartFrame
	Type  ChartType
	// Decimals of prices; zero means 2.
	Decimals int
	// Overlays draw indicators over the prices.
	Overlays func() []IndicatorOverlay
	// Compare switches the chart to normalized percent prices.
	Compare *ui.Signal[[]CompareSymbol]
	// Alerts provides draggable lines and price-crossing callbacks.
	Alerts  *ui.Signal[[]PriceAlertLine]
	OnAlert func(a PriceAlertLine, last Candle)
	// Drawings, when set, takes clicks for the current tool.
	Drawings *DrawingTools
	// Sync links the window and crosshair under SyncID.
	Sync   *ChartSync
	SyncID string
}
```

Count、Start、End 保存共享时间窗口；不同周期按时间边界映射；Cursor 保存时间光标；Unlinked 按稳定图表 ID 解联。通过 CandlestickOptions 或 VolumeChartOptions 的 Sync 接入。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAlert`。

## 键盘操作

Tab 聚焦 Link 开关，Space 切换关联；图表方向键移动同步光标。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
