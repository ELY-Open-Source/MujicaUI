package chart_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleCandlestickChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.CandlestickChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleOHLCChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.OHLCChart(candles, window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleHeikinAshiChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleVolumeChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	window := ui.NewSignal(chart.MarketView{})
	view := func() {
		chart.VolumeChart(candles, window, chart.VolumeChartOptions{Frame: chart.ChartFrame{Label: "Volume"}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleIndicatorOverlay() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleDrawingTools() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleCompareSymbol() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExamplePriceAlertLine() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleIndicatorPane() {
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
}

func ExampleIndicatorSelector() {
	overlays := ui.NewSignalFunc[[]chart.IndicatorOverlay](nil, nil)
	panes := ui.NewSignalFunc(chart.IndicatorPanes{}, nil)
	view := func() {
		chart.IndicatorSelector(overlays, panes)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleDrawingToolbar() {
	var drawings chart.DrawingTools
	view := func() {
		chart.DrawingToolbar(&drawings, chart.DrawingToolbarOptions{Horizontal: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}
