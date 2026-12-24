package finance_test

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExampleScreener() {
	conditions := ui.NewSignalFunc([]finance.ScreenerCondition{}, slices.Equal[[]finance.ScreenerCondition])
	fields := []finance.ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
	rows := []finance.ScreenerRow{{ID: "AAPL", Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {ID: "XOM", Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
	view := func() {
		finance.Screener(conditions, fields, rows, finance.ScreenerOptions{}).OnChange(func() { fmt.Println(conditions.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}

func ExampleTradingSessionClock() {
	now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
	markets := []finance.SessionMarket{{ID: "nyse", Name: "NYSE", Location: time.FixedZone("EDT", -4*3600), Sessions: []finance.TradingSession{{Phase: finance.MarketOpen, Start: 570, End: 960}}}}
	view := func() {
		finance.TradingSessionClock(markets, finance.TradingSessionClockOptions{Now: func() time.Time { return now }})
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}

func ExampleTickerTape() {
	items := []finance.TickerItem{{ID: "MUJC", Symbol: "MUJC", Price: 412.08, ChangePercent: -1.35}, {ID: "AVE", Symbol: "AVE", Price: 88.2, ChangePercent: 2.1}}
	view := func() {
		finance.TickerTape(items, finance.TickerTapeOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleQuoteCard() {
	quote := ui.NewSignal(finance.Quote{Symbol: "MUJC", Name: "Ave Mujica Holdings", Price: 412.08, Change: -5.62, ChangePercent: -1.35})
	view := func() {
		finance.QuoteCard(quote.Get, finance.QuoteCardOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSpreadIndicator() {
	view := func() {
		finance.SpreadIndicator(99.95, 100.05, finance.SpreadIndicatorOptions{WarnPercent: 0.5})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSentimentGauge() {
	value := ui.NewSignal(72.0)
	view := func() {
		finance.SentimentGauge(value, finance.SentimentGaugeOptions{Label: "Fear & Greed"})
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}

func ExampleTimeAndSales() {
	paused := ui.NewSignal(false)
	trades := []finance.TradePrint{{ID: "1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Price: 100.01, Size: 300, Side: finance.SideBuy}}
	view := func() {
		finance.TimeAndSales(paused, trades, finance.TimeAndSalesOptions{LargeSize: 1000})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTradeHistoryTable() {
	dates := ui.NewSignal(datetime.DateRange{})
	rows := []finance.FillRow{{ID: "f1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Symbol: "MUJC", Side: finance.SideBuy, Price: 400, Quantity: 10, Fee: 1.2}}
	view := func() {
		finance.TradeHistoryTable(dates, rows, finance.TradeHistoryTableOptions{
			OnExport: func(fills []finance.FillRow) { fmt.Println("export", len(fills)) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSymbolSearch() {
	query, market := ui.NewSignal(""), ui.NewSignal("")
	rows := []finance.MarketSymbol{{ID: "AAPL", Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}}
	view := func() {
		finance.SymbolSearch(query, rows, func(picked finance.MarketSymbol) { fmt.Println(picked.Code) }, finance.SymbolSearchOptions{
			Markets: []string{"NASDAQ", "NYSE"}, Market: market, Recent: func() []finance.MarketSymbol { return rows },
		}).OnChange(func() { fmt.Println(query.Peek(), market.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}

func ExampleSymbolBadge() {
	symbol := finance.MarketSymbol{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}
	view := func() {
		finance.SymbolBadge(symbol, finance.SymbolBadgeOptions{OnClick: func() { fmt.Println(symbol.Code) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}

func ExampleQuickTradeButtons() {
	quantity := ui.NewSignal(10.0)
	view := func() {
		finance.QuickTradeButtons(quantity, func(side finance.OrderSide, q float64) { fmt.Println(side, q) },
			finance.QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleRiskMeter() {
	level := ui.NewSignal(4)
	view := func() {
		finance.RiskMeter(level.Get, finance.RiskMeterOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleWatchlist() {
	selected := ui.NewSignal("")
	groups := []finance.WatchGroup{
		{ID: "tech", Name: "Technology", Items: []finance.WatchItem{{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Price: 227.5, Change: 2.7, ChangePercent: 1.2}}},
		{ID: "energy", Name: "Energy", Items: []finance.WatchItem{{ID: "XOM", Symbol: "XOM", Price: 117.4}}},
	}
	view := func() {
		finance.Watchlist(selected, groups, finance.WatchlistOptions{
			OnSubmit: func(item finance.WatchItem) { fmt.Println("open", item.Symbol) },
			OnMove:   func(rows []int, to int) { fmt.Println("move", rows, to) },
		}).OnChange(func() { fmt.Println(selected.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
	// Output:
}
