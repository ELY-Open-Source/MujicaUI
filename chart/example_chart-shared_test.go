package chart_test

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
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
	view := func() {
		chart.LineChart(series, chart.LineChartOptions{Frame: chart.ChartFrame{Label: "Chapel"}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAreaChart() {
	series := []chart.ChartSeries{
		{Name: "Matins", Values: []float64{3, 4, 6, 5}},
		{Name: "Vespers", Values: []float64{2, 3, 2, 4}},
	}
	view := func() {
		chart.AreaChart(series, chart.AreaChartOptions{Frame: chart.ChartFrame{Label: "Attendance"}, Stacked: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleBarChart() {
	categories := []string{"Nave", "Choir", "Crypt"}
	series := []chart.ChartSeries{{Name: "Gold", Values: []float64{4, -2, 3}}, {Name: "Silver", Values: []float64{2, 5, 1}}}
	view := func() {
		chart.BarChart(categories, series, chart.BarChartOptions{Frame: chart.ChartFrame{Label: "Tithes"}, Labels: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSparkline() {
	values := []float64{3, 5, 4, 7, 6, 9}
	view := func() {
		chart.Sparkline(values, chart.SparklineOptions{Frame: chart.ChartFrame{Label: "Bells"}, Kind: func() chart.SparklineKind { return chart.SparklineArea }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSparkBar() {
	values := []float64{3, -2, 4, 1, -3}
	view := func() {
		chart.SparkBar(values, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}, BarWidth: 10})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 100, 1)
}

func ExampleChartLegend() {
	hidden := ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return false })
	view := func() {
		k := core.Tokens()
		items := []chart.ChartLegendItem{{Name: "Pews", Color: k.Info}, {Name: "Candles", Color: k.Success, Shape: 1}}
		chart.ChartLegend(hidden, items, chart.ChartLegendOptions{MaxItems: 1})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 200, 1)
}

func ExampleChartTooltip() {
	view := func() {
		k := core.Tokens()
		chart.ChartTooltip(func() (float32, float32) { return 40, 40 }, func() []chart.ChartTooltipLine {
			return []chart.ChartTooltipLine{{Text: "Lauds"}, {Text: "Pews 5", Color: k.Info}, {Text: "Candles 2", Color: k.Success, Shape: 1}}
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 200, 1)
}

func ExampleChartAxis() {
	view := func() {
		axis := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Kind: chart.AxisLog, Min: 1, Max: 1000})
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			axis.Draw(p, ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleChartGrid() {
	view := func() {
		x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		grid := chart.ChartGrid(chart.ChartGridOptions{X: &x, Y: &y, Minor: 2})
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
			grid.Draw(p, plot)
			x.Draw(p, plot)
			y.Draw(p, plot)
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleChartCrosshair() {
	view := func() {
		x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		hair := chart.ChartCrosshair(chart.ChartCrosshairOptions{X: &x, Y: &y})
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
			x.Draw(p, plot)
			y.Draw(p, plot)
			hair.Draw(p, plot, x.Map(plot, 5), y.Map(plot, 70))
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleChartAnnotation() {
	notes := ui.NewSignalFunc([]chart.ChartNote{{Kind: chart.NoteHLine, Value: 50, Text: "Goal", Draggable: true}, {Kind: chart.NoteBand, Value: 6, End: 8, Text: "Lent"}}, slices.Equal[[]chart.ChartNote])
	inset := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60} }
	view := func() {
		x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
		y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
		annotation := chart.ChartAnnotation(notes, chart.ChartAnnotationOptions{X: &x, Y: &y})
		box := ui.Box()
		box.Style(s.Size(s.Fill, s.Fill)).Focusable().Label("Annotations").Draw(func(p *ui.Painter, r ui.Rect) {
			plot := inset(r)
			x.Draw(p, plot)
			y.Draw(p, plot)
			annotation.Draw(p, plot)
		})
		annotation.Drag(box, inset)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleChartEmptyState() {
	view := func() {
		chart.ChartEmptyState(func() data.DataStatus { return data.DataFailed }, chart.ChartEmptyStateOptions{Height: 180, Error: func() string { return "The archive did not answer" }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 240, 1)
}

func ExampleChartSync() {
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
}

func ExampleChartTypeSwitcher() {
	value := ui.NewSignal(chart.ChartCandles)
	view := func() {
		chart.ChartTypeSwitcher(value)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleChartBrush() {
	value := ui.NewSignal([2]float64{20, 60})
	view := func() {
		chart.ChartBrush(value, chart.ChartBrushOptions{Label: "Months", Max: 100, Step: 1, Values: []float64{2, 4, 3, 8, 5}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 160, 1)
}

func ExampleChartExport() {
	view := func() {
		saved := ui.NewSignal(0)
		ui.ButtonBase().Label("Export").OnClick(func() {
			data, err := chart.ChartExport(func() {
				chart.SparkBar([]float64{3, -2, 5}, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}})
			}, chart.ChartExportOptions{Width: 300, Height: 100, Scale: 2})
			if err != nil {
				panic(err)
			}
			saved.Set(len(data))
		}).Children(func() { ui.Text("Export") })
		ui.Textf("%d bytes", saved)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 160, 1)
}
