package finance

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func tickerTapeItems(n int) []TickerItem {
	var items []TickerItem
	for i := range n {
		items = append(items, TickerItem{ID: fmt.Sprint(i), Symbol: fmt.Sprintf("SYM%d", i), Price: 100 + float64(i), ChangePercent: float64(i%3 - 1)})
	}
	return items
}

func tickerTapeX(t *testing.T, tt *ui.Tester) float32 {
	t.Helper()
	r, ok := tt.Find("SYM0")
	if !ok {
		t.Fatalf("no SYM0 in %q", tt.Texts())
	}
	return r.X
}

func tickerTapeOpen(t *testing.T) *ui.Tester {
	t.Helper()
	return finOpen(t, 400, 80, func() {
		ui.Box().Style(s.Width(380)).Children(func() {
			TickerTape(tickerTapeItems(6), TickerTapeOptions{Speed: 200}).Style(s.Width(s.Fill))
		})
	})
}

func TestTickerTapeScrollsAndPausesOnHover(t *testing.T) {
	tt := tickerTapeOpen(t)
	x0 := tickerTapeX(t, tt)
	tt.Advance(60 * time.Millisecond)
	x1 := tickerTapeX(t, tt)
	if x1 >= x0 {
		t.Fatalf("did not scroll: %v -> %v", x0, x1)
	}
	tt.MoveTo(ui.Point{X: 100, Y: 25})
	tt.Frame()
	x2 := tickerTapeX(t, tt)
	tt.Advance(60 * time.Millisecond)
	if x3 := tickerTapeX(t, tt); x3 != x2 {
		t.Fatalf("moved under the pointer: %v -> %v", x2, x3)
	}
}

func TestTickerTapePausesOnFocus(t *testing.T) {
	tt := tickerTapeOpen(t)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Market ticker") {
		t.Fatal("tape not focusable")
	}
	tt.Frame()
	x0 := tickerTapeX(t, tt)
	tt.Advance(60 * time.Millisecond)
	if x1 := tickerTapeX(t, tt); x1 != x0 {
		t.Fatalf("moved while focused: %v -> %v", x0, x1)
	}
}

func TestTickerTapePagesUnderReducedMotion(t *testing.T) {
	tt := finOpen(t, 500, 80, func() {
		TickerTape(tickerTapeItems(5), TickerTapeOptions{PerPage: 2}).Style(s.Width(480))
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if !tt.HasText("SYM0") || tt.HasText("SYM2") || !tt.HasText("1 / 3") || !tt.HasText("−1.00%") {
		t.Fatalf("page 1: %q", tt.Texts())
	}
	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("SYM2") || tt.HasText("SYM0") || !tt.HasText("+1.00%") {
		t.Fatalf("page 2: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if !tt.HasText("SYM4") || !tt.HasText("3 / 3") {
		t.Fatalf("wrap back: %q", tt.Texts())
	}
}

func TestTickerTapeSnapshot(t *testing.T) {
	items := []TickerItem{{ID: "m", Symbol: "MUJC", Price: 412.08, ChangePercent: -1.35}, {ID: "a", Symbol: "AVE", Price: 88.2, ChangePercent: 2.1}, {ID: "o", Symbol: "OBLV", Price: 1204.5}}
	snapshot(t, "ticker_tape", 520, 60, func() {
		ui.Column().Style(s.Padding(10)).Children(func() { TickerTape(items, TickerTapeOptions{}) })
	})
}
