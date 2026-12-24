package chart_test

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleScatterChart() {
	selected := ui.NewSignalFunc([]chart.ScatterKey(nil), nil)
	groups := []chart.ScatterGroup{{Name: "Monks", Points: []chart.ScatterPoint{{X: 1, Y: 2, Size: 4}, {X: 3, Y: 5, Size: 9}}}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.ScatterChart(selected, groups, chart.ScatterChartOptions{Frame: chart.ChartFrame{Label: "Choir"}, Bubbles: true})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHeatmapChart() {
	rows, cols := []string{"Mon", "Tue"}, []string{"Matins", "Lauds", "Vespers"}
	values := [][]float64{{1, 4, 9}, {3, math.NaN(), 7}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.HeatmapChart(rows, cols, values, chart.HeatmapChartOptions{Frame: chart.ChartFrame{Label: "Hours"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBoxPlot() {
	groups := []chart.BoxGroup{{Name: "Choir", Values: []float64{1, 2, 3, 4, 5, 40}}, {Name: "Nave", Values: []float64{4, 5, 6, 7}}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.BoxPlot(groups, chart.BoxPlotOptions{Frame: chart.ChartFrame{Label: "Hymns"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleViolinPlot() {
	groups := []chart.BoxGroup{{Name: "Choir", Values: []float64{1, 2, 3, 4, 7, 9}}, {Name: "Nave", Values: []float64{2, 4, 5, 6, 8}}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.ViolinPlot(groups, chart.ViolinPlotOptions{Frame: chart.ChartFrame{Label: "Hymns"}, Bandwidth: func() float64 { return 1 }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDensityPlot() {
	groups := []chart.BoxGroup{{Name: "Matins", Values: []float64{1, 2, 2, 3, 7}}, {Name: "Vespers", Values: []float64{3, 4, 5, 6, 6}}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.DensityPlot(groups, chart.DensityPlotOptions{Frame: chart.ChartFrame{Label: "Ages"}, Bandwidth: func() float64 { return 1 }, Points: 128})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCalendarHeatmap() {
	year := ui.NewSignal(2026)
	values := map[core.Date]float64{{Year: 2026, Month: time.March, Day: 4}: 5}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.CalendarHeatmap(year, func() map[core.Date]float64 { return values }, chart.CalendarHeatmapOptions{Frame: chart.ChartFrame{Label: "Prayers"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFunnelChart() {
	stages := []chart.ChartSlice{{Label: "Visitors", Value: 1000}, {Label: "Novices", Value: 400}, {Label: "Vows", Value: 100}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.FunnelChart(stages, chart.FunnelChartOptions{Frame: chart.ChartFrame{Label: "Order"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleGauge() {
	segments := []chart.GaugeSegment{{To: 60, Label: "Calm", Tone: chart.GaugeGood}, {To: 100, Label: "Crowded", Tone: chart.GaugeDanger}}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.Gauge(72.0, chart.GaugeOptions{Frame: chart.ChartFrame{Label: "Nave"}, Max: 100, Unit: "%", Segments: segments})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHistogram() {
	values := []float64{1, 2, 2, 3, 4, 5, 9, 10}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.Histogram(values, chart.HistogramOptions{Frame: chart.ChartFrame{Label: "Ages"}, BinWidth: 5})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWaterfallChart() {
	steps := []chart.WaterfallStep{
		{Label: "Tithes", Value: 12},
		{Label: "Repairs", Value: -5},
		{Label: "Year", Kind: chart.WaterfallTotal},
	}
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.WaterfallChart(steps, chart.WaterfallChartOptions{Frame: chart.ChartFrame{Label: "Ledger"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBulletChart() {
	target := 250.0
	view := func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			chart.BulletChart(270.0, chart.BulletChartOptions{Frame: chart.ChartFrame{Label: "Alms"}, Target: &target, Bands: []float64{150, 225, 300}})
		})
	}
	ui.Render(view, 400, 300, 1)
}
