package finance_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
)

func ExampleGreeksTable() {
	rows := []finance.GreeksRow{{ID: "c100", Label: "AAPL 100 C", Greeks: finance.OptionGreeks{Delta: 0.5, Gamma: 0.03, Theta: -0.1, Vega: 0.2, Rho: 0.05}}}
	view := func() {
		core.Use(nil, func() {
			finance.GreeksTable(rows, finance.GreeksTableOptions{Notes: true})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleMarketStatus() {
	now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
	view := func() {
		core.Use(nil, func() {
			finance.MarketStatus(func() finance.MarketPhase { return finance.MarketOpen }, finance.MarketStatusOptions{Market: "NYSE",
				Now:       func() time.Time { return now },
				Next:      func() time.Time { return now.Add(5 * time.Hour) },
				NextPhase: func() finance.MarketPhase { return finance.MarketAfterHours }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleEconomicCalendar() {
	countries := ui.NewSignalFunc([]string(nil), nil)
	minImportance, selected := ui.NewSignal(0), ui.NewSignal("")
	rows := []finance.EconomicEvent{{ID: "jobs", Country: "US", Title: "Payrolls", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"}}
	view := func() {
		core.Use(nil, func() {
			finance.EconomicCalendar(countries, minImportance, selected, rows, finance.EconomicCalendarOptions{}).OnChange(func() {
				fmt.Println(selected.Peek())
			})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleEarningsCalendar() {
	selected := ui.NewSignal("")
	rows := []finance.EarningsEvent{{ID: "aapl", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: finance.EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}}
	view := func() {
		core.Use(nil, func() {
			finance.EarningsCalendar(selected, rows, finance.EarningsCalendarOptions{}).OnChange(func() {
				fmt.Println(selected.Peek())
			})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleLeverageSlider() {
	leverage := ui.NewSignal(5.0)
	view := func() {
		core.Use(nil, func() {
			finance.LeverageSlider(leverage, finance.LeverageSliderOptions{Warning: 10, Danger: 50}).OnChange(func() {
				fmt.Println("leverage", leverage.Peek())
			})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleMarginIndicator() {
	view := func() {
		core.Use(nil, func() {
			finance.MarginIndicator(0.62, finance.MarginIndicatorOptions{})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleMarketOverview() {
	indices := []finance.IndexQuote{{ID: "spx", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}}
	view := func() {
		core.Use(nil, func() {
			finance.MarketOverview(indices, finance.MarketOverviewOptions{
				Breadth: func() finance.MarketBreadth {
					return finance.MarketBreadth{Advancing: 2100, Declining: 1400, Unchanged: 300}
				},
				OnChoose: func(id string) { fmt.Println(id) }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleIndexCard() {
	q := finance.IndexQuote{Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}
	view := func() {
		core.Use(nil, func() {
			finance.IndexCard(func() finance.IndexQuote { return q }, finance.IndexCardOptions{OnClick: func() { fmt.Println(q.Name) }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleDepthLadder() {
	offset := ui.NewSignal(0)
	book := finance.OrderBookData{Bids: []finance.BookLevel{{Price: 100, Size: 5}}, Asks: []finance.BookLevel{{Price: 100.01, Size: 2}}}
	view := func() {
		core.Use(nil, func() {
			finance.DepthLadder(offset, 100.0, func() finance.OrderBookData { return book }, finance.DepthLadderOptions{TickSize: 0.01,
				OnOrder: func(price float64, side finance.OrderSide) { fmt.Println(price, side) }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleAssetAllocationChart() {
	items := []finance.AllocationItem{{ID: "stocks", Name: "Stocks", Value: 60, Target: 50}, {ID: "bonds", Name: "Bonds", Value: 40, Target: 50}}
	view := func() {
		core.Use(nil, func() {
			finance.AssetAllocationChart(items, finance.AssetAllocationChartOptions{Frame: chart.ChartFrame{Label: "Allocation"}})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleCurrencyConverter() {
	amount, from, to := ui.NewSignal(100.0), ui.NewSignal("USD"), ui.NewSignal("JPY")
	rate := ui.NewSignal(149.37)
	currencies := []finance.Currency{{Code: "USD", Name: "US Dollar", Decimals: 2}, {Code: "JPY", Name: "Yen"}}
	view := func() {
		core.Use(nil, func() {
			finance.CurrencyConverter(amount, from, to, currencies, finance.CurrencyConverterOptions{Rate: rate.Get,
				OnPairChange: func(from, to string) { rate.Set(0) }})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleLevel2Quotes() {
	book := finance.Level2Data{Bids: []finance.L2Level{{Price: 100, Size: 500, Orders: 12}}, Asks: []finance.L2Level{{Price: 100.01, Size: 200, Orders: 3}}}
	view := func() {
		core.Use(nil, func() {
			finance.Level2Quotes(func() finance.Level2Data { return book }, finance.Level2QuotesOptions{})
		})
	}
	ui.Render(view, 960, 440, 1)
}

func ExampleBidAskBar() {
	bid, ask := ui.NewSignal(620.0), ui.NewSignal(380.0)
	view := func() {
		core.Use(nil, func() {
			finance.BidAskBar(bid, ask, finance.BidAskBarOptions{})
		})
	}
	ui.Render(view, 960, 440, 1)
}
