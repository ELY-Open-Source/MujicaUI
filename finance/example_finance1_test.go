//go:build mujica_old

package finance_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExampleGreeksTable() {
	rows := []finance.GreeksRow{{Label: "AAPL 100 C", Greeks: finance.OptionGreeks{Delta: 0.5, Gamma: 0.03, Theta: -0.1, Vega: 0.2, Rho: 0.05}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.GreeksTable(c, rows, finance.GreeksTableOptions{Notes: true})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleScreener() {
	var state finance.ScreenerState
	fields := []finance.ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
	rows := []finance.ScreenerRow{{Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.Screener(c, &state, fields, rows, finance.ScreenerOptions{})
		if r.Changed || r.Save || r.Table.Changed() || r.Table.Submitted() || r.Table.SortChanged() || r.Table.Retried() {
			fmt.Println(state.Conditions)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleMarketStatus() {
	now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.MarketStatus(c, finance.MarketOpen, finance.MarketStatusOptions{Market: "NYSE", Now: now, Next: now.Add(5 * time.Hour), NextPhase: finance.MarketAfterHours})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleTradingSessionClock() {
	now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
	markets := []finance.SessionMarket{{Name: "NYSE", Location: time.FixedZone("EDT", -4*3600), Sessions: []finance.TradingSession{{Phase: finance.MarketOpen, Start: 570, End: 960}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.TradingSessionClock(c, markets, finance.TradingSessionClockOptions{Now: now})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleEconomicCalendar() {
	var state finance.EconomicCalendarState
	rows := []finance.EconomicEvent{{ID: "jobs", Country: "US", Title: "Payrolls", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.EconomicCalendar(c, &state, rows, finance.EconomicCalendarOptions{})
		if r.Changed() || r.Submitted() || r.SortChanged() || r.Retried() {
			fmt.Println(state.Table.Selected())
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleTickerTape() {
	items := []finance.TickerItem{{Symbol: "MUJC", Price: 412.08, ChangePercent: -1.35}, {Symbol: "AVE", Price: 88.2, ChangePercent: 2.1}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.TickerTape(c, items, finance.TickerTapeOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleQuoteCard() {
	quote := finance.Quote{Symbol: "MUJC", Name: "Ave Mujica Holdings", Price: 412.08, Change: -5.62, ChangePercent: -1.35}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.QuoteCard(c, quote, finance.QuoteCardOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePriceText() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		core.UseTrend(c, core.RedUp)
		finance.PriceText(c, 18234.5, finance.PriceTextOptions{Compare: true, Reference: 18000})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePriceChangeBadge() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.PriceChangeBadge(c, -5.62, -1.35, finance.PriceChangeBadgeOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderBook() {
	var state finance.OrderBookState
	book := finance.OrderBookData{
		Bids: []finance.BookLevel{{Price: 100.00, Size: 5}, {Price: 99.99, Size: 3}},
		Asks: []finance.BookLevel{{Price: 100.01, Size: 1}, {Price: 100.02, Size: 2}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if price, side, ok := finance.OrderBook(c, &state, book, finance.OrderBookOptions{Groups: []float64{0.01, 0.05}}).Clicked(); ok {
			fmt.Println("order at", price, side)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSpreadIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.SpreadIndicator(c, 99.95, 100.05, finance.SpreadIndicatorOptions{WarnPercent: 0.5})
	}
	ui.Render(view, 400, 300, 1)
}
