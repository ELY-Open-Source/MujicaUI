package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/finance"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// marketsFrame shows the state picker and returns the chart frame that follows it.
func marketsFrame(label string, log func(string)) (chart.ChartFrame, func() bool) {
	status := marketsStatusPicker(log)
	frame := chart.ChartFrame{Label: label, Error: func() string { return "Sample failed" }, Status: func() data.DataStatus {
		switch status.Get() {
		case 1:
			return data.DataLoading
		case 3:
			return data.DataFailed
		}
		return data.DataReady
	}}
	frame.OnPoint = func(i int) { log(fmt.Sprint(i)) }
	frame.OnRetry = func() { log(fmt.Sprint(-1)) }
	return frame, func() bool { return status.Get() == 2 }
}

func marketsSymbolBadgeDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	symbol := finance.MarketSymbol{ID: "AAPL", Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}
	kind := ui.NewSignal("Stock")
	input.RadioGroup(kind, []input.RadioItem[string]{{Value: "Stock", Label: "Stock"}, {Value: "ETF", Label: "ETF"}}, input.RadioGroupOptions{Horizontal: true}).
		OnChange(func() { log(kind.Peek()) })
	marketsBody(disabled, func() {
		ui.DynamicOn(kind.Get, func(kind string) {
			now := symbol
			now.Type = kind
			finance.SymbolBadge(now, finance.SymbolBadgeOptions{OnClick: func() { log(now.Code) }})
		})
	})
}

func marketsMarketHeatmapDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	path := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	full := chart.HeatNode{Name: "Market", Children: []chart.HeatNode{{Name: "Technology", Children: []chart.HeatNode{{Name: "AAPL", Cap: 3000, Change: 1.2}, {Name: "MSFT", Cap: 2800, Change: -0.6}}}, {Name: "Energy", Cap: 450, Change: -2.1}}}
	frame, empty := marketsFrame("MarketHeatmap", log)
	report := func(point int) {
		now := path.Peek()
		log(fmt.Sprint(&now, point))
	}
	frame.OnPoint = report
	frame.OnRetry = func() { report(-1) }
	ui.Watch(empty, func(none, _ bool) {
		if none && len(path.Peek()) > 0 {
			path.Set(nil)
			log("path reset: empty data")
		}
	})
	root := func() chart.HeatNode {
		now := full
		if empty() {
			now.Children = nil
		}
		return now
	}
	scale := marketsSlider("Color scale", "", 3, 1, 10, 1, log)
	marketsBody(disabled, func() {
		ui.DynamicOn(scale.Get, func(scale float64) {
			chart.MarketHeatmap(path, root, chart.MarketHeatmapOptions{Frame: frame, Scale: scale}).OnChange(func() { report(-1) })
		})
	})
}

func marketsScreenerDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	conditions := ui.NewSignalFunc([]finance.ScreenerCondition{}, slices.Equal[[]finance.ScreenerCondition])
	fields := []finance.ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
	rows := []finance.ScreenerRow{{ID: "AAPL", Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {ID: "XOM", Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
	status, empty, failure := marketsDataState(log)
	selected, order := ui.NewSignal(""), ui.NewSignal(ui.SortOrder{})
	report := func() { log(fmt.Sprint(conditions.Peek())) }
	ui.Watch(selected.Get, func(_, _ string) { report() })
	ui.Watch(order.Get, func(_, _ ui.SortOrder) { report() })
	marketsBody(disabled, func() {
		finance.Screener(conditions, fields, marketsRows(status, empty, rows), finance.ScreenerOptions{Status: status, Error: failure, Selected: selected, Sort: order, OnSave: report}).OnChange(report)
	})
}

func marketsMarketOverviewDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	indices := []finance.IndexQuote{{ID: "spx", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: []float64{5700, 5730, 5720, 5751}}}
	advancing := marketsSlider("Advancing", "", 2100, 0, 4000, 100, log)
	marketsBody(disabled, func() {
		finance.MarketOverview(indices, finance.MarketOverviewOptions{
			Breadth: func() finance.MarketBreadth {
				return finance.MarketBreadth{Advancing: int(advancing.Get()), Declining: 1400, Unchanged: 300}
			},
			OnChoose: func(id string) {
				i := slices.IndexFunc(indices, func(q finance.IndexQuote) bool { return q.ID == id })
				log(indices[i].Name)
			},
		})
	})
}

func marketsIndexCardDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	quote := finance.IndexQuote{ID: "spx", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: []float64{5700, 5730, 5720, 5751}}
	precision := marketsSlider("Decimals", "decimals ", 2, 1, 8, 1, log)
	price := ui.NewSignal(5751.07)
	root, _ := input.NumberInput(price, input.NumberInputOptions{Min: 1, Max: 10000, Step: 0.01, Precision: 2, Label: "Price"})
	root.OnChange(func() { log(fmt.Sprint(price.Peek())) })
	marketsBody(disabled, func() {
		ui.DynamicOn(precision.Get, func(decimals float64) {
			finance.IndexCard(func() finance.IndexQuote {
				now := quote
				now.Price = price.Get()
				return now
			}, finance.IndexCardOptions{Decimals: int(decimals), OnClick: func() { log(quote.Name) }})
		})
	})
}
