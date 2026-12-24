package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func marketsMarketStatusDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
	phase := ui.NewSignal(finance.MarketOpen)
	input.RadioGroup(phase, []input.RadioItem[finance.MarketPhase]{{Value: finance.MarketClosed, Label: "Closed"}, {Value: finance.MarketPreMarket, Label: "Pre-market"}, {Value: finance.MarketOpen, Label: "Open"}, {Value: finance.MarketAfterHours, Label: "After hours"}, {Value: finance.MarketHoliday, Label: "Holiday"}}, input.RadioGroupOptions{Horizontal: true}).
		OnChange(func() { log(fmt.Sprint(phase.Peek())) })
	marketsBody(disabled, func() {
		finance.MarketStatus(phase.Get, finance.MarketStatusOptions{Market: "NYSE",
			Now:       func() time.Time { return now },
			Next:      func() time.Time { return now.Add(5 * time.Hour) },
			NextPhase: func() finance.MarketPhase { return finance.MarketAfterHours }})
	})
}

func marketsTradingSessionClockDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	day := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC).Truncate(24 * time.Hour)
	market := finance.SessionMarket{ID: "nyse", Name: "NYSE", Location: time.FixedZone("EDT", -4*3600), Sessions: []finance.TradingSession{{Phase: finance.MarketOpen, Start: 570, End: 960}}}
	holiday := marketsCheck("Holiday", "", false, log)
	minute := marketsSlider("UTC minute", "", 870, 0, 1439, 1, log)
	markets := func() []finance.SessionMarket {
		now := market
		now.Holiday = holiday.Get()
		return []finance.SessionMarket{now}
	}
	marketsBody(disabled, func() {
		finance.TradingSessionClock(markets, finance.TradingSessionClockOptions{Now: func() time.Time { return day.Add(time.Duration(minute.Get()) * time.Minute) }})
	})
}

func marketsEconomicCalendarDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	countries := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	least, selected := ui.NewSignal(0), ui.NewSignal("")
	rows := []finance.EconomicEvent{{ID: "jobs", Country: "US", Title: "Payrolls", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"}}
	status, empty, failure := marketsDataState(log)
	filter := func() string { return fmt.Sprint(countries.Peek(), " ", least.Peek()) }
	before := filter()
	marketsBody(disabled, func() {
		finance.EconomicCalendar(countries, least, selected, marketsRows(status, empty, rows), finance.EconomicCalendarOptions{Status: status, Error: failure}).OnChange(func() {
			if now := filter(); now != before {
				before = now
				log(fmt.Sprint("filter ", countries.Peek(), least.Peek()))
				return
			}
			log(fmt.Sprint(selected.Peek(), selected.Peek() != ""))
		})
	})
}

func marketsEarningsCalendarDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	selected := ui.NewSignal("")
	rows := []finance.EarningsEvent{{ID: "a", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: finance.EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}}
	status, empty, failure := marketsDataState(log)
	marketsBody(disabled, func() {
		finance.EarningsCalendar(selected, marketsRows(status, empty, rows), finance.EarningsCalendarOptions{Status: status, Error: failure}).
			OnChange(func() { log(fmt.Sprint(selected.Peek(), selected.Peek() != "")) })
	})
}

func marketsNewsFeedDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	read := ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return false })
	rows := []finance.NewsItem{{ID: "a", Title: "Apple unveils new chips", Source: "Wire", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Symbols: []string{"AAPL"}}}
	status, empty, failure := marketsDataState(log)
	report := func(opened, symbol string) { log(fmt.Sprint(opened, symbol)) }
	marketsBody(disabled, func() {
		finance.NewsFeed(read, marketsRows(status, empty, rows), finance.NewsFeedOptions{Status: status, Error: failure,
			OnOpen:   func(id string) { report(id, "") },
			OnSymbol: func(code string) { report("", code) },
			OnRetry:  func() { report("", "") },
		}).OnChange(func() { report("", "") })
	})
}
