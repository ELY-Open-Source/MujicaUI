package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func tradingSpreadDemo(log func(string)) {
	ask, warn := ui.NewSignal(100.05), ui.NewSignal(0.5)
	tradingSlider(ask, "Ask (bid 99.95)", "ask %.2f", 99.5, 101, 0.01, log)
	tradingSlider(warn, "Warn at percent", "warn %.1f%%", 0, 2, 0.1, log)
	ui.DynamicOn(warn.Get, func(warn float64) {
		finance.SpreadIndicator(99.95, ask, finance.SpreadIndicatorOptions{WarnPercent: warn})
	})
	formStates(func() {
		finance.SpreadIndicator(99.95, 100.05, finance.SpreadIndicatorOptions{})
		finance.SpreadIndicator(99.0, 101.0, finance.SpreadIndicatorOptions{WarnPercent: 0.5})
		finance.SpreadIndicator(100.1, 100.0, finance.SpreadIndicatorOptions{})
	})
}

func tradingBarDemo(log func(string)) {
	redUp, bid, ask := ui.NewSignal(false), ui.NewSignal(6234.0), ui.NewSignal(3820.0)
	tradingTrend(redUp, log, func() {
		tradingSlider(bid, "Bid volume", "Bid volume %.0f", 0, 10000, 1, log)
		tradingSlider(ask, "Ask volume", "Ask volume %.0f", 0, 10000, 1, log)
		tradingWidth(360, func() { finance.BidAskBar(bid, ask, finance.BidAskBarOptions{}) })
	})
}

// tradingLater runs fn after d, unless the demo goes first.
func tradingLater() func(d time.Duration, fn func()) {
	c := ui.Current()
	var cancels []func()
	ui.OnCleanup(func() {
		for _, cancel := range cancels {
			cancel()
		}
	})
	return func(d time.Duration, fn func()) { cancels = append(cancels, c.After(d, fn)) }
}

func tradingEntryDemo(log func(string)) {
	redUp, disabled, reject := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	draft, entry := ui.NewSignal(finance.OrderDraft{}), &finance.OrderEntryState{}
	later := tradingLater()
	submit := func(o finance.OrderDraft) {
		log(fmt.Sprintf("submitted %+v", o))
		fail := ""
		if reject.Peek() {
			fail = "The broker rejected the order. Your entry is kept."
		}
		later(800*time.Millisecond, func() {
			entry.EndSubmit(fail)
			log(fmt.Sprintf("order placed, error %q", fail))
		})
	}
	check := func(o finance.OrderDraft, v uint64) {
		log(fmt.Sprintf("check started v%d", v))
		later(600*time.Millisecond, func() {
			msg := ""
			if o.Quantity*100 > 250000 {
				msg = "Not enough buying power."
			}
			log(fmt.Sprintf("buying power check v%d: %q, kept %v", v, msg, entry.Resolve(v, msg)))
		})
	}
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Disabled", "Broker rejects"}, disabled, reject)
		finance.OrderEntry(draft, entry, submit, finance.OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100.2 }, MaxQuantity: 5000, Check: check}).Disabled(disabled)
	})
}

func tradingQuickDemo(log func(string)) {
	redUp, confirm, disabled := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	qty := ui.NewSignal(10.0)
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Confirm first", "Disabled"}, confirm, disabled)
		tradingWidth(400, func() {
			ui.DynamicOn(confirm.Get, func(confirm bool) {
				finance.QuickTradeButtons(qty, func(side finance.OrderSide, q float64) { log(fmt.Sprintf("trade %v %v", side, q)) },
					finance.QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: confirm}).Disabled(disabled)
			})
		})
	})
}

func tradingPositionsDemo(log func(string)) {
	redUp, disabled, selected := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
	rows := ui.NewSignalFunc([]finance.PositionRow{
		{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08},
		{ID: "p2", Symbol: "AVE", Quantity: 50, AvgCost: 90, Price: 88.2},
		{ID: "p3", Symbol: "OBLV", Quantity: 8, AvgCost: 1180, Price: 1204.5},
	}, slices.Equal[[]finance.PositionRow])
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Disabled"}, disabled)
		ui.Box().Style(s.Width(1000), s.Height(260)).Children(func() {
			finance.PositionTable(selected, rows, finance.PositionTableOptions{OnAction: func(id string) {
				rows.Set(slices.DeleteFunc(slices.Clone(rows.Peek()), func(p finance.PositionRow) bool { return p.ID == id }))
				log("close " + id)
			}}).Disabled(disabled).OnChange(func() { log("select " + selected.Peek()) })
		})
	})
}

func tradingOrdersDemo(log func(string)) {
	disabled, selected, filter := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(finance.OrdersAll)
	rows := ui.NewSignalFunc([]finance.OrderRow{
		{ID: "o1", Symbol: "MUJC", Side: finance.SideBuy, Type: finance.OrderLimit, Price: 99.5, Quantity: 100, Filled: 40, Status: finance.OrderPartial},
		{ID: "o2", Symbol: "AVE", Side: finance.SideSell, Type: finance.OrderMarket, Quantity: 10, Filled: 10, Status: finance.OrderFilled},
		{ID: "o3", Symbol: "OBLV", Side: finance.SideBuy, Type: finance.OrderStop, Price: 12, Quantity: 5, Status: finance.OrderCanceled},
		{ID: "o4", Symbol: "DOLO", Side: finance.SideSell, Type: finance.OrderLimit, Price: 7.25, Quantity: 30, Status: finance.OrderOpen},
	}, slices.Equal[[]finance.OrderRow])
	formToggles([]string{"Disabled"}, disabled)
	ui.Box().Style(s.Width(1000), s.Height(300)).Children(func() {
		finance.OrderTable(filter, selected, rows, finance.OrderTableOptions{OnAction: func(id string) {
			next := slices.Clone(rows.Peek())
			for i := range next {
				if next[i].ID == id {
					next[i].Status = finance.OrderCanceled
				}
			}
			rows.Set(next)
			log("cancel " + id)
		}}).Disabled(disabled)
	})
}

func tradingHistoryDemo(log func(string)) {
	var rows []finance.FillRow
	for i := range 30 {
		side := finance.SideBuy
		if i%3 == 0 {
			side = finance.SideSell
		}
		rows = append(rows, finance.FillRow{ID: fmt.Sprint(i), Time: time.Date(2026, 9, 10+i/2, 9+i%6, 0, 0, 0, time.Local),
			Symbol: []string{"MUJC", "AVE", "OBLV"}[i%3], Side: side, Price: 100 + float64(i), Quantity: float64(i%5+1) * 10, Fee: 0.5})
	}
	disabled, dates := ui.NewSignal(false), ui.NewSignal(datetime.DateRange{})
	formToggles([]string{"Disabled"}, disabled)
	ui.Box().Style(s.Width(1000), s.Height(360)).Children(func() {
		finance.TradeHistoryTable(dates, rows, finance.TradeHistoryTableOptions{OnExport: func(fills []finance.FillRow) {
			log(fmt.Sprintf("export %d fills", len(fills)))
		}}).Disabled(disabled)
	})
}

func tradingPnLDemo(log func(string)) {
	redUp, hidden := ui.NewSignal(false), ui.NewSignal(false)
	tradingTrend(redUp, log, func() {
		pnl := func() finance.PnL { return finance.PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88} }
		finance.PnLDisplay(pnl, hidden, finance.PnLDisplayOptions{Currency: "$"}).
			OnChange(func() { log(fmt.Sprintf("hidden %v", hidden.Peek())) })
	})
}

func tradingLeverageDemo(log func(string)) {
	disabled, value := ui.NewSignal(false), ui.NewSignal(5.0)
	formToggles([]string{"Disabled"}, disabled)
	tradingWidth(380, func() {
		finance.LeverageSlider(value, finance.LeverageSliderOptions{Warning: 10, Danger: 50}).Disabled(disabled).
			OnChange(func() { log(fmt.Sprintf("leverage applied %v×", value.Peek())) })
	})
}

func tradingMarginDemo(log func(string)) {
	ratio := ui.NewSignal(0.55)
	tradingSlider(ratio, "Margin ratio", "ratio %.2f", 0, 1.4, 0.01, log)
	tradingWidth(360, func() { finance.MarginIndicator(ratio, finance.MarginIndicatorOptions{}) })
	formStates(func() {
		for _, r := range []float64{0.3, 0.85, 1.1} {
			tradingWidth(260, func() { finance.MarginIndicator(r, finance.MarginIndicatorOptions{}) })
		}
	})
}

func tradingRiskDemo(log func(string)) {
	level := ui.NewSignal(3.0)
	tradingSlider(level, "Level", "level %.0f", 1, 5, 1, log)
	tradingWidth(360, func() { finance.RiskMeter(func() int { return int(level.Get()) }, finance.RiskMeterOptions{}) })
}

func tradingConfirmDemo(log func(string)) {
	open, acknowledge := ui.NewSignal(false), ui.NewSignal(true)
	formToggles([]string{"Require acknowledgement"}, acknowledge)
	tradingAction("Review order", func() {
		open.Set(true)
		log("open")
	})
	finance.OrderConfirmDialog(open, finance.OrderConfirmDialogOptions{
		Lines: func() []finance.OrderSummaryLine {
			return []finance.OrderSummaryLine{{Label: "Symbol", Value: "MUJC"}, {Label: "Side", Value: "Buy"}, {Label: "Type", Value: "Limit 100.20"},
				{Label: "Quantity", Value: "100"}, {Label: "Estimated amount", Value: "10,020.00"}}
		},
		Risk: func() string { return "5× leverage: a 20% move against you wipes out the margin." },
		Acknowledge: func() string {
			if acknowledge.Get() {
				return "I understand leveraged products can lose more than the deposit"
			}
			return ""
		},
		OnAction: func(string) { log("confirmed") },
		OnClose:  func() { log("canceled") },
	})
}
