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

func ExamplePayoffDiagram() {
	legs := []finance.OptionLeg{{Kind: finance.LegCall, Strike: 100, Premium: 3, Quantity: 1}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.PayoffDiagram(c, legs, finance.PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Call payoff"}, Spot: 103})
		if r.Changed() || r.Retried() {
			fmt.Println(r.Point)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleSymbolSearch() {
	var state finance.SymbolSearchState
	rows := []finance.MarketSymbol{{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.SymbolSearch(c, &state, rows, finance.SymbolSearchOptions{Markets: []string{"NASDAQ", "NYSE"}, Recent: rows})
		if r.Changed || r.Picked || r.Retry {
			fmt.Println(state.Query, state.Market, r.Chosen.Code)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleSymbolBadge() {
	symbol := finance.MarketSymbol{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.SymbolBadge(c, symbol, finance.SymbolBadgeOptions{Clickable: true})
		if r.Changed() {
			fmt.Println(symbol.Code)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleMarketOverview() {
	indices := []finance.IndexQuote{{Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: []float64{5700, 5730, 5720, 5751}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.MarketOverview(c, indices, finance.MarketOverviewOptions{Breadth: finance.MarketBreadth{Advancing: 2100, Declining: 1400, Unchanged: 300}})
		if r.Chosen >= 0 {
			fmt.Println(indices[r.Chosen].Name)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleIndexCard() {
	quote := finance.IndexQuote{Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: []float64{5700, 5730, 5720, 5751}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.IndexCard(c, quote, finance.IndexCardOptions{Clickable: true})
		if r.Changed() {
			fmt.Println(quote.Name)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleNewsFeed() {
	var state finance.NewsFeedState
	rows := []finance.NewsItem{{ID: "a", Title: "Apple unveils new chips", Source: "Wire", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Symbols: []string{"AAPL"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.NewsFeed(c, &state, rows, finance.NewsFeedOptions{})
		if r.Opened != "" || r.Symbol != "" || r.Retry {
			fmt.Println(r.Opened, r.Symbol)
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleDepthLadder() {
	var state finance.DepthLadderState
	book := finance.OrderBookData{Bids: []finance.BookLevel{{Price: 100, Size: 5}}, Asks: []finance.BookLevel{{Price: 100.01, Size: 2}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if price, side, ok := finance.DepthLadder(c, &state, 100, book, finance.DepthLadderOptions{TickSize: 0.01}).Clicked(); ok {
			fmt.Println("place", side, "at", price)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleQuickTradeButtons() {
	quantity := 10.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if side, q, ok := finance.QuickTradeButtons(c, &quantity, finance.QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: true}).Traded(); ok {
			fmt.Println(side, q)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRiskMeter() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.RiskMeter(c, 4, finance.RiskMeterOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderConfirmDialog() {
	open := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.OrderConfirmDialog(c, &open, finance.OrderConfirmDialogOptions{
			Lines:       []finance.OrderSummaryLine{{Label: "Symbol", Value: "MUJC"}, {Label: "Quantity", Value: "100"}},
			Risk:        "Leveraged products can lose more than the deposit.",
			Acknowledge: "I understand the risk",
		})
		if r.Confirmed {
			fmt.Println("send order")
		}
	}
	ui.Render(view, 400, 300, 1)
}
