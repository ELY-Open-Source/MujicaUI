package finance

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

func timeAndSalesTrades(n int) []TradePrint {
	at := time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC)
	out := make([]TradePrint, n)
	for i := range out {
		side := SideBuy
		if i%2 == 1 {
			side = SideSell
		}
		out[i] = TradePrint{ID: fmt.Sprint(i), Time: at.Add(time.Duration(i) * time.Second), Price: 100 + float64(i%50)/100, Size: float64(i%7 + 1), Side: side}
	}
	return out
}

func TestTimeAndSalesNewestFirstAndLargeMark(t *testing.T) {
	trades := timeAndSalesTrades(3)
	trades[1].Size = 5000
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(ui.NewSignal(false), trades, TimeAndSalesOptions{LargeSize: 1000}).Style(s.Width(440))
	})
	newest, _ := tt.Find("09:30:02")
	oldest, _ := tt.Find("09:30:00")
	if newest.Y >= oldest.Y {
		t.Fatalf("newest %v not above oldest %v", newest, oldest)
	}
	if !tt.HasText("5,000") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if _, ok := tt.Find("09:30:01 Ask 100.01 5,000, large trade"); !ok {
		t.Fatal("large trade not spoken")
	}
}

func TestTimeAndSalesPauseHoldsView(t *testing.T) {
	paused := ui.NewSignal(false)
	trades := ui.NewSignalFunc(timeAndSalesTrades(2), slices.Equal[[]TradePrint])
	n := 0
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(paused, trades, TimeAndSalesOptions{}).OnChange(func() { n++ }).Style(s.Width(440))
	})
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	trades.Set(timeAndSalesTrades(5))
	tt.Frame()
	if tt.HasText("09:30:04") || !tt.HasText("Resume (3 new)") || !paused.Peek() || n != 1 {
		t.Fatalf("paused view moved: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("09:30:04") || paused.Peek() || n != 2 {
		t.Fatalf("resume: %q", tt.Texts())
	}
	paused.Set(true)
	tt.Frame()
	if !tt.HasText("Resume") || n != 2 {
		t.Fatalf("outside pause: %q", tt.Texts())
	}
}

// A new trade shows on top of a view left at the top.
func TestTimeAndSalesNewTradeShowsOnTop(t *testing.T) {
	trades := ui.NewSignalFunc(timeAndSalesTrades(100), slices.Equal[[]TradePrint])
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(ui.NewSignal(false), trades, TimeAndSalesOptions{}).Style(s.Width(440))
	})
	trades.Set(timeAndSalesTrades(101))
	tt.Frame()
	if !tt.HasText("09:31:40") {
		t.Fatalf("newest hidden: %q", tt.Texts())
	}
}

// New trades bring the view back to the top, also from scrolled away; a paused one stays.
func TestTimeAndSalesReturnsToTop(t *testing.T) {
	paused := ui.NewSignal(false)
	trades := ui.NewSignalFunc(timeAndSalesTrades(100), slices.Equal[[]TradePrint])
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(paused, trades, TimeAndSalesOptions{}).Style(s.Width(440))
	})
	first, _ := tt.Find("09:31:39")
	top := func(want string) {
		t.Helper()
		if r, ok := tt.Find(want); !ok || r.Y != first.Y {
			t.Fatalf("%s not on top: %v %v", want, r, ok)
		}
	}
	trades.Set(timeAndSalesTrades(130))
	tt.Frame()
	top("09:32:09")
	scroll := func() {
		tt.Scroll(ui.Point{X: 200, Y: 200}, 0, 600)
		tt.Frame()
		if r, ok := tt.Find("09:32:09"); ok && r.Y == first.Y {
			t.Fatal("did not scroll")
		}
	}
	scroll()
	trades.Set(timeAndSalesTrades(131))
	tt.Frame()
	top("09:32:10")
	scroll()
	paused.Set(true)
	tt.Frame()
	held := tt.Texts()
	trades.Set(timeAndSalesTrades(140))
	tt.Frame()
	if tt.HasText("09:32:19") || len(tt.Texts()) != len(held) {
		t.Fatalf("paused view moved: %q", tt.Texts())
	}
	if err := tt.Click("Resume (9 new)"); err != nil {
		t.Fatal(err)
	}
	top("09:32:19")
}

// The list keeps its empty, appending and failed states, and refuses twin IDs.
func TestTimeAndSalesListStates(t *testing.T) {
	status := ui.NewSignal(data.DataReady)
	trades := ui.NewSignalFunc([]TradePrint(nil), slices.Equal[[]TradePrint])
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(ui.NewSignal(false), trades, TimeAndSalesOptions{Status: status.Get, Error: func() string { return "Feed down" }}).Style(s.Width(440))
	})
	if !tt.HasText("No trades yet") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	trades.Set(timeAndSalesTrades(3))
	status.Set(data.DataLoadingMore)
	tt.Frame()
	if !tt.HasText("09:30:02") || !tt.HasText("Loading more") {
		t.Fatalf("appending: %q", tt.Texts())
	}
	status.Set(data.DataFailed)
	tt.Frame()
	if !tt.HasText("09:30:02") || !tt.HasText("Feed down") || !tt.HasText("Retry") {
		t.Fatalf("failed: %q", tt.Texts())
	}
	marketsPanic(t, func() {
		TimeAndSales(ui.NewSignal(false), []TradePrint{{ID: "a", Side: SideBuy}, {ID: "a", Side: SideBuy}}, TimeAndSalesOptions{})
	})
}

func TestTimeAndSalesBuildsOnlyVisibleRows(t *testing.T) {
	trades := timeAndSalesTrades(100_000)
	tt := finOpen(t, 500, 400, func() {
		TimeAndSales(ui.NewSignal(false), trades, TimeAndSalesOptions{}).Style(s.Width(440))
	})
	if !tt.HasText("13:16:39") {
		t.Fatalf("newest trade not on top: %q", tt.Texts()[:8])
	}
	if got := len(tt.Texts()); got > 120 {
		t.Fatalf("built %d texts for 100,000 trades", got)
	}
}

func TestTimeAndSalesSnapshot(t *testing.T) {
	trades := timeAndSalesTrades(8)
	trades[5].Size = 4000
	paused := ui.NewSignal(false)
	snapshot(t, "time_and_sales", 420, 360, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			TimeAndSales(paused, trades, TimeAndSalesOptions{LargeSize: 1000, Height: 320})
		})
	})
}
