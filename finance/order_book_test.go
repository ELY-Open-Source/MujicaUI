package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func orderBookSample() OrderBookData {
	return OrderBookData{
		Bids: []BookLevel{{100.00, 5}, {99.99, 3}, {99.94, 2}, {99.90, 4}},
		Asks: []BookLevel{{100.01, 1}, {100.02, 2}, {100.07, 6}},
	}
}

func TestOrderBookClickReportsPrice(t *testing.T) {
	var price float64
	var side OrderSide
	tt := tradingTester(t, core.GreenUp, 400, 500, func() {
		OrderBook(ui.NewSignal(0.0), orderBookSample, OrderBookOptions{OnClick: func(p float64, sd OrderSide) { price, side = p, sd }})
	})
	if err := tt.Click("Ask 100.02, size 2"); err != nil {
		t.Fatal(err)
	}
	if price != 100.02 || side != SideSell {
		t.Fatalf("clicked %v %v", price, side)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if price != 100.01 || side != SideSell {
		t.Fatalf("keyboard %v %v", price, side)
	}
	if !tt.HasText("0.01 (0.010%)") {
		t.Fatalf("spread missing: %q", tt.Texts())
	}
}

func TestOrderBookGroupsLevelsByTicks(t *testing.T) {
	group, changes := ui.NewSignal(0.05), 0
	tt := tradingTester(t, core.GreenUp, 400, 500, func() {
		OrderBook(group, orderBookSample, OrderBookOptions{Groups: []float64{0.01, 0.05, 0.1}}).OnChange(func() { changes++ })
	})
	// Bids round down, asks round up.
	for _, name := range []string{"Bid 100.00, size 5", "Bid 99.95, size 3", "Bid 99.90, size 6", "Ask 100.05, size 3", "Ask 100.10, size 6"} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("missing %q in %q", name, tt.Texts())
		}
	}
	group.Set(0.1)
	tt.Frame()
	if _, ok := tt.Find("Bid 99.90, size 9"); !ok || changes != 0 {
		t.Fatalf("set from outside: %d %q", changes, tt.Texts())
	}
	_ = tt.Click("Group")
	_ = tt.Click("0.01")
	if group.Peek() != 0.01 || changes != 1 {
		t.Fatalf("picked %v changes %d", group.Peek(), changes)
	}
}

func TestOrderBookFollowsBook(t *testing.T) {
	book := ui.NewSignalFunc(orderBookSample(), nil)
	tt := tradingTester(t, core.GreenUp, 400, 500, func() { OrderBook(ui.NewSignal(0.0), book.Get, OrderBookOptions{}) })
	next := orderBookSample()
	next.Bids[0].Size = 9
	book.Set(next)
	tt.Frame()
	if _, ok := tt.Find("Bid 100.00, size 9"); !ok {
		t.Fatalf("new book ignored: %q", tt.Texts())
	}
}

func TestOrderBookDisabledAndBadGroup(t *testing.T) {
	clicked := false
	tt := tradingTester(t, core.GreenUp, 400, 500, func() {
		OrderBook(ui.NewSignal(0.0), orderBookSample, OrderBookOptions{OnClick: func(float64, OrderSide) { clicked = true }}).Disabled(true)
	})
	_ = tt.Click("Bid 100.00, size 5")
	if clicked {
		t.Fatal("disabled book clicked")
	}
	marketsPanic(t, func() {
		OrderBook(ui.NewSignal(0.015), orderBookSample, OrderBookOptions{Groups: []float64{0.015}})
	})
}

func TestOrderBookSnapshot(t *testing.T) {
	group := ui.NewSignal(0.0)
	snapshot(t, "order_book", 320, 420, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			OrderBook(group, orderBookSample, OrderBookOptions{Depth: 4, Groups: []float64{0.01, 0.05}})
		})
	})
}

// A 100,000-level book builds only the shown depth.
func TestOrderBookLargeBook(t *testing.T) {
	book := OrderBookData{}
	for i := range 100_000 {
		book.Bids = append(book.Bids, BookLevel{Price: 1000 - float64(i)/100, Size: 1})
		book.Asks = append(book.Asks, BookLevel{Price: 1000.01 + float64(i)/100, Size: 1})
	}
	tt := tradingTester(t, core.GreenUp, 400, 900, func() {
		OrderBook(ui.NewSignal(0.0), func() OrderBookData { return book }, OrderBookOptions{})
	})
	if n := len(tt.Texts()); n > 80 {
		t.Fatalf("built %d texts", n)
	}
	if !tt.HasText("1,000.00") {
		t.Fatalf("best bid missing: %q", tt.Texts())
	}
}
