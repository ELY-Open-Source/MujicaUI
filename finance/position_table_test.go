package finance

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func positionSample() []PositionRow {
	return []PositionRow{
		{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08},
		{ID: "p2", Symbol: "AVE", Quantity: 50, AvgCost: 90, Price: 88.2},
	}
}

// tradingBox sizes a table inside a tester.
func tradingBox(w, h float32, view func()) {
	ui.Column().Style(s.Width(s.Length(w)), s.Height(s.Length(h))).Children(view)
}

func TestPositionTableValuesAndClose(t *testing.T) {
	selected := ui.NewSignal("")
	closed, changes := "", 0
	tt := tradingTester(t, core.GreenUp, 1000, 400, func() {
		tradingBox(960, 300, func() {
			PositionTable(selected, positionSample(), PositionTableOptions{OnAction: func(id string) { closed = id }}).OnChange(func() { changes++ })
		})
	})
	for _, want := range []string{"41,208.00", "+1,208.00", "+3.02%", "−90.00", "−2.00%"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Close AVE"); err != nil {
		t.Fatal(err)
	}
	if closed != "p2" {
		t.Fatalf("closed %q", closed)
	}
	before := changes
	_ = tt.Click("MUJC")
	if selected.Peek() != "p1" || changes == before {
		t.Fatalf("selected %q changes %d", selected.Peek(), changes)
	}
}

// Selection follows the row ID when rows reorder and change.
func TestPositionTableStableIDs(t *testing.T) {
	selected := ui.NewSignal("")
	first := positionSample()
	rows := ui.NewSignalFunc(first, nil)
	tt := tradingTester(t, core.GreenUp, 1000, 400, func() {
		tradingBox(960, 300, func() { PositionTable(selected, rows.Get, PositionTableOptions{}) })
	})
	_ = tt.Click("AVE")
	rows.Set([]PositionRow{{ID: "p3", Symbol: "OBLV", Quantity: 1, AvgCost: 1, Price: 1}, {ID: "p2", Symbol: "AVE", Quantity: 60, AvgCost: 90, Price: 91}, first[0]})
	tt.Frame()
	if selected.Peek() != "p2" || !tt.HasText("5,460.00") {
		t.Fatalf("selection %q texts %q", selected.Peek(), tt.Texts())
	}
}

func TestPositionTableDisabledAndLargeData(t *testing.T) {
	selected := ui.NewSignal("")
	rows := make([]PositionRow, 100_000)
	for i := range rows {
		rows[i] = PositionRow{ID: fmt.Sprint(i), Symbol: fmt.Sprintf("S%05d", i), Quantity: 1, AvgCost: 1, Price: 2}
	}
	closed := false
	tt := tradingTester(t, core.GreenUp, 1000, 400, func() {
		tradingBox(960, 300, func() {
			PositionTable(selected, rows, PositionTableOptions{OnAction: func(string) { closed = true }}).Disabled(true)
		})
	})
	_ = tt.Click("Close S00000")
	if closed {
		t.Fatal("disabled table closed a position")
	}
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d texts for 100,000 rows", n)
	}
}

func TestPositionTableSnapshot(t *testing.T) {
	selected := ui.NewSignal("")
	snapshot(t, "position_table", 1040, 220, func() {
		ui.Column().Style(s.Padding(16), s.Height(s.Length(200)), s.Width(s.Length(1010))).Children(func() {
			PositionTable(selected, positionSample(), PositionTableOptions{})
		})
	})
}
