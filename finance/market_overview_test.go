package finance

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func marketBreadth() MarketBreadth { return MarketBreadth{2100, 1400, 300} }

func TestMarketOverviewBreadthStampAndChoice(t *testing.T) {
	got := ""
	disabled := ui.NewSignal(false)
	tt := chatTester(t, 760, 360, func() {
		MarketOverview([]IndexQuote{{ID: "sp", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}}, MarketOverviewOptions{
			Breadth: marketBreadth, AsOf: func() time.Time { return mktNow }, OnChoose: func(id string) { got = id }}).Disabled(disabled)
	})
	if !tt.HasText("2100 up") || !tt.HasText("1400 down") || !tt.HasText("As of 2026-10-05 14:30") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("S&P 500")
	if got != "sp" {
		t.Fatalf("chosen %q", got)
	}
	got = ""
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("S&P 500")
	if got != "" {
		t.Fatal("disabled chose")
	}
	marketsPanic(t, func() {
		MarketOverview([]IndexQuote(nil), MarketOverviewOptions{Breadth: func() MarketBreadth { return MarketBreadth{Advancing: -1} }})
	})
}

func TestMarketOverviewSnapshot(t *testing.T) {
	snapshot(t, "market_overview", 760, 360, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			MarketOverview([]IndexQuote{{ID: "sp", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: mktSeries(30, 0)},
				{ID: "nq", Name: "Nasdaq", Price: 18137.85, Change: -219.22, ChangePercent: -1.2, Series: mktSeries(30, 2)}},
				MarketOverviewOptions{Breadth: marketBreadth, AsOf: func() time.Time { return mktNow }})
		})
	})
}
