package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBidAskBarShares(t *testing.T) {
	bid, ask := ui.NewSignal(620.0), ui.NewSignal(380.0)
	tt := chatTester(t, 400, 100, func() {
		ui.Box().Style(s.Width(300)).Children(func() { BidAskBar(bid, ask, BidAskBarOptions{}) })
	})
	if !tt.HasText("Buy 62.0% · 620") || !tt.HasText("380 · Sell 38.0%") {
		t.Fatalf("texts %q", tt.Texts())
	}
	bid.Set(0)
	ask.Set(0)
	tt.Frame()
	if !tt.HasText("Buy 50.0% · 0") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	marketsPanic(t, func() { BidAskBar(-1.0, 2.0, BidAskBarOptions{}) })
}

func TestBidAskBarSnapshot(t *testing.T) {
	snapshot(t, "bid_ask_bar", 340, 80, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { BidAskBar(6234.0, 3820.0, BidAskBarOptions{}) })
	})
}
