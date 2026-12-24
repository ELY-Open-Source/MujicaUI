//go:build mujica_old

package chart_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleHistogram() {
	values := []float64{1, 2, 2, 3, 4, 5, 9, 10}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.Histogram(c, values, chart.HistogramOptions{Frame: chart.ChartFrame{Label: "Ages"}, BinWidth: 5})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWaterfallChart() {
	steps := []chart.WaterfallStep{
		{Label: "Tithes", Value: 12},
		{Label: "Repairs", Value: -5},
		{Label: "Year", Kind: chart.WaterfallTotal},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.WaterfallChart(c, steps, chart.WaterfallChartOptions{Frame: chart.ChartFrame{Label: "Ledger"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBulletChart() {
	target := 250.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.BulletChart(c, 270, chart.BulletChartOptions{Frame: chart.ChartFrame{Label: "Alms"}, Target: &target, Bands: []float64{150, 225, 300}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartBrush() {
	value := [2]float64{20, 60}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ChartBrush(c, &value, chart.ChartBrushOptions{Label: "Months", Max: 100, Step: 1, Values: []float64{2, 4, 3, 8, 5}})
	}
	ui.Render(view, 400, 160, 1)
}

func ExampleChartExport() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data, err := chart.ChartExport(c, func(c *ui.Context) {
			chart.SparkBar(c, []float64{3, -2, 5}, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}})
		}, chart.ChartExportOptions{Width: 300, Height: 100, Scale: 2})
		if err != nil {
			panic(err)
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			panic(err)
		}
		ui.Image(c, bitmap).Size(300, 100)
	}
	ui.Render(view, 400, 160, 1)
}

func ExampleParallelCoordinates() {
	filters := map[string][2]float64{}
	axes := []string{"Age", "Hymns", "Vigils"}
	rows := [][]float64{{20, 3, 9}, {35, 8, 2}, {50, 5, 5}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.ParallelCoordinates(c, &filters, axes, rows, chart.ParallelCoordinatesOptions{Frame: chart.ChartFrame{Label: "Monks"}, Names: []string{"Agnes", "Clare", "Hild"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMarketHeatmap() {
	var path []string
	root := chart.HeatNode{Name: "Market", Children: []chart.HeatNode{{Name: "Technology", Children: []chart.HeatNode{{Name: "AAPL", Cap: 3000, Change: 1.2}, {Name: "MSFT", Cap: 2800, Change: -0.6}}}, {Name: "Energy", Cap: 450, Change: -2.1}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chart.MarketHeatmap(c, &path, root, chart.MarketHeatmapOptions{Frame: chart.ChartFrame{Label: "Market"}})
		if r.Changed() || r.ValueChanged() || r.Retried() {
			fmt.Println(path, r.Point)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleDepthChart() {
	bids := []chart.DepthLevel{{Price: 99, Size: 10}, {Price: 98, Size: 20}}
	asks := []chart.DepthLevel{{Price: 101, Size: 15}, {Price: 102, Size: 25}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.DepthChart(c, bids, asks, chart.DepthChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleTimeRangeSelector() {
	value := chart.MarketRange{Preset: chart.Range1M}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.TimeRangeSelector(c, &value, chart.TimeRangeSelectorOptions{})
	}
	ui.Render(view, 640, 400, 1)
}
