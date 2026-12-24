package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/finance"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func marketsOptionChainDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	state := ui.NewSignal(finance.OptionChainState{})
	rows := []finance.OptionStrike{{Strike: 100, Call: finance.OptionQuote{Bid: 3, Ask: 3.2, Last: 3.1}, Put: finance.OptionQuote{Bid: 2, Ask: 2.2, Last: 2.1}}}
	precision := marketsSlider("Decimals", "decimals ", 2, 1, 8, 1, log)
	spot := marketsSlider("Spot", "spot ", 100.4, 95, 105, 0.1, log)
	marketsBody(disabled, func() {
		ui.DynamicOn(precision.Get, func(decimals float64) {
			report := func() {
				v := state.Peek()
				log(fmt.Sprint(v.Expiry, v.Strike, v.Side))
			}
			finance.OptionChain(state, []string{"Oct 17", "Nov 21"}, rows, finance.OptionChainOptions{Decimals: int(decimals), Spot: spot.Get, OnSubmit: report}).OnChange(report)
		})
	})
}

func marketsGreeksTableDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	rows := []finance.GreeksRow{{ID: "a", Label: "AAPL 100 C", Greeks: finance.OptionGreeks{Delta: 0.5, Gamma: 0.03, Theta: -0.1, Vega: 0.2, Rho: 0.05}}}
	precision := marketsSlider("Decimals", "decimals ", 2, 1, 8, 1, log)
	notes := marketsCheck("Notes", "notes ", true, log)
	marketsBody(disabled, func() {
		type look struct {
			decimals int
			notes    bool
		}
		ui.DynamicOn(func() look { return look{int(precision.Get()), notes.Get()} }, func(l look) {
			finance.GreeksTable(rows, finance.GreeksTableOptions{Decimals: l.decimals, Notes: l.notes})
		})
	})
}

func marketsPayoffDiagramDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	legs := []finance.OptionLeg{{Kind: finance.LegCall, Strike: 100, Premium: 3, Quantity: 1}}
	frame, empty := marketsFrame("PayoffDiagram", log)
	marketsBody(disabled, func() {
		finance.PayoffDiagram(c1Fixed(func() bool { return !empty() }, legs), finance.PayoffDiagramOptions{Frame: frame, Spot: func() float64 { return 103 }})
	})
}

func marketsWatchlistDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	selected, group := ui.NewSignal(""), ui.NewSignal("")
	hidden := ui.NewSet[finance.WatchColumn]()
	groups := ui.NewSignalFunc([]finance.WatchGroup{
		{ID: "tech", Name: "Technology", Items: []finance.WatchItem{{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Price: 227.5, Change: 2.7, ChangePercent: 1.2}, {ID: "MSFT", Symbol: "MSFT", Name: "Microsoft", Price: 418.2, Change: -2.5, ChangePercent: -0.6}}},
		{ID: "energy", Name: "Energy", Items: []finance.WatchItem{{ID: "XOM", Symbol: "XOM", Price: 117.4}}},
	}, func(a, b []finance.WatchGroup) bool { return false })
	// edit replaces the items of group i in a copy.
	edit := func(i int, change func(items []finance.WatchItem) []finance.WatchItem) {
		next := slices.Clone(groups.Peek())
		next[i].Items = change(slices.Clone(next[i].Items))
		groups.Set(next)
	}
	precision := marketsSlider("Decimals", "decimals ", 2, 1, 8, 1, log)
	input.Button("Refresh quotes", func() {
		edit(0, func(items []finance.WatchItem) []finance.WatchItem {
			items[0].Price += 0.1
			return items
		})
		log("quotes refreshed")
	}, input.ButtonOptions{Variant: c1Secondary})
	columns := func() string {
		var off []finance.WatchColumn
		for col := finance.WatchPrice; col <= finance.WatchVolume; col++ {
			if hidden.Has(col) {
				off = append(off, col)
			}
		}
		return fmt.Sprint(group.Get(), off)
	}
	ui.Watch(columns, func(now, _ string) { log("group/columns " + now) })
	report := func(rows []int, to int) { log(fmt.Sprint(selected.Peek(), rows, to)) }
	marketsBody(disabled, func() {
		ui.DynamicOn(precision.Get, func(decimals float64) {
			finance.Watchlist(selected, groups, finance.WatchlistOptions{Decimals: int(decimals), Group: group, Hidden: hidden,
				OnSubmit: func(finance.WatchItem) { report(nil, 0) },
				OnMove: func(rows []int, to int) {
					report(rows, to)
					i := max(slices.IndexFunc(groups.Peek(), func(g finance.WatchGroup) bool { return g.ID == group.Peek() }), 0)
					edit(i, func(items []finance.WatchItem) []finance.WatchItem { return marketsMove(items, rows, to) })
				},
			}).OnChange(func() { report(nil, 0) })
		})
	})
}

// marketsMove puts the rows before index to, keeping their order.
func marketsMove(items []finance.WatchItem, rows []int, to int) []finance.WatchItem {
	var moving, rest []finance.WatchItem
	at := to
	for j, item := range items {
		if slices.Contains(rows, j) {
			moving = append(moving, item)
			if j < to {
				at--
			}
		} else {
			rest = append(rest, item)
		}
	}
	return slices.Insert(rest, at, moving...)
}

func marketsSymbolSearchDemo(log func(string)) {
	disabled := marketsCheck("Disabled", "disabled ", false, log)
	query, market := ui.NewSignal(""), ui.NewSignal("")
	rows := []finance.MarketSymbol{{ID: "AAPL", Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}}
	status, empty, failure := marketsDataState(log)
	ready := marketsRows(status, empty, rows)
	results := func() []finance.MarketSymbol {
		out := []finance.MarketSymbol{}
		for _, row := range ready() {
			if (market.Get() == "" || market.Get() == row.Market) && strings.Contains(strings.ToUpper(row.Code+" "+row.Name), strings.ToUpper(query.Get())) {
				out = append(out, row)
			}
		}
		return out
	}
	report := func(code string) { log(fmt.Sprint(query.Peek(), market.Peek(), code)) }
	marketsBody(disabled, func() {
		finance.SymbolSearch(query, results, func(m finance.MarketSymbol) { report(m.Code) }, finance.SymbolSearchOptions{
			Loading: func() bool { return status() == data.DataLoading }, Error: failure, Markets: []string{"NASDAQ", "NYSE"}, Market: market, Recent: ready,
			OnRetry: func() { report("") },
		}).OnChange(func() { report("") })
	})
}
