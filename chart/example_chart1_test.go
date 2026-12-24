//go:build mujica_old

package chart_test

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func ExampleLineChart() {
	series := []chart.ChartSeries{
		{Name: "Pews", Values: []float64{3, 5, math.NaN(), 4, 8}},
		{Name: "Candles", Values: []float64{5, 2, 6, 7, 1}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.LineChart(c, series, chart.LineChartOptions{Frame: chart.ChartFrame{Label: "Chapel"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAreaChart() {
	series := []chart.ChartSeries{
		{Name: "Matins", Values: []float64{3, 4, 6, 5}},
		{Name: "Vespers", Values: []float64{2, 3, 2, 4}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.AreaChart(c, series, chart.AreaChartOptions{Frame: chart.ChartFrame{Label: "Attendance"}, Stacked: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartLegend() {
	hidden := map[string]bool{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		k := core.Tokens(c)
		items := []chart.ChartLegendItem{{Name: "Pews", Color: k.Info}, {Name: "Candles", Color: k.Success, Shape: 1}}
		chart.ChartLegend(c, &hidden, items, chart.ChartLegendOptions{MaxItems: 1})
	}
	ui.Render(view, 400, 200, 1)
}

func ExampleChartTooltip() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		k := core.Tokens(c)
		chart.ChartTooltip(c, 40, 40, []chart.ChartTooltipLine{{Text: "Lauds"}, {Text: "Pews 5", Color: k.Info}, {Text: "Candles 2", Color: k.Success, Shape: 1}})
	}
	ui.Render(view, 400, 200, 1)
}

func ExampleChartAxis() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		axis := chart.ChartAxis(c, chart.ChartAxisOptions{Side: chart.SideLeft, Kind: chart.AxisLog, Min: 1, Max: 1000})
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			axis.Draw(p, ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartAnnotation() {
	notes := []chart.ChartNote{{Kind: chart.NoteHLine, Value: 50, Text: "Goal", Draggable: true}, {Kind: chart.NoteBand, Value: 6, End: 8, Text: "Lent"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		x := chart.ChartAxis(c, chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(c, chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		annotation := chart.ChartAnnotation(c, notes, chart.ChartAnnotationOptions{X: &x, Y: &y})
		box := ui.Box(c).Fill().Focusable().Label("Annotations")
		b := box.Bounds()
		annotation.Drag(box, ui.Rect{X: 60, Y: 20, W: b.W - 80, H: b.H - 60})
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
			x.Draw(p, plot)
			y.Draw(p, plot)
			annotation.Draw(p, plot)
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartEmptyState() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ChartEmptyState(c, data.DataFailed, chart.ChartEmptyStateOptions{Height: 180, Error: "The archive did not answer"})
	}
	ui.Render(view, 400, 240, 1)
}

func ExampleChartSync() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	var window chart.MarketView
	var sync chart.ChartSync
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		sync.Link(c, "price")
		chart.CandlestickChart(c, candles, &window, chart.CandlestickOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, Sync: &sync, SyncID: "price"})
	}
	ui.Render(view, 640, 400, 1)
}
