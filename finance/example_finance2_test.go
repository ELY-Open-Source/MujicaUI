//go:build mujica_old

package finance_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExampleEarningsCalendar() {
	var state data.DataTableState[string]
	rows := []finance.EarningsEvent{{ID: "a", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: finance.EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := finance.EarningsCalendar(c, &state, rows, finance.EarningsCalendarOptions{})
		if r.Changed() || r.Submitted() || r.SortChanged() || r.Retried() {
			fmt.Println(state.Selected())
		}
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleSentimentGauge() {
	value := 72.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.SentimentGauge(c, value, finance.SentimentGaugeOptions{Label: "Fear & Greed"})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleTimeAndSales() {
	var state finance.TimeAndSalesState
	trades := []finance.TradePrint{{ID: "1", Time: time.Now(), Price: 100.01, Size: 300, Side: finance.SideBuy}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.TimeAndSales(c, &state, trades, finance.TimeAndSalesOptions{LargeSize: 1000})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderEntry() {
	var state finance.OrderEntryState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if order, ok := finance.OrderEntry(c, &state, finance.OrderEntryOptions{Symbol: "MUJC", Last: 100.2}).Submitted(); ok {
			fmt.Println("place", order.Quantity)
			state.EndSubmit("")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePositionTable() {
	var state data.DataTableState[string]
	rows := []finance.PositionRow{{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := finance.PositionTable(c, &state, rows, finance.PositionTableOptions{}).Acted(); ok {
			fmt.Println("close", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrderTable() {
	var state finance.OrderTableState
	rows := []finance.OrderRow{{ID: "o1", Symbol: "MUJC", Side: finance.SideBuy, Price: 99.5, Quantity: 100, Filled: 40, Status: finance.OrderPartial}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := finance.OrderTable(c, &state, rows, finance.OrderTableOptions{}).Acted(); ok {
			fmt.Println("cancel", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTradeHistoryTable() {
	var state finance.TradeHistoryTableState
	rows := []finance.FillRow{{ID: "f1", Time: time.Now(), Symbol: "MUJC", Side: finance.SideBuy, Price: 400, Quantity: 10, Fee: 1.2}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if fills, ok := finance.TradeHistoryTable(c, &state, rows, finance.TradeHistoryTableOptions{}).Exported(); ok {
			fmt.Println("export", len(fills))
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLeverageSlider() {
	leverage := 5.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if finance.LeverageSlider(c, &leverage, finance.LeverageSliderOptions{Warning: 10, Danger: 50}).Changed() {
			fmt.Println("leverage", leverage)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMarginIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		finance.MarginIndicator(c, 0.86, finance.MarginIndicatorOptions{})
	}
	ui.Render(view, 400, 300, 1)
}
