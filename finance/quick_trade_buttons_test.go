package finance

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// finOpen shows view from the top start; what MyGo reports of it fails t.
func finOpen(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(view)
	})
}

type quickTradeProbe struct {
	qty     *ui.Signal[float64]
	opts    QuickTradeButtonsOptions
	off     *ui.Signal[bool]
	trades  []OrderSide
	sizes   []float64
	changed int
}

func quickTradeOpen(t *testing.T, qty float64, opts QuickTradeButtonsOptions) (*quickTradeProbe, *ui.Tester) {
	t.Helper()
	p := &quickTradeProbe{qty: ui.NewSignal(qty), opts: opts, off: ui.NewSignal(false)}
	tt := finOpen(t, 520, 400, func() {
		ui.Box().Style(s.Width(400)).Children(func() {
			QuickTradeButtons(p.qty, func(side OrderSide, q float64) {
				p.trades, p.sizes = append(p.trades, side), append(p.sizes, q)
			}, p.opts).Disabled(p.off).OnChange(func() { p.changed++ })
		})
	})
	return p, tt
}

func TestQuickTradeButtonsPresetsAndTrade(t *testing.T) {
	p, tt := quickTradeOpen(t, 0, QuickTradeButtonsOptions{Symbol: "MUJC"})
	if p.qty.Peek() != 1 {
		t.Fatalf("default preset %v", p.qty.Peek())
	}
	if err := tt.Click("10"); err != nil {
		t.Fatal(err)
	}
	if p.qty.Peek() != 10 || p.changed != 1 {
		t.Fatalf("quantity %v changes %d", p.qty.Peek(), p.changed)
	}
	if err := tt.Click("Sell 10"); err != nil {
		t.Fatal(err)
	}
	if len(p.trades) != 1 || p.trades[0] != SideSell || p.sizes[0] != 10 {
		t.Fatalf("trades %v %v", p.trades, p.sizes)
	}
	p.qty.Set(100)
	tt.Frame()
	if !tt.HasText("Buy 100") || p.changed != 1 {
		t.Fatalf("outside set: %q, changes %d", tt.Texts(), p.changed)
	}
}

func TestQuickTradeButtonsConfirmFocusesCancel(t *testing.T) {
	p, tt := quickTradeOpen(t, 100, QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: true})
	_ = tt.Click("Buy 100")
	if len(p.trades) != 0 || !tt.HasText("Buy 100 MUJC?") || !tt.Focused("Cancel") {
		t.Fatalf("confirm: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if len(p.trades) != 0 || tt.HasText("Buy 100 MUJC?") {
		t.Fatal("Enter traded instead of canceling")
	}
	_ = tt.Click("Buy 100")
	if err := tt.Click("Buy"); err != nil {
		t.Fatal(err)
	}
	if len(p.trades) != 1 || p.trades[0] != SideBuy || p.sizes[0] != 100 {
		t.Fatalf("trades %v", p.trades)
	}
}

func TestQuickTradeButtonsDisabledAndBadQuantity(t *testing.T) {
	p, tt := quickTradeOpen(t, 0, QuickTradeButtonsOptions{Symbol: "MUJC"})
	p.off.Set(true)
	tt.Frame()
	_ = tt.Click("Buy 1")
	_ = tt.Click("10")
	if len(p.trades) != 0 || p.qty.Peek() != 1 {
		t.Fatal("disabled buttons acted")
	}
	marketsPanic(t, func() {
		QuickTradeButtons(ui.NewSignal(7.0), func(OrderSide, float64) {}, QuickTradeButtonsOptions{Symbol: "MUJC"})
	})
}

func TestQuickTradeButtonsSnapshot(t *testing.T) {
	qty := ui.NewSignal(10.0)
	snapshot(t, "quick_trade_buttons", 380, 130, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			QuickTradeButtons(qty, func(OrderSide, float64) {}, QuickTradeButtonsOptions{Symbol: "MUJC"})
		})
	})
}
