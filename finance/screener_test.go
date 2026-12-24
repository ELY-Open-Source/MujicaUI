package finance

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func screenerSignal(conds ...ScreenerCondition) *ui.Signal[[]ScreenerCondition] {
	return ui.NewSignalFunc(conds, slices.Equal[[]ScreenerCondition])
}

func TestScreenerConditionsResultsSave(t *testing.T) {
	conds := screenerSignal(ScreenerCondition{ID: 1, Field: "pe", Op: ScreenerBelow, Value: 30})
	fields := []ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
	rows := []ScreenerRow{{ID: "a", Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {ID: "x", Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
	saved, changed := 0, 0
	off := ui.NewSignal(false)
	tt := finOpen(t, 800, 500, func() {
		Screener(conds, fields, rows, ScreenerOptions{OnSave: func() { saved++ }}).Disabled(off).
			OnChange(func() { changed++ }).Style(s.Height(460), s.Width(760))
	})
	if !tt.HasText("XOM") || tt.HasText("AAPL") || !tt.HasText("1 of 2 match") {
		t.Fatalf("filtered %q", tt.Texts())
	}
	_ = tt.Click("Save conditions")
	if saved != 1 {
		t.Fatal("save missing")
	}
	_ = tt.Click("Add condition")
	if len(conds.Peek()) != 2 || changed != 1 {
		t.Fatalf("conditions %v changes %d", conds.Peek(), changed)
	}
	_ = tt.Click("Remove condition 2")
	if len(conds.Peek()) != 1 || changed != 2 {
		t.Fatalf("removed %v changes %d", conds.Peek(), changed)
	}
	conds.Set(nil)
	tt.Frame()
	if !tt.HasText("AAPL") || changed != 2 {
		t.Fatalf("outside set: %q", tt.Texts())
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Add condition")
	if len(conds.Peek()) != 0 {
		t.Fatal("disabled added")
	}
	for op := ScreenerAbove; op <= ScreenerEqual; op++ {
		want := []bool{false, true, false, true, true}[op]
		if got := ScreenerMatch(ScreenerRow{Values: map[string]float64{"x": 10}}, []ScreenerCondition{{Field: "x", Op: op, Value: 10}}); got != want {
			t.Fatalf("op %d %v", op, got)
		}
	}
	if ScreenerMatch(ScreenerRow{}, []ScreenerCondition{{Field: "x", Op: ScreenerAbove, Value: 0}}) {
		t.Fatal("missing passed")
	}
}

func TestScreenerLargeData(t *testing.T) {
	rows := make([]ScreenerRow, 100_000)
	for i := range rows {
		id := strconv.Itoa(i)
		rows[i] = ScreenerRow{ID: id, Symbol: "S" + id, Values: map[string]float64{"pe": 10}}
	}
	tt := finOpen(t, 800, 500, func() {
		Screener(screenerSignal(), []ScreenerField{{ID: "pe", Label: "P/E"}}, rows, ScreenerOptions{}).Style(s.Height(350))
	})
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d texts", n)
	}
}

func TestScreenerSnapshot(t *testing.T) {
	conds := screenerSignal(ScreenerCondition{ID: 1, Field: "pe", Op: ScreenerBelow, Value: 30})
	snapshot(t, "screener", 820, 480, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Screener(conds, []ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}, {ID: "cap", Label: "Market cap (B)"}},
				[]ScreenerRow{{ID: "a", Symbol: "AAPL", Values: map[string]float64{"pe": 34, "cap": 3000}}, {ID: "x", Symbol: "XOM", Values: map[string]float64{"pe": 13, "cap": 450}}}, ScreenerOptions{}).Style(s.Height(440))
		})
	})
}
