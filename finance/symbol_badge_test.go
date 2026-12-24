package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSymbolBadgeClickKeysAndDisabled(t *testing.T) {
	disabled := ui.NewSignal(false)
	count := 0
	tt := chatTester(t, 500, 150, func() {
		SymbolBadge(MarketSymbol{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"},
			SymbolBadgeOptions{OnClick: func() { count++ }}).Disabled(disabled)
	})
	_ = tt.Click("AAPL")
	tt.Key(0, ui.KeyEnter)
	if count != 2 {
		t.Fatalf("clicks %d", count)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("AAPL")
	tt.Key(0, ui.KeyEnter)
	if count != 2 {
		t.Fatal("disabled activated")
	}
	marketsPanic(t, func() { SymbolBadge(MarketSymbol{}, SymbolBadgeOptions{}) })
}

func TestSymbolBadgeSnapshot(t *testing.T) {
	snapshot(t, "symbol_badge", 420, 100, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				SymbolBadge(MarketSymbol{Code: "AAPL", Market: "NASDAQ", Type: "Stock"}, SymbolBadgeOptions{OnClick: func() {}})
				SymbolBadge(MarketSymbol{Code: "600519", Market: "SSE"}, SymbolBadgeOptions{})
			})
		})
	})
}
