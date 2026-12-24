//go:build mujica_old

package chart_test

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleScatterChart() {
	var selected []chart.ScatterKey
	groups := []chart.ScatterGroup{{Name: "Monks", Points: []chart.ScatterPoint{{X: 1, Y: 2, Size: 4}, {X: 3, Y: 5, Size: 9}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ScatterChart(c, &selected, groups, chart.ScatterChartOptions{Frame: chart.ChartFrame{Label: "Choir"}, Bubbles: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHeatmapChart() {
	rows, cols := []string{"Mon", "Tue"}, []string{"Matins", "Lauds", "Vespers"}
	values := [][]float64{{1, 4, 9}, {3, math.NaN(), 7}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.HeatmapChart(c, rows, cols, values, chart.HeatmapChartOptions{Frame: chart.ChartFrame{Label: "Hours"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBoxPlot() {
	groups := []chart.BoxGroup{{Name: "Choir", Values: []float64{1, 2, 3, 4, 5, 40}}, {Name: "Nave", Values: []float64{4, 5, 6, 7}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.BoxPlot(c, groups, chart.BoxPlotOptions{Frame: chart.ChartFrame{Label: "Hymns"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSunburst() {
	var path []string
	root := chart.ChartNode{Name: "Abbey", Children: []chart.ChartNode{
		{Name: "Library", Children: []chart.ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}}},
		{Name: "Kitchen", Value: 25},
	}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.Sunburst(c, &path, root, chart.SunburstOptions{Frame: chart.ChartFrame{Label: "Rooms"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSankeyChart() {
	nodes := []chart.SankeyNode{{ID: "tithe", Label: "Tithes"}, {ID: "fund", Label: "Fund"}, {ID: "roof", Label: "Roof"}}
	links := []chart.SankeyLink{{From: "tithe", To: "fund", Value: 60}, {From: "fund", To: "roof", Value: 50}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.SankeyChart(c, nodes, links, chart.SankeyChartOptions{Frame: chart.ChartFrame{Label: "Money"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTrendIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.TrendIndicator(c, 12.5, chart.TrendIndicatorOptions{Precision: 1, Unit: "%", Note: "vs Lent"})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleViolinPlot() {
	groups := []chart.BoxGroup{{Name: "Choir", Values: []float64{1, 2, 3, 4, 7, 9}}, {Name: "Nave", Values: []float64{2, 4, 5, 6, 8}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ViolinPlot(c, groups, chart.ViolinPlotOptions{Frame: chart.ChartFrame{Label: "Hymns"}, Bandwidth: 1})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDensityPlot() {
	groups := []chart.BoxGroup{{Name: "Matins", Values: []float64{1, 2, 2, 3, 7}}, {Name: "Vespers", Values: []float64{3, 4, 5, 6, 6}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.DensityPlot(c, groups, chart.DensityPlotOptions{Frame: chart.ChartFrame{Label: "Ages"}, Bandwidth: 1, Points: 128})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLineQuoteChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	points := []chart.QuotePoint{{Time: at, Price: 101, Volume: 100}, {Time: at.Add(time.Hour), Price: 103, Volume: 200}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.LineQuoteChart(c, points, chart.LineQuoteChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, PrevClose: 100, RegularOpen: at.Add(30 * time.Minute), RegularClose: at.Add(45 * time.Minute)})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleMultiChartLayout() {
	state := chart.MultiChartState{Count: 2}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.MultiChartLayout(c, &state, chart.MultiChartLayoutOptions{Height: 200}, func(i int, cell *chart.ChartCell) {
			input.TextInput(c, &cell.Symbol, input.TextInputOptions{Label: "Symbol"})
		})
	}
	ui.Render(view, 640, 400, 1)
}
