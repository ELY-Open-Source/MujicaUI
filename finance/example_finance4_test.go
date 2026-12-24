//go:build mujica_old

package finance_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExampleOptionChain() {
	var state finance.OptionChainState
	rows := []finance.OptionStrike{{Strike: 100, Call: finance.OptionQuote{Bid: 3, Ask: 3.2, Last: 3.1}, Put: finance.OptionQuote{Bid: 2, Ask: 2.2, Last: 2.1}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.OptionChain(c, &state, []string{"Oct 17", "Nov 21"}, rows, finance.OptionChainOptions{Spot: 100.4})
		if r.Changed || r.Submitted || r.ExpiryChanged {
			fmt.Println(state.Expiry, state.Strike, state.Side)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleWatchlist() {
	var state finance.WatchlistState
	groups := []finance.WatchGroup{{Name: "Technology", Items: []finance.WatchItem{{Symbol: "AAPL", Name: "Apple", Price: 227.5, Change: 2.7, ChangePercent: 1.2}}}, {Name: "Energy", Items: []finance.WatchItem{{Symbol: "XOM", Price: 117.4}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.Watchlist(c, &state, groups, finance.WatchlistOptions{})
		if r.Changed || r.Submitted || r.Moved {
			fmt.Println(state.Selected, r.Rows, r.To)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExamplePortfolioSummary() {
	account := ""
	accounts := []finance.PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000}, {ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.PortfolioSummary(c, &account, accounts, finance.PortfolioSummaryOptions{})
		if r.Changed() {
			fmt.Println(account)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleAssetAllocationChart() {
	items := []finance.AllocationItem{{Name: "Stocks", Value: 60, Target: 50}, {Name: "Bonds", Value: 30, Target: 40}, {Name: "Cash", Value: 10, Target: 10}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.AssetAllocationChart(c, items, finance.AssetAllocationChartOptions{Frame: chart.ChartFrame{Label: "Allocation"}})
		if r.Changed() || r.Retried() {
			fmt.Println(r.Point)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExamplePerformanceChart() {
	values := []float64{100, 110, 95, 120}
	benchmark := []float64{100, 105, 108, 112}
	times := []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.PerformanceChart(c, values, finance.PerformanceChartOptions{Frame: chart.ChartFrame{Label: "Performance"}, Times: times, Benchmark: benchmark})
		if r.Changed() || r.Retried() {
			fmt.Println(r.Point)
		}
		if name, ok := r.Toggled(); ok {
			fmt.Println(name)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleCurrencyConverter() {
	state := finance.CurrencyConverterState{Amount: 100, From: "USD", To: "JPY"}
	currencies := []finance.Currency{{Code: "USD", Name: "Dollar", Decimals: 2}, {Code: "JPY", Name: "Yen", Decimals: 0}}
	rate := 149.37
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.CurrencyConverter(c, &state, currencies, finance.CurrencyConverterOptions{Rate: rate})
		if r.PairChanged {
			rate = 0
			fmt.Println(state.From, state.To)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleLevel2Quotes() {
	data := finance.Level2Data{
		Bids: []finance.L2Level{{Price: 100.00, Size: 500, Orders: 12}},
		Asks: []finance.L2Level{{Price: 100.01, Size: 200, Orders: 3}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.Level2Quotes(c, data, finance.Level2QuotesOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBidAskBar() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.BidAskBar(c, 6234, 3820, finance.BidAskBarOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePnLDisplay() {
	hidden := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.PnLDisplay(c, finance.PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88}, &hidden, finance.PnLDisplayOptions{Currency: "$"})
	}
	ui.Render(view, 400, 300, 1)
}
