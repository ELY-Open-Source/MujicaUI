package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func depthLadderBook() OrderBookData {
	return OrderBookData{Bids: []BookLevel{{100.00, 5}, {99.99, 3}}, Asks: []BookLevel{{100.01, 2}, {100.03, 7}}}
}

func TestDepthLadderCentersAndOrders(t *testing.T) {
	offset := ui.NewSignal(0)
	var price float64
	var side OrderSide
	tt := chatTester(t, 400, 600, func() {
		DepthLadder(offset, 100.004, depthLadderBook, DepthLadderOptions{TickSize: 0.01, Rows: 7,
			OnOrder: func(p float64, sd OrderSide) { price, side = p, sd }})
	})
	top, _ := tt.Find("100.03")
	mid, _ := tt.Find("Last price 100.00")
	bottom, _ := tt.Find("99.97")
	if !(top.Y < mid.Y && mid.Y < bottom.Y) || tt.HasText("100.04") {
		t.Fatalf("not centered: %v %v %v %q", top, mid, bottom, tt.Texts())
	}
	if err := tt.Click("Sell at 100.03"); err != nil {
		t.Fatal(err)
	}
	if price != 100.03 || side != SideSell {
		t.Fatalf("clicked %v %v", price, side)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if price != 100.03 || side != SideBuy {
		t.Fatalf("keyboard %v %v", price, side)
	}
	if !tt.HasText("7") || !tt.HasText("5") {
		t.Fatalf("sizes: %q", tt.Texts())
	}
}

func TestDepthLadderScrollsAndRecenters(t *testing.T) {
	offset := ui.NewSignal(0)
	changes := 0
	tt := chatTester(t, 400, 600, func() {
		DepthLadder(offset, 100.0, depthLadderBook, DepthLadderOptions{TickSize: 0.01, Rows: 7}).OnChange(func() { changes++ })
	})
	_ = tt.Click("Buy at 100.00")
	tt.Key(0, ui.KeyPageUp)
	if offset.Peek() != 3 || changes != 1 || !tt.HasText("100.06") {
		t.Fatalf("page up: offset %d changes %d %q", offset.Peek(), changes, tt.Texts())
	}
	tt.Scroll(ui.Point{X: 100, Y: 200}, 0, 40)
	if offset.Peek() != 2 {
		t.Fatalf("wheel: offset %d", offset.Peek())
	}
	if err := tt.Click("Center on last price"); err != nil {
		t.Fatal(err)
	}
	if offset.Peek() != 0 || tt.HasText("Center on last price") {
		t.Fatalf("recenter: %d", offset.Peek())
	}
	offset.Set(3)
	tt.Frame()
	if !tt.HasText("100.06") {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
}

// Only the visible rows are built, whatever the book's size.
func TestDepthLadderLargeBook(t *testing.T) {
	book := OrderBookData{}
	for i := range 100_000 {
		book.Bids = append(book.Bids, BookLevel{Price: 100 - float64(i)/100, Size: 1})
	}
	reads := 0
	tt := chatTester(t, 400, 600, func() {
		DepthLadder(ui.NewSignal(0), 100.0, func() OrderBookData { reads++; return book }, DepthLadderOptions{TickSize: 0.01, Rows: 9})
	})
	if n := len(tt.Texts()); n > 60 {
		t.Fatalf("built %d texts", n)
	}
	before := reads
	tt.Frame()
	if reads != before || before != 1 {
		t.Fatalf("index rebuilt without a change: %d reads, then %d", before, reads)
	}
}

func TestDepthLadderDisabledAndBadTick(t *testing.T) {
	offset := ui.NewSignal(0)
	clicked := false
	tt := chatTester(t, 400, 600, func() {
		DepthLadder(offset, 100.0, depthLadderBook, DepthLadderOptions{TickSize: 0.01,
			OnOrder: func(float64, OrderSide) { clicked = true }}).Disabled(true)
	})
	_ = tt.Click("Buy at 100.00")
	tt.Scroll(ui.Point{X: 100, Y: 200}, 0, 40)
	if clicked || offset.Peek() != 0 {
		t.Fatal("disabled ladder acted")
	}
	marketsPanic(t, func() { DepthLadder(offset, 100.0, depthLadderBook, DepthLadderOptions{}) })
}

func TestDepthLadderSnapshot(t *testing.T) {
	snapshot(t, "depth_ladder", 340, 340, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			DepthLadder(ui.NewSignal(0), 100.0, depthLadderBook, DepthLadderOptions{TickSize: 0.01, Rows: 7})
		})
	})
}
