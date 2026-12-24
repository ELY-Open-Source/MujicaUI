package finance

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var orderConfirmLines = []OrderSummaryLine{{"Symbol", "MUJC"}, {"Side", "Buy"}, {"Quantity", "100"}, {"Est. amount", "10,020.00"}}

type orderConfirmProbe struct {
	open                *ui.Signal[bool]
	confirmed, canceled int
}

func (p *orderConfirmProbe) tester(t *testing.T, risk, ack string) *ui.Tester {
	t.Helper()
	return tradingTester(t, core.GreenUp, 600, 500, func() {
		OrderConfirmDialog(p.open, OrderConfirmDialogOptions{
			Lines:       func() []OrderSummaryLine { return orderConfirmLines },
			Risk:        func() string { return risk },
			Acknowledge: func() string { return ack },
			OnAction:    func(string) { p.confirmed++ },
			OnClose:     func() { p.canceled++ },
		})
	})
}

func TestOrderConfirmDialogFocusesCancel(t *testing.T) {
	p := &orderConfirmProbe{open: ui.NewSignal(true)}
	tt := p.tester(t, "Leveraged products can lose more than the deposit.", "")
	tt.Frame()
	if !tt.Focused("Cancel") || !tt.HasText("10,020.00") || !tt.HasText("Leveraged products can lose more than the deposit.") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if p.canceled != 1 || p.confirmed != 0 || p.open.Peek() {
		t.Fatalf("Enter on Cancel: %+v", p)
	}
	p.open.Set(true)
	tt.Frame()
	if err := tt.Click("Place order"); err != nil {
		t.Fatal(err)
	}
	if p.confirmed != 1 || p.canceled != 1 || p.open.Peek() {
		t.Fatalf("confirm: %+v", p)
	}
}

func TestOrderConfirmDialogAcknowledgeAndEscape(t *testing.T) {
	p := &orderConfirmProbe{open: ui.NewSignal(true)}
	tt := p.tester(t, "", "I understand the risk")
	tt.Frame()
	_ = tt.Click("Place order")
	if p.confirmed != 0 || !p.open.Peek() {
		t.Fatal("confirmed before acknowledging")
	}
	_ = tt.Click("I understand the risk")
	_ = tt.Click("Place order")
	if p.confirmed != 1 {
		t.Fatal("acknowledged confirm refused")
	}
	tt.Advance(theme.PopupDuration * 2)
	p.open.Set(true)
	tt.Frame()
	_ = tt.Click("Place order")
	if p.confirmed != 1 {
		t.Fatal("acknowledgement survived reopening")
	}
	tt.Key(0, ui.KeyEscape)
	if p.canceled != 1 || p.open.Peek() {
		t.Fatalf("escape: %+v", p)
	}
	marketsPanic(t, func() { OrderConfirmDialog(ui.NewSignal(true), OrderConfirmDialogOptions{}) })
}

func TestOrderConfirmDialogSnapshot(t *testing.T) {
	open := ui.NewSignal(true)
	snapshot(t, "order_confirm_dialog", 560, 480, func() {
		OrderConfirmDialog(open, OrderConfirmDialogOptions{Lines: func() []OrderSummaryLine { return orderConfirmLines },
			Risk:        func() string { return "Leveraged products can lose more than the deposit." },
			Acknowledge: func() string { return "I understand the risk" }})
	})
}
