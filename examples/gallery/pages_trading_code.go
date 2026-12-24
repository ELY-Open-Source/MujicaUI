package main

// tradingCode holds each page's copyable snippet, the same as its doc and Example.
var tradingCode = map[string]string{
	"TickerTape": `items := []finance.TickerItem{{ID: "MUJC", Symbol: "MUJC", Price: 412.08, ChangePercent: -1.35}, {ID: "AVE", Symbol: "AVE", Price: 88.2, ChangePercent: 2.1}}
view := func() {
	finance.TickerTape(items, finance.TickerTapeOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"QuoteCard": `quote := ui.NewSignal(finance.Quote{Symbol: "MUJC", Name: "Ave Mujica Holdings", Price: 412.08, Change: -5.62, ChangePercent: -1.35})
view := func() {
	finance.QuoteCard(quote.Get, finance.QuoteCardOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"PriceText": `view := func() {
	core.Use(nil, func() {
		core.UseTrend(func() core.Trend { return core.RedUp }, func() {
			finance.PriceText(18234.5, finance.PriceTextOptions{Compare: true, Reference: 18000})
		})
	})
}
ui.Render(view, 400, 300, 1)`,
	"PriceChangeBadge": `view := func() {
	core.Use(nil, func() {
		finance.PriceChangeBadge(-5.62, -1.35, finance.PriceChangeBadgeOptions{})
	})
}
ui.Render(view, 400, 300, 1)`,
	"OrderBook": `group := ui.NewSignal(0.0)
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
ui.Render(view, 400, 300, 1)`,
	"Level2Quotes": `book := finance.Level2Data{Bids: []finance.L2Level{{Price: 100, Size: 500, Orders: 12}}, Asks: []finance.L2Level{{Price: 100.01, Size: 200, Orders: 3}}}
view := func() {
	core.Use(nil, func() {
		finance.Level2Quotes(func() finance.Level2Data { return book }, finance.Level2QuotesOptions{})
	})
}
ui.Render(view, 960, 440, 1)`,
	"TimeAndSales": `paused := ui.NewSignal(false)
trades := []finance.TradePrint{{ID: "1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Price: 100.01, Size: 300, Side: finance.SideBuy}}
view := func() {
	finance.TimeAndSales(paused, trades, finance.TimeAndSalesOptions{LargeSize: 1000})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"DepthLadder": `offset := ui.NewSignal(0)
book := finance.OrderBookData{Bids: []finance.BookLevel{{Price: 100, Size: 5}}, Asks: []finance.BookLevel{{Price: 100.01, Size: 2}}}
view := func() {
	core.Use(nil, func() {
		finance.DepthLadder(offset, 100.0, func() finance.OrderBookData { return book }, finance.DepthLadderOptions{TickSize: 0.01,
			OnOrder: func(price float64, side finance.OrderSide) { fmt.Println(price, side) }})
	})
}
ui.Render(view, 960, 440, 1)`,
	"SpreadIndicator": `view := func() {
	finance.SpreadIndicator(99.95, 100.05, finance.SpreadIndicatorOptions{WarnPercent: 0.5})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"BidAskBar": `bid, ask := ui.NewSignal(620.0), ui.NewSignal(380.0)
view := func() {
	core.Use(nil, func() {
		finance.BidAskBar(bid, ask, finance.BidAskBarOptions{})
	})
}
ui.Render(view, 960, 440, 1)`,
	"OrderEntry": `var state finance.OrderEntryState
draft := ui.NewSignal(finance.OrderDraft{})
view := func() {
	core.Use(nil, func() {
		finance.OrderEntry(draft, &state, func(order finance.OrderDraft) {
			fmt.Println("place", order.Quantity)
			state.EndSubmit("")
		}, finance.OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100.2 }})
	})
}
ui.Render(view, 400, 300, 1)`,
	"QuickTradeButtons": `quantity := ui.NewSignal(10.0)
view := func() {
	finance.QuickTradeButtons(quantity, func(side finance.OrderSide, q float64) { fmt.Println(side, q) },
		finance.QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"PositionTable": `selected := ui.NewSignal("")
rows := []finance.PositionRow{{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08}}
view := func() {
	core.Use(nil, func() {
		finance.PositionTable(selected, rows, finance.PositionTableOptions{OnAction: func(id string) { fmt.Println("close", id) }})
	})
}
ui.Render(view, 400, 300, 1)`,
	"OrderTable": `filter, selected := ui.NewSignal(finance.OrdersAll), ui.NewSignal("")
rows := []finance.OrderRow{{ID: "o1", Symbol: "MUJC", Side: finance.SideBuy, Price: 99.5, Quantity: 100, Filled: 40, Status: finance.OrderPartial}}
view := func() {
	core.Use(nil, func() {
		finance.OrderTable(filter, selected, rows, finance.OrderTableOptions{OnAction: func(id string) { fmt.Println("cancel", id) }})
	})
}
ui.Render(view, 400, 300, 1)`,
	"TradeHistoryTable": `dates := ui.NewSignal(datetime.DateRange{})
rows := []finance.FillRow{{ID: "f1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Symbol: "MUJC", Side: finance.SideBuy, Price: 400, Quantity: 10, Fee: 1.2}}
view := func() {
	finance.TradeHistoryTable(dates, rows, finance.TradeHistoryTableOptions{
		OnExport: func(fills []finance.FillRow) { fmt.Println("export", len(fills)) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"PnLDisplay": `hidden := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
		finance.PnLDisplay(func() finance.PnL { return finance.PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88} }, hidden, finance.PnLDisplayOptions{Currency: "$"})
	})
}
ui.Render(view, 400, 300, 1)`,
	"LeverageSlider": `leverage := ui.NewSignal(5.0)
view := func() {
	core.Use(nil, func() {
		finance.LeverageSlider(leverage, finance.LeverageSliderOptions{Warning: 10, Danger: 50}).OnChange(func() {
			fmt.Println("leverage", leverage.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)`,
	"MarginIndicator": `view := func() {
	core.Use(nil, func() {
		finance.MarginIndicator(0.62, finance.MarginIndicatorOptions{})
	})
}
ui.Render(view, 960, 440, 1)`,
	"RiskMeter": `level := ui.NewSignal(4)
view := func() {
	finance.RiskMeter(level.Get, finance.RiskMeterOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"OrderConfirmDialog": `open := ui.NewSignal(true)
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
ui.Render(view, 400, 300, 1)`,
}
