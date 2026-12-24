package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/finance"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func marketsSentimentGaugeDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	level := marketsSlider("Sentiment", "", 72, 0, 100, 1, log)
	status, empty, failure := marketsDataState(log)
	marketsBody(disabled, func() {
		finance.SentimentGauge(level, finance.SentimentGaugeOptions{Label: "Fear & Greed", Status: status, Empty: empty, Error: failure, OnRetry: func() { log("retry requested") }})
	})
}

func marketsPortfolioSummaryDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	account := ui.NewSignal("")
	base := []finance.PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000}, {ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
	assets := ui.NewSignal(120000.0)
	root, _ := input.NumberInput(assets, input.NumberInputOptions{Min: 0, Max: 1000000, Step: 100, Precision: 2, Label: "Brokerage assets"})
	root.OnChange(func() { log(fmt.Sprint(assets.Peek())) })
	accounts := func() []finance.PortfolioAccount {
		now := slices.Clone(base)
		now[0].Total = assets.Get()
		return now
	}
	marketsBody(disabled, func() {
		finance.PortfolioSummary(account, accounts, finance.PortfolioSummaryOptions{}).OnChange(func() { log(account.Peek()) })
	})
}

func marketsAssetAllocationChartDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	items := []finance.AllocationItem{{ID: "stocks", Name: "Stocks", Value: 60, Target: 50}, {ID: "bonds", Name: "Bonds", Value: 30, Target: 40}, {ID: "cash", Name: "Cash", Value: 10, Target: 10}}
	frame, empty := marketsFrame("AssetAllocationChart", log)
	tolerance := marketsSlider("Drift tolerance", "", 5, 1, 15, 1, log)
	marketsBody(disabled, func() {
		ui.DynamicOn(tolerance.Get, func(tolerance float64) {
			finance.AssetAllocationChart(c1Fixed(func() bool { return !empty() }, items), finance.AssetAllocationChartOptions{Frame: frame, Tolerance: tolerance})
		})
	})
}

func marketsPerformanceChartDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	values := []float64{100, 110, 95, 120}
	benchmark := []float64{100, 105, 108, 112}
	times := []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
	frame, empty := marketsFrame("PerformanceChart", log)
	frame.OnToggle = func(name string) { log(name) }
	shown := func() bool { return !empty() }
	marketsBody(disabled, func() {
		finance.PerformanceChart(c1Fixed(shown, values), finance.PerformanceChartOptions{Frame: frame, Times: c1Fixed(shown, times), Benchmark: c1Fixed(shown, benchmark)})
	})
}

func marketsCurrencyConverterDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	amount, from, to := ui.NewSignal(100.0), ui.NewSignal("USD"), ui.NewSignal("JPY")
	currencies := []finance.Currency{{Code: "USD", Name: "Dollar", Decimals: 2}, {Code: "JPY", Name: "Yen", Decimals: 0}}
	rate := ui.NewSignal(149.37)
	root, _ := input.NumberInput(rate, input.NumberInputOptions{Min: 0, Max: 1000, Step: 0.0001, Precision: 4, Label: "Caller rate"})
	root.OnChange(func() { log(fmt.Sprint("rate ", rate.Peek())) })
	input.Button("Load pair rate", func() {
		next := 149.37
		if from.Peek() == "JPY" {
			next = 1 / 149.37
		}
		rate.Set(next)
		log("pair rate loaded")
	}, input.ButtonOptions{Variant: c1Secondary})
	ui.Watch(amount.Get, func(now, _ float64) { log(fmt.Sprint("amount ", now)) })
	marketsBody(disabled, func() {
		finance.CurrencyConverter(amount, from, to, currencies, finance.CurrencyConverterOptions{Rate: rate.Get, RateFrom: from.Get, RateTo: to.Get,
			OnPairChange: func(from, to string) {
				rate.Set(0)
				log(fmt.Sprint(from, to))
			},
		})
	})
}
