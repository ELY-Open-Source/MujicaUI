//go:build mujica_old

package chart_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleBarChart() {
	categories := []string{"Nave", "Choir", "Crypt"}
	series := []chart.ChartSeries{{Name: "Gold", Values: []float64{4, -2, 3}}, {Name: "Silver", Values: []float64{2, 5, 1}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.BarChart(c, categories, series, chart.BarChartOptions{Frame: chart.ChartFrame{Label: "Tithes"}, Labels: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRadarChart() {
	axes := []string{"Voice", "Latin", "Chant", "Organ"}
	series := []chart.ChartSeries{{Name: "Agnès", Values: []float64{8, 6, 9, 4}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.RadarChart(c, axes, series, chart.RadarChartOptions{Frame: chart.ChartFrame{Label: "Skills"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSparkline() {
	values := []float64{3, 5, 4, 7, 6, 9}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.Sparkline(c, values, chart.SparklineOptions{Frame: chart.ChartFrame{Label: "Bells"}, Kind: chart.SparklineArea})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleGauge() {
	segments := []chart.GaugeSegment{{To: 60, Label: "Calm", Tone: chart.GaugeGood}, {To: 100, Label: "Crowded", Tone: chart.GaugeDanger}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.Gauge(c, 72, chart.GaugeOptions{Frame: chart.ChartFrame{Label: "Nave"}, Max: 100, Unit: "%", Segments: segments})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleNetworkGraph() {
	var state chart.NetworkGraphState
	nodes := []chart.GraphNode{{ID: "a", Label: "Abbot"}, {ID: "b", Label: "Prior"}, {ID: "c", Label: "Novice"}}
	edges := []chart.GraphEdge{{From: "a", To: "b"}, {From: "b", To: "c"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.NetworkGraph(c, &state, nodes, edges, chart.NetworkGraphOptions{Frame: chart.ChartFrame{Label: "House"}, Force: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChartGrid() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		x := chart.ChartAxis(c, chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(c, chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		grid := chart.ChartGrid(c, chart.ChartGridOptions{X: &x, Y: &y, Minor: 2})
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
			grid.Draw(p, plot)
			x.Draw(p, plot)
			y.Draw(p, plot)
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSparkBar() {
	values := []float64{3, -2, 4, 1, -3}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.SparkBar(c, values, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}, BarWidth: 10})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleVolumeProfile() {
	bins := []chart.ProfileBin{{Low: 99, High: 100, Volume: 30}, {Low: 100, High: 101, Volume: 80}, {Low: 101, High: 102, Volume: 40}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.VolumeProfile(c, bins, chart.VolumeProfileOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(view, 640, 400, 1)
}

func ExampleIntervalSelector() {
	value := chart.Interval("1h")
	favorites := []chart.Interval{"1m", "1h", "1D"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chart.IntervalSelector(c, &value, &favorites, chart.IntervalSelectorOptions{})
	}
	ui.Render(view, 640, 400, 1)
}
