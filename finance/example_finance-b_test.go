package finance_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExamplePriceText() {
	view := func() {
		core.Use(nil, func() {
			core.UseTrend(func() core.Trend { return core.RedUp }, func() {
				finance.PriceText(18234.5, finance.PriceTextOptions{Compare: true, Reference: 18000})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePriceChangeBadge() {
	view := func() {
		core.Use(nil, func() {
			finance.PriceChangeBadge(-5.62, -1.35, finance.PriceChangeBadgeOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderBook() {
	group := ui.NewSignal(0.0)
	book := finance.OrderBookData{
		Bids: []finance.BookLevel{{Price: 100.00, Size: 5}, {Price: 99.99, Size: 3}},
		Asks: []finance.BookLevel{{Price: 100.01, Size: 1}, {Price: 100.02, Size: 2}},
	}
	view := func() {
		core.Use(nil, func() {
			finance.OrderBook(group, func() finance.OrderBookData { return book }, finance.OrderBookOptions{Groups: []float64{0.01, 0.05},
				OnClick: func(price float64, side finance.OrderSide) { fmt.Println("order at", price, side) }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderEntry() {
	var state finance.OrderEntryState
	draft := ui.NewSignal(finance.OrderDraft{})
	view := func() {
		core.Use(nil, func() {
			finance.OrderEntry(draft, &state, func(order finance.OrderDraft) {
				fmt.Println("place", order.Quantity)
				state.EndSubmit("")
			}, finance.OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100.2 }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePositionTable() {
	selected := ui.NewSignal("")
	rows := []finance.PositionRow{{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08}}
	view := func() {
		core.Use(nil, func() {
			finance.PositionTable(selected, rows, finance.PositionTableOptions{OnAction: func(id string) { fmt.Println("close", id) }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderTable() {
	filter, selected := ui.NewSignal(finance.OrdersAll), ui.NewSignal("")
	rows := []finance.OrderRow{{ID: "o1", Symbol: "MUJC", Side: finance.SideBuy, Price: 99.5, Quantity: 100, Filled: 40, Status: finance.OrderPartial}}
	view := func() {
		core.Use(nil, func() {
			finance.OrderTable(filter, selected, rows, finance.OrderTableOptions{OnAction: func(id string) { fmt.Println("cancel", id) }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePnLDisplay() {
	hidden := ui.NewSignal(false)
	view := func() {
		core.Use(nil, func() {
			finance.PnLDisplay(func() finance.PnL { return finance.PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88} }, hidden, finance.PnLDisplayOptions{Currency: "$"})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderConfirmDialog() {
	open := ui.NewSignal(true)
	view := func() {
		core.Use(nil, func() {
			finance.OrderConfirmDialog(open, finance.OrderConfirmDialogOptions{
				Lines: func() []finance.OrderSummaryLine {
					return []finance.OrderSummaryLine{{Label: "Symbol", Value: "MUJC"}, {Label: "Quantity", Value: "100"}}
				},
				Risk:        func() string { return "Leveraged products can lose more than the deposit." },
				Acknowledge: func() string { return "I understand the risk" },
				OnAction:    func(string) { fmt.Println("send order") },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOptionChain() {
	state := ui.NewSignal(finance.OptionChainState{})
	rows := []finance.OptionStrike{{Strike: 100, Call: finance.OptionQuote{Bid: 3, Ask: 3.2, Last: 3.1}, Put: finance.OptionQuote{Bid: 2, Ask: 2.2, Last: 2.1}}}
	view := func() {
		core.Use(nil, func() {
			finance.OptionChain(state, []string{"Oct 17", "Nov 21"}, rows, finance.OptionChainOptions{Spot: func() float64 { return 100.4 },
				OnSubmit: func() { fmt.Println(state.Peek()) }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExamplePayoffDiagram() {
	legs := []finance.OptionLeg{{Kind: finance.LegCall, Strike: 100, Premium: 3, Quantity: 1}}
	view := func() {
		core.Use(nil, func() {
			finance.PayoffDiagram(legs, finance.PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Call payoff", OnPoint: func(i int) { fmt.Println(i) }},
				Spot: func() float64 { return 103 }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleNewsFeed() {
	read := ui.NewSignalFunc(map[string]bool{}, nil)
	rows := []finance.NewsItem{{ID: "a", Title: "Apple unveils new chips", Source: "Wire", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Symbols: []string{"AAPL"}}}
	view := func() {
		core.Use(nil, func() {
			finance.NewsFeed(read, rows, finance.NewsFeedOptions{
				OnOpen:   func(id string) { fmt.Println(id) },
				OnSymbol: func(code string) { fmt.Println(code) },
			})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExamplePortfolioSummary() {
	account := ui.NewSignal("")
	accounts := []finance.PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000}, {ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
	view := func() {
		core.Use(nil, func() {
			finance.PortfolioSummary(account, accounts, finance.PortfolioSummaryOptions{}).OnChange(func() {
				fmt.Println(account.Peek())
			})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExamplePerformanceChart() {
	values := []float64{100, 110, 95, 120}
	benchmark := []float64{100, 105, 108, 112}
	times := []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
	view := func() {
		core.Use(nil, func() {
			frame := chart.ChartFrame{Label: "Performance",
				OnPoint:  func(i int) { fmt.Println(i) },
				OnToggle: func(name string) { fmt.Println(name) }}
			finance.PerformanceChart(values, finance.PerformanceChartOptions{Frame: frame,
				Times:     func() []time.Time { return times },
				Benchmark: func() []float64 { return benchmark }})
		})
	}
	ui.Render(view, 960, 440, 1)
}
