package chat

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func tokens(n int) func() int { return func() int { return n } }

func TestCostEstimatorTable(t *testing.T) {
	in := ui.NewSignal(0)
	tt := open(t, 420, 260, func() {
		CostEstimator(CostEstimatorOptions{InputTokens: in.Get, OutputTokens: tokens(3400), InputPrice: 3, OutputPrice: 15})
	})
	in.Set(12000)
	tt.Frame()
	for _, s := range []string{"12000", "3400", "15400", "$0.0360", "$0.0510", "$0.0870", "input $3, output $15"} {
		if !tt.HasText(s) {
			t.Errorf("%q missing from %q", s, tt.Texts())
		}
	}
	tt = open(t, 420, 260, func() {
		CostEstimator(CostEstimatorOptions{InputTokens: tokens(1e6), InputPrice: 2.5, Currency: "¥", Digits: 2})
	})
	if !tt.HasText("¥2.50") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestEstimateCost(t *testing.T) {
	got := EstimateCost(1_000_000, 500_000, 3, 15)
	if got.Input != 3 || got.Output != 7.5 || got.Total != 10.5 {
		t.Fatalf("estimate %+v", got)
	}
	if z := EstimateCost(0, 0, 3, 15); z.Total != 0 {
		t.Fatalf("zero tokens cost %v", z.Total)
	}
}

func TestCostEstimatorRejectsBadInput(t *testing.T) {
	for _, opts := range []CostEstimatorOptions{{InputTokens: tokens(-1)}, {InputPrice: -1}, {OutputPrice: math.NaN()}, {Digits: -1}} {
		mustPanic(t, "mujica: CostEstimator", func() { render(func() { CostEstimator(opts) }) })
	}
}

func TestCostEstimatorSnapshot(t *testing.T) {
	snapshot(t, "cost_estimator", 420, 200, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			CostEstimator(CostEstimatorOptions{InputTokens: tokens(12000), OutputTokens: tokens(3400), InputPrice: 3, OutputPrice: 15})
		})
	})
}
