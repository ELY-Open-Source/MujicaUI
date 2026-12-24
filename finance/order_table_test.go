package finance

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func orderTableSample() []OrderRow {
	return []OrderRow{
		{ID: "o1", Symbol: "MUJC", Side: SideBuy, Type: OrderLimit, Price: 99.5, Quantity: 100, Filled: 40, Status: OrderPartial},
		{ID: "o2", Symbol: "AVE", Side: SideSell, Type: OrderMarket, Quantity: 10, Filled: 10, Status: OrderFilled},
		{ID: "o3", Symbol: "OBLV", Side: SideBuy, Type: OrderStop, Price: 12, Quantity: 5, Status: OrderCanceled},
		{ID: "o4", Symbol: "DOLO", Side: SideSell, Type: OrderLimit, Price: 7.25, Quantity: 30, Status: OrderOpen},
	}
}

type orderTableProbe struct {
	filter   *ui.Signal[OrderFilter]
	rows     *ui.Signal[[]OrderRow]
	version  *ui.Signal[int]
	disabled bool
	acted    string
	changes  int
}

func newOrderTableProbe(rows []OrderRow) *orderTableProbe {
	return &orderTableProbe{filter: ui.NewSignal(OrdersAll), rows: ui.NewSignalFunc(rows, nil), version: ui.NewSignal(0)}
}

func (p *orderTableProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	selected := ui.NewSignal("")
	return tradingTester(t, core.GreenUp, 1000, 400, func() {
		tradingBox(960, 320, func() {
			OrderTable(p.filter, selected, p.rows.Get, OrderTableOptions{Version: p.version.Get, OnAction: func(id string) { p.acted = id }}).
				Disabled(p.disabled).OnChange(func() { p.changes++ })
		})
	})
}

func TestOrderTableFilterProgressAndCancel(t *testing.T) {
	p := newOrderTableProbe(orderTableSample())
	tt := p.tester(t)
	if !tt.HasText("40 / 100") || !tt.HasText("Partly filled") || !tt.HasText("Market") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("Working"); err != nil {
		t.Fatal(err)
	}
	if p.filter.Peek() != OrdersWorking || p.changes != 1 || tt.HasText("AVE") || tt.HasText("OBLV") || !tt.HasText("DOLO") {
		t.Fatalf("working filter: %v %d %q", p.filter.Peek(), p.changes, tt.Texts())
	}
	if _, ok := tt.Find("Cancel AVE"); ok {
		t.Fatal("filled order offers cancel")
	}
	if err := tt.Click("Cancel DOLO"); err != nil {
		t.Fatal(err)
	}
	if p.acted != "o4" {
		t.Fatalf("acted %q", p.acted)
	}
	_ = tt.Click("Closed")
	if !tt.HasText("OBLV") || tt.HasText("MUJC") {
		t.Fatalf("closed filter: %q", tt.Texts())
	}
	p.filter.Set(OrdersFilled)
	tt.Frame()
	if !tt.HasText("AVE") || tt.HasText("OBLV") || p.changes != 2 {
		t.Fatalf("set from outside: %d %q", p.changes, tt.Texts())
	}
}

func TestOrderTableVersion(t *testing.T) {
	rows := orderTableSample()
	p := newOrderTableProbe(rows)
	tt := p.tester(t)
	rows[0].Status = OrderFilled
	p.version.Set(1)
	tt.Frame()
	_ = tt.Click("Working")
	if tt.HasText("MUJC") || !tt.HasText("DOLO") {
		t.Fatalf("version change ignored: %q", tt.Texts())
	}
}

func TestOrderTableDisabledAndBadFill(t *testing.T) {
	p := newOrderTableProbe(orderTableSample())
	p.disabled = true
	tt := p.tester(t)
	_ = tt.Click("Cancel DOLO")
	_ = tt.Click("Working")
	if p.acted != "" || p.filter.Peek() != OrdersAll {
		t.Fatal("disabled table acted")
	}
	marketsPanic(t, func() {
		OrderTable(ui.NewSignal(OrdersAll), ui.NewSignal(""), []OrderRow{{ID: "x", Quantity: 1, Filled: 2}}, OrderTableOptions{})
	})
}

func TestOrderTableSnapshot(t *testing.T) {
	filter, selected := ui.NewSignal(OrdersAll), ui.NewSignal("")
	snapshot(t, "order_table", 960, 300, func() {
		ui.Column().Style(s.Padding(16), s.Height(s.Length(280)), s.Width(s.Length(940))).Children(func() {
			OrderTable(filter, selected, orderTableSample(), OrderTableOptions{})
		})
	})
}

// 100,000 orders build only visible rows.
func TestOrderTableLargeData(t *testing.T) {
	rows := make([]OrderRow, 100_000)
	for i := range rows {
		rows[i] = OrderRow{ID: fmt.Sprint(i), Symbol: fmt.Sprintf("S%05d", i), Side: SideBuy, Price: 1, Quantity: 10, Status: OrderStatus(i % 5)}
	}
	p := newOrderTableProbe(rows)
	tt := p.tester(t)
	_ = tt.Click("Working")
	if !tt.HasText("S00001") || tt.HasText("S00002") {
		t.Fatalf("working rows %q", tt.Texts())
	}
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d texts", n)
	}
}
