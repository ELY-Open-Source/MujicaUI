package finance

import (
	"math"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func greeksRows() []GreeksRow {
	return []GreeksRow{
		{ID: "c", Label: "AAPL 230 C", Greeks: OptionGreeks{0.52, 0.031, -0.12, 0.21, 0.05}},
		{ID: "p", Label: "AAPL 220 P", Greeks: OptionGreeks{-0.38, 0.028, -0.10, 0.19, math.NaN()}},
	}
}

func TestGreeksTableValuesAndPrecision(t *testing.T) {
	tt := chatTester(t, 640, 320, func() { GreeksTable(greeksRows(), GreeksTableOptions{}) })
	for _, s := range []string{"Delta", "Rho", "+0.5200", "−0.1200", "+0.0310", "—"} {
		if !tt.HasText(s) {
			t.Errorf("%q missing from %q", s, tt.Texts())
		}
	}
	tt = chatTester(t, 640, 320, func() { GreeksTable(greeksRows(), GreeksTableOptions{Decimals: 2}) })
	if !tt.HasText("+0.52") || tt.HasText("+0.5200") {
		t.Fatalf("decimals: %q", tt.Texts())
	}
}

func TestGreeksTableFollowsRows(t *testing.T) {
	rows := ui.NewSignalFunc(greeksRows(), nil)
	tt := chatTester(t, 640, 320, func() { GreeksTable(rows, GreeksTableOptions{}) })
	next := greeksRows()
	next[0].Greeks.Delta = 0.61
	rows.Set(next)
	tt.Frame()
	if !tt.HasText("+0.6100") || tt.HasText("+0.5200") {
		t.Fatalf("followed: %q", tt.Texts())
	}
}

func TestGreeksTableLarge(t *testing.T) {
	rows := make([]GreeksRow, 100000)
	for i := range rows {
		rows[i] = GreeksRow{ID: strconv.Itoa(i), Label: "Contract", Greeks: OptionGreeks{Delta: 0.5}}
	}
	tt := chatTester(t, 640, 400, func() { GreeksTable(rows, GreeksTableOptions{}) })
	if n := len(tt.Texts()); n > 200 {
		t.Fatalf("built %d texts", n)
	}
}

func TestGreeksTableNotes(t *testing.T) {
	tt := chatTester(t, 640, 320, func() { GreeksTable(greeksRows(), GreeksTableOptions{}) })
	if tt.HasText("Price change per day as time passes.") {
		t.Fatal("notes shown without Notes")
	}
	tt = chatTester(t, 640, 420, func() { GreeksTable(greeksRows(), GreeksTableOptions{Notes: true}) })
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "Price change per day as time passes.") {
		t.Fatalf("notes missing %q", tt.Texts())
	}
	marketsPanic(t, func() { GreeksTable([]GreeksRow(nil), GreeksTableOptions{Decimals: -1}) })
}

func TestGreeksTableSnapshot(t *testing.T) {
	snapshot(t, "greeks_table", 640, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { GreeksTable(greeksRows(), GreeksTableOptions{Notes: true}) })
	})
}
