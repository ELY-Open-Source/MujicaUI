package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

type mktDemoState struct {
	candles                                *ui.Signal[[]chart.Candle]
	points                                 []chart.QuotePoint
	bids, asks                             []chart.DepthLevel
	bins                                   []chart.ProfileBin
	window, second                         *ui.Signal[chart.MarketView]
	sync                                   chart.ChartSync
	layout                                 *ui.Signal[chart.MultiChartState]
	interval                               *ui.Signal[chart.Interval]
	favorites                              *ui.Signal[[]chart.Interval]
	rangeValue                             *ui.Signal[chart.MarketRange]
	chartType                              *ui.Signal[chart.ChartType]
	overlays                               *ui.Signal[[]chart.IndicatorOverlay]
	panes                                  *ui.Signal[chart.IndicatorPanes]
	drawings                               chart.DrawingTools
	compare                                *ui.Signal[[]chart.CompareSymbol]
	alerts                                 *ui.Signal[[]chart.PriceAlertLine]
	status                                 *ui.Signal[string]
	disabled, raw, redUp, hidden, extended *ui.Signal[bool]
	previous, fraction                     *ui.Signal[float64]
}

// mktCompare is the compared symbol the demo starts with and restores.
func mktCompare() []chart.CompareSymbol {
	closes := make([]float64, 180)
	for i := range closes {
		closes[i] = 20 + float64(i)*0.08
	}
	return []chart.CompareSymbol{{Name: "ETH", Closes: closes}}
}

func mktInitial() *mktDemoState {
	s := &mktDemoState{
		status: ui.NewSignal("Ready"), interval: ui.NewSignal(chart.Interval("1h")),
		favorites: ui.NewSignalFunc([]chart.Interval{"1m", "1h", "1D"}, slices.Equal[[]chart.Interval]),
		previous:  ui.NewSignal(100.0), fraction: ui.NewSignal(0.7), extended: ui.NewSignal(true),
		disabled: ui.NewSignal(false), raw: ui.NewSignal(false), redUp: ui.NewSignal(false), hidden: ui.NewSignal(false),
		window: ui.NewSignal(chart.MarketView{}), second: ui.NewSignal(chart.MarketView{}),
		rangeValue: ui.NewSignal(chart.MarketRange{}), chartType: ui.NewSignal(chart.ChartCandles),
	}
	start := time.Date(2026, 10, 5, 8, 0, 0, 0, time.UTC)
	price := 100.0
	var candles []chart.Candle
	for i := range 180 {
		closeAt := price + math.Sin(float64(i)*0.7)*1.5 + math.Cos(float64(i)*0.13)*0.8
		candles = append(candles, chart.Candle{Time: start.Add(time.Duration(i) * time.Hour), Open: price, High: max(price, closeAt) + 0.8, Low: min(price, closeAt) - 0.7, Close: closeAt, Volume: 1000 + float64(i%17)*130})
		s.points = append(s.points, chart.QuotePoint{Time: start.Add(time.Duration(i) * 5 * time.Minute), Price: 100 + 2*math.Sin(float64(i)/10), Volume: 100 + float64(i%7)*20})
		price = closeAt
	}
	for i := range 40 {
		s.bids = append(s.bids, chart.DepthLevel{Price: 99.9 - float64(i)*0.1, Size: float64(10 + i*3)})
		s.asks = append(s.asks, chart.DepthLevel{Price: 100.1 + float64(i)*0.1, Size: float64(8 + i*4)})
	}
	s.candles = ui.NewSignalFunc(candles, slices.Equal[[]chart.Candle])
	s.bins = chart.VolumeProfileOf(candles, 24)
	s.compare = ui.NewSignalFunc(mktCompare(), func(a, b []chart.CompareSymbol) bool {
		return slices.EqualFunc(a, b, func(a, b chart.CompareSymbol) bool { return a.Name == b.Name && slices.Equal(a.Closes, b.Closes) })
	})
	s.alerts = ui.NewSignalFunc([]chart.PriceAlertLine{{ID: "target", Price: 104, Label: "Target"}}, slices.Equal[[]chart.PriceAlertLine])
	s.overlays = ui.NewSignalFunc([]chart.IndicatorOverlay{{Kind: chart.IndicatorMA, Params: []float64{10}}}, func(a, b []chart.IndicatorOverlay) bool {
		return slices.EqualFunc(a, b, func(a, b chart.IndicatorOverlay) bool { return fmt.Sprint(a) == fmt.Sprint(b) })
	})
	s.panes = ui.NewSignalFunc(chart.IndicatorPanes{Panes: []chart.IndicatorPaneSpec{{Kind: chart.IndicatorMACD}, {Kind: chart.IndicatorRSI}}}, func(a, b chart.IndicatorPanes) bool {
		return fmt.Sprint(a) == fmt.Sprint(b)
	})
	layout := chart.MultiChartState{Count: 2}
	for i := range layout.Cells {
		layout.Cells[i] = chart.ChartCell{Symbol: fmt.Sprintf("Symbol %d", i+1), Interval: "1h"}
	}
	s.layout = ui.NewSignal(layout)
	return s
}

func mktControls(s *mktDemoState, log func(string)) chart.ChartFrame {
	ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
		var states []input.SelectOption[string]
		for _, v := range c1Statuses {
			states = append(states, input.SelectOption[string]{Value: v, Label: v})
		}
		input.Select(s.status, states, input.SelectOptions{Label: "Data state"}).OnChange(func() { log("Data state: " + s.status.Peek()) })
		mktCheck(s.disabled, "Disabled", "Disabled", log)
		mktCheck(s.redUp, "Red up", "Red up", log)
	})
	return chart.ChartFrame{Label: "BTC", Height: 220, Error: func() string { return "Archive unavailable" }, Status: func() data.DataStatus {
		switch s.status.Get() {
		case "Loading":
			return data.DataLoading
		case "Failed":
			return data.DataFailed
		}
		return data.DataReady
	}}
}

// mktCheck is a check box that logs under name.
func mktCheck(value *ui.Signal[bool], label, name string, log func(string)) {
	input.Checkbox(value, label, input.CheckboxOptions{}).OnChange(func() { log(fmt.Sprintf("%s: %v", name, value.Peek())) })
}

func mktLog(log func(string), name string, f chart.ChartFrame) chart.ChartFrame {
	f.OnPoint = func(i int) { log(fmt.Sprintf("%s: point %d", name, i)) }
	f.OnRetry = func() { log(name + ": retry") }
	return f
}
