package main

const mktCode141 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode142 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.OHLCChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode143 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	raw := ui.NewSignal(false)
	view := func() {
		chart.HeikinAshiChart(candles, window, raw, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode144 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	points := []chart.QuotePoint{{Time: at, Price: 101, Volume: 100}, {Time: at.Add(time.Hour), Price: 103, Volume: 200}}
	view := func() {
		chart.LineQuoteChart(points, chart.LineQuoteChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, PrevClose: 100, RegularOpen: at.Add(30 * time.Minute), RegularClose: at.Add(45 * time.Minute)})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode145 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.VolumeChart(candles, window, chart.VolumeChartOptions{Frame: chart.ChartFrame{Label: "Volume"}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode146 = `	bids := []chart.DepthLevel{{Price: 99, Size: 10}, {Price: 98, Size: 20}}
	asks := []chart.DepthLevel{{Price: 101, Size: 15}, {Price: 102, Size: 25}}
	view := func() {
		chart.DepthChart(bids, asks, chart.DepthChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode147 = `	bins := []chart.ProfileBin{{Low: 99, High: 100, Volume: 30}, {Low: 100, High: 101, Volume: 80}, {Low: 101, High: 102, Volume: 40}}
	view := func() {
		chart.VolumeProfile(bins, chart.VolumeProfileOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode148 = `	state := ui.NewSignal(chart.MultiChartState{Count: 2})
	view := func() {
		chart.MultiChartLayout(state, chart.MultiChartLayoutOptions{Height: 200}, func(i int, cell *ui.Signal[chart.ChartCell]) {
			symbol := ui.NewSignal(cell.Peek().Symbol)
			ui.Watch(func() string { return cell.Get().Symbol }, func(v, _ string) { symbol.Set(v) })
			field, _ := input.TextInput(symbol, input.TextInputOptions{Label: "Symbol"})
			field.OnChange(func() {
				v := cell.Peek()
				v.Symbol = symbol.Peek()
				cell.Set(v)
			})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode149 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode150 = `	value := ui.NewSignal(chart.MarketRange{Preset: chart.Range1M})
	view := func() {
		chart.TimeRangeSelector(value, chart.TimeRangeSelectorOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode151 = `	value := ui.NewSignal(chart.Interval("1h"))
	favorites := ui.NewSignalFunc([]chart.Interval{"1m", "1h", "1D"}, slices.Equal[[]chart.Interval])
	view := func() {
		chart.IntervalSelector(value, favorites)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode152 = `	value := ui.NewSignal(chart.ChartCandles)
	view := func() {
		chart.ChartTypeSwitcher(value)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode153 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	overlays := ui.NewSignalFunc([]chart.IndicatorOverlay{{Kind: chart.IndicatorMA, Params: []float64{2}}}, nil)
	view := func() {
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Overlays: overlays.Get})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode154 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode155 = `	overlays := ui.NewSignalFunc[[]chart.IndicatorOverlay](nil, nil)
	panes := ui.NewSignalFunc(chart.IndicatorPanes{}, nil)
	view := func() {
		chart.IndicatorSelector(overlays, panes)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode156 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	drawings := chart.DrawingTools{Tool: chart.ToolTrendLine}
	view := func() {
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Drawings: &drawings})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode157 = `	var drawings chart.DrawingTools
	view := func() {
		chart.DrawingToolbar(&drawings, chart.DrawingToolbarOptions{Horizontal: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode158 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	symbols := ui.NewSignalFunc([]chart.CompareSymbol{{Name: "ETH", Closes: []float64{20, 21, 23}}}, nil)
	view := func() {
		chart.CompareLegend(symbols)
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Compare: symbols})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode159 = `	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	alerts := ui.NewSignalFunc([]chart.PriceAlertLine{{ID: "take-profit", Price: 105}}, nil)
	triggered := ui.NewSignal("")
	view := func() {
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Alerts: alerts, OnAlert: func(alert chart.PriceAlertLine, last chart.Candle) {
			triggered.Set(alert.ID)
		}})
		ui.Text(triggered.Get)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`

const mktCode160 = `	view := func() {
		chart.CandleCountdown("1h", chart.CandleCountdownOptions{Location: time.UTC})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)`
