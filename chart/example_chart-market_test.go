package chart_test

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleIntervalSelector() {
	value := ui.NewSignal(chart.Interval("1h"))
	favorites := ui.NewSignalFunc([]chart.Interval{"1m", "1h", "1D"}, slices.Equal[[]chart.Interval])
	view := func() {
		chart.IntervalSelector(value, favorites)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleMultiChartLayout() {
	state := ui.NewSignal(chart.MultiChartState{Count: 2})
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
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleCandleCountdown() {
	view := func() {
		chart.CandleCountdown("1h", chart.CandleCountdownOptions{Location: time.UTC})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleTimeRangeSelector() {
	value := ui.NewSignal(chart.MarketRange{Preset: chart.Range1M})
	view := func() {
		chart.TimeRangeSelector(value, chart.TimeRangeSelectorOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleVolumeProfile() {
	bins := []chart.ProfileBin{{Low: 99, High: 100, Volume: 30}, {Low: 100, High: 101, Volume: 80}, {Low: 101, High: 102, Volume: 40}}
	view := func() {
		chart.VolumeProfile(bins, chart.VolumeProfileOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleDepthChart() {
	bids := []chart.DepthLevel{{Price: 99, Size: 10}, {Price: 98, Size: 20}}
	asks := []chart.DepthLevel{{Price: 101, Size: 15}, {Price: 102, Size: 25}}
	view := func() {
		chart.DepthChart(bids, asks, chart.DepthChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleLineQuoteChart() {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	points := []chart.QuotePoint{{Time: at, Price: 101, Volume: 100}, {Time: at.Add(time.Hour), Price: 103, Volume: 200}}
	view := func() {
		chart.LineQuoteChart(points, chart.LineQuoteChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, PrevClose: 100, RegularOpen: at.Add(30 * time.Minute), RegularClose: at.Add(45 * time.Minute)})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
}

func ExampleRealtimeChart() {
	buf := chart.NewRealtimeBuffer(600, "Bell")
	start := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	for i := range 60 {
		buf.Append(start.Add(time.Duration(i)*time.Second), float64(i%7))
	}
	state := ui.NewSignal(chart.RealtimeChartState{})
	view := func() {
		chart.RealtimeChart(state, buf, chart.RealtimeChartOptions{Frame: chart.ChartFrame{Label: "Sound"}, Window: 30 * time.Second})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMarketHeatmap() {
	path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	root := chart.HeatNode{Name: "Market", Children: []chart.HeatNode{{Name: "Technology", Children: []chart.HeatNode{{Name: "AAPL", Cap: 3000, Change: 1.2}, {Name: "MSFT", Cap: 2800, Change: -0.6}}}, {Name: "Energy", Cap: 450, Change: -2.1}}}
	view := func() {
		heat := chart.MarketHeatmap(path, func() chart.HeatNode { return root }, chart.MarketHeatmapOptions{Frame: chart.ChartFrame{Label: "Market"}})
		heat.OnChange(func() { fmt.Println(path.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
}
