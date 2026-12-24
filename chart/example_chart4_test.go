//go:build mujica_old

package chart_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExamplePieChart() {
	slices := []chart.ChartSlice{{Label: "Wax", Value: 50}, {Label: "Oil", Value: 30}, {Label: "Salt", Value: 4}, {Label: "Ash", Value: 3}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.PieChart(c, slices, chart.PieChartOptions{Frame: chart.ChartFrame{Label: "Stores"}, Donut: true, MinAngle: 20})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCalendarHeatmap() {
	year := 2026
	values := map[core.Date]float64{{Year: 2026, Month: time.March, Day: 4}: 5}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.CalendarHeatmap(c, &year, values, chart.CalendarHeatmapOptions{Frame: chart.ChartFrame{Label: "Prayers"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFunnelChart() {
	stages := []chart.ChartSlice{{Label: "Visitors", Value: 1000}, {Label: "Novices", Value: 400}, {Label: "Vows", Value: 100}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.FunnelChart(c, stages, chart.FunnelChartOptions{Frame: chart.ChartFrame{Label: "Order"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTreemap() {
	var path []string
	root := chart.ChartNode{Name: "Abbey", Children: []chart.ChartNode{
		{Name: "Library", Children: []chart.ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}}},
		{Name: "Kitchen", Value: 25},
	}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.Treemap(c, &path, root, chart.TreemapOptions{Frame: chart.ChartFrame{Label: "Rooms"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRealtimeChart() {
	buf := chart.NewRealtimeBuffer(600, "Bell")
	start := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	for i := range 60 {
		buf.Append(start.Add(time.Duration(i)*time.Second), float64(i%7))
	}
	var state chart.RealtimeChartState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.RealtimeChart(c, &state, buf, chart.RealtimeChartOptions{Frame: chart.ChartFrame{Label: "Sound"}, Window: 30 * time.Second})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartCrosshair() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		x := chart.ChartAxis(c, chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(c, chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		hair := chart.ChartCrosshair(c, chart.ChartCrosshairOptions{X: &x, Y: &y})
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
			x.Draw(p, plot)
			y.Draw(p, plot)
			hair.Draw(p, plot, x.Map(plot, 5), y.Map(plot, 70))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChordDiagram() {
	names := []string{"Nave", "Choir", "Crypt"}
	matrix := [][]float64{{0, 5, 2}, {4, 0, 1}, {1, 2, 0}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ChordDiagram(c, names, matrix, chart.ChordDiagramOptions{Frame: chart.ChartFrame{Label: "Paths"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleIndicatorPane() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	candles := []chart.Candle{
		{Time: at, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
		{Time: at.Add(time.Hour), Open: 102, High: 104, Low: 100, Close: 101, Volume: 1600},
		{Time: at.Add(2 * time.Hour), Open: 101, High: 105, Low: 100, Close: 104, Volume: 900},
	}
	var window chart.MarketView
	panes := chart.IndicatorPanes{Panes: []chart.IndicatorPaneSpec{{Kind: chart.IndicatorRSI, Params: []float64{2}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.IndicatorPane(c, candles, &window, &panes, chart.IndicatorPaneOptions{Height: 200, Label: "BTC"})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleIndicatorSelector() {
	var overlays []chart.IndicatorOverlay
	var panes chart.IndicatorPanes
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.IndicatorSelector(c, &overlays, &panes, chart.IndicatorSelectorOptions{})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleDrawingToolbar() {
	var drawings chart.DrawingTools
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.DrawingToolbar(c, &drawings, chart.DrawingToolbarOptions{Horizontal: true})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleCandleCountdown() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.CandleCountdown(c, "1h", chart.CandleCountdownOptions{Location: time.UTC})
	}
	ui.Render(view, 640, 400, 1)
}
