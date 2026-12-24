package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIndexCardQuoteAndKeyboard(t *testing.T) {
	count := 0
	disabled := ui.NewSignal(false)
	price := ui.NewSignal(5751.07)
	q := func() IndexQuote {
		return IndexQuote{Name: "Index", Price: price.Get(), Change: 51.13, ChangePercent: 0.9, Series: []float64{100, 110, 105}}
	}
	tt := chatTester(t, 500, 300, func() { IndexCard(q, IndexCardOptions{OnClick: func() { count++ }}).Disabled(disabled) })
	if !tt.HasText("5,751.07") || !tt.HasText("+51.13 (+0.90%)") {
		t.Fatalf("texts %q", tt.Texts())
	}
	price.Set(5800)
	tt.Frame()
	if !tt.HasText("5,800.00") {
		t.Fatalf("followed: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if count != 1 {
		t.Fatalf("count %d", count)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Index")
	if count != 1 {
		t.Fatal("disabled click")
	}
	marketsPanic(t, func() { IndexCard(func() IndexQuote { return IndexQuote{} }, IndexCardOptions{}) })
}

func TestIndexCardSnapshot(t *testing.T) {
	snapshot(t, "index_card", 260, 220, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			IndexCard(func() IndexQuote {
				return IndexQuote{Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9, Series: mktSeries(30, 0)}
			}, IndexCardOptions{})
		})
	})
}
