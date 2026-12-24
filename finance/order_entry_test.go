package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type orderEntryProbe struct {
	s        OrderEntryState
	draft    *ui.Signal[OrderDraft]
	opts     OrderEntryOptions
	disabled *ui.Signal[bool]
	orders   []OrderDraft
	checks   []uint64
	checked  []OrderDraft
	changes  int
}

func newOrderEntryProbe(opts OrderEntryOptions) *orderEntryProbe {
	return &orderEntryProbe{draft: ui.NewSignal(OrderDraft{}), opts: opts, disabled: ui.NewSignal(false)}
}

func (p *orderEntryProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	return tradingTester(t, core.GreenUp, 520, 700, func() {
		OrderEntry(p.draft, &p.s, func(o OrderDraft) { p.orders = append(p.orders, o) }, p.opts).
			Disabled(p.disabled.Get).OnChange(func() { p.changes++ })
	})
}

func (p *orderEntryProbe) set(tt *ui.Tester, edit func(d *OrderDraft)) {
	d := p.draft.Peek()
	edit(&d)
	p.draft.Set(d)
	tt.Frame()
}

func TestOrderEntryLimitSubmitOnce(t *testing.T) {
	p := newOrderEntryProbe(OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100 }})
	tt := p.tester(t)
	_ = tt.Click("Quantity")
	tt.Type("10")
	_ = tt.Click("Limit price")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99.5")
	if !tt.HasText("≈ 995.00") || p.changes == 0 {
		t.Fatalf("estimate: %d %q", p.changes, tt.Texts())
	}
	if err := tt.Click("Buy MUJC"); err != nil {
		t.Fatal(err)
	}
	_ = tt.Click("Buy MUJC")
	if len(p.orders) != 1 || p.orders[0] != (OrderDraft{Side: SideBuy, Type: OrderLimit, Quantity: 10, Price: 99.5}) {
		t.Fatalf("orders %+v", p.orders)
	}
	p.s.EndSubmit("")
	tt.Frame()
	_ = tt.Click("Buy MUJC")
	if len(p.orders) != 2 {
		t.Fatalf("after EndSubmit: %d orders", len(p.orders))
	}
}

func TestOrderEntryValidatesByType(t *testing.T) {
	p := newOrderEntryProbe(OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100 }, MaxQuantity: 50})
	tt := p.tester(t)
	_ = tt.Click("Buy MUJC")
	if len(p.orders) != 0 || !tt.HasText("Enter a quantity above zero.") || !tt.HasText("Required") {
		t.Fatalf("empty order: %q", tt.Texts())
	}
	if !tt.Focused("Quantity") {
		t.Fatal("first error not focused")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("80")
	tt.Key(0, ui.KeyTab)
	if !tt.HasText("At most 50.") {
		t.Fatalf("max: %q", tt.Texts())
	}
	p.set(tt, func(d *OrderDraft) { d.Type, d.Side, d.Quantity, d.Trigger = OrderStop, SideSell, 5, 101 })
	_ = tt.Click("Sell MUJC")
	if len(p.orders) != 0 || !tt.HasText("A sell stop triggers below the last price.") || tt.HasText("Limit price") {
		t.Fatalf("stop: %q", tt.Texts())
	}
	p.set(tt, func(d *OrderDraft) { d.Trigger = 98 })
	_ = tt.Click("Sell MUJC")
	if len(p.orders) != 1 || p.orders[0].Type != OrderStop || p.orders[0].Trigger != 98 {
		t.Fatalf("orders %+v", p.orders)
	}
}

// An old draft's check cannot clear a newer draft.
func TestOrderEntryAsyncCheckIsVersioned(t *testing.T) {
	p := newOrderEntryProbe(OrderEntryOptions{})
	p.opts = OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100 }, Check: func(o OrderDraft, v uint64) {
		p.checks, p.checked = append(p.checks, v), append(p.checked, o)
	}}
	p.s.started = true
	p.draft.Set(OrderDraft{Side: SideBuy, Type: OrderMarket, Quantity: 10})
	tt := p.tester(t)
	_ = tt.Click("Buy MUJC")
	if len(p.checks) != 1 || len(p.orders) != 0 {
		t.Fatalf("checks %v orders %d", p.checks, len(p.orders))
	}
	p.set(tt, func(d *OrderDraft) { d.Quantity = 20 })
	if p.s.Resolve(p.checks[0], "") {
		t.Fatal("stale check accepted")
	}
	tt.Frame()
	if len(p.checks) != 2 || p.checked[1].Quantity != 20 || len(p.orders) != 0 {
		t.Fatalf("checks %v orders %d", p.checks, len(p.orders))
	}
	p.s.Resolve(p.checks[1], "Not enough buying power.")
	tt.Frame()
	tt.Frame()
	if len(p.orders) != 0 || !tt.HasText("Not enough buying power.") {
		t.Fatalf("failed check submitted: %q", tt.Texts())
	}
}

func TestOrderEntryDisabledAndReset(t *testing.T) {
	p := newOrderEntryProbe(OrderEntryOptions{Symbol: "MUJC", Initial: OrderDraft{Quantity: 1, Price: 50}})
	p.disabled.Set(true)
	tt := p.tester(t)
	_ = tt.Click("Quantity")
	tt.Type("9")
	_ = tt.Click("Buy MUJC")
	if p.draft.Peek().Quantity != 1 || len(p.orders) != 0 {
		t.Fatalf("disabled entry changed: %+v", p.draft.Peek())
	}
	p.disabled.Set(false)
	p.set(tt, func(d *OrderDraft) { d.Quantity, d.Side = 7, SideSell })
	n := p.changes
	_ = tt.Click("Reset")
	if p.changes != n+1 {
		t.Fatalf("reset reported %d changes", p.changes-n)
	}
	if p.draft.Peek() != (OrderDraft{Side: SideBuy, Quantity: 1, Price: 50}) {
		t.Fatalf("reset: %+v", p.draft.Peek())
	}
}

func TestOrderEntrySnapshot(t *testing.T) {
	draft := ui.NewSignal(OrderDraft{Side: SideBuy, Type: OrderStopLimit, Quantity: 25, Price: 101.5, Trigger: 101})
	state := &OrderEntryState{started: true}
	snapshot(t, "order_entry", 420, 520, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			OrderEntry(draft, state, func(OrderDraft) {}, OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100.2 }})
		})
	})
}
