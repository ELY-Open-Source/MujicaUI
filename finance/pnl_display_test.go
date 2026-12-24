package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestPnLDisplaySignsAndMask(t *testing.T) {
	hidden, n := ui.NewSignal(false), 0
	pnl := ui.NewSignal(PnL{Realized: 1200.5, Unrealized: -340, Today: 0})
	tt := tradingTester(t, core.GreenUp, 520, 160, func() {
		PnLDisplay(pnl.Get, hidden, PnLDisplayOptions{Currency: "$"}).OnChange(func() { n++ })
	})
	for _, want := range []string{"+$1,200.50", "−$340.00", "$0.00"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Hide amounts"); err != nil {
		t.Fatal(err)
	}
	if !hidden.Peek() || n != 1 || tt.HasText("+$1,200.50") {
		t.Fatalf("mask: hidden %v changes %d texts %q", hidden.Peek(), n, tt.Texts())
	}
	if _, ok := tt.Find("Realized, hidden"); !ok {
		t.Fatal("masked amount still spoken")
	}
	tt.Key(0, ui.KeySpace)
	if hidden.Peek() || n != 2 {
		t.Fatalf("keyboard toggle: hidden %v", hidden.Peek())
	}
	hidden.Set(true)
	tt.Frame()
	if tt.HasText("+$1,200.50") || n != 2 {
		t.Fatalf("set from outside: %q changes %d", tt.Texts(), n)
	}
	hidden.Set(false)
	pnl.Set(PnL{Realized: -5})
	tt.Frame()
	if !tt.HasText("−$5.00") {
		t.Fatalf("followed: %q", tt.Texts())
	}
}

func TestPnLDisplaySnapshot(t *testing.T) {
	hidden := ui.NewSignal(false)
	snapshot(t, "pnl_display", 460, 100, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			PnLDisplay(func() PnL { return PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88} }, hidden, PnLDisplayOptions{Currency: "$"})
		})
	})
}
