package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMarginIndicatorStates(t *testing.T) {
	ratio := ui.NewSignal(0.42)
	tt := chatTester(t, 400, 160, func() {
		ui.Box().Style(s.Width(300)).Children(func() { MarginIndicator(ratio, MarginIndicatorOptions{}) })
	})
	for _, tc := range []struct {
		ratio float64
		want  string
	}{{0.42, "Safe"}, {0.8, "Margin call"}, {1.2, "Liquidation"}} {
		ratio.Set(tc.ratio)
		tt.Frame()
		if !tt.HasText(tc.want) {
			t.Fatalf("%v: %q", tc.ratio, tt.Texts())
		}
	}
	if !tt.HasText("Warning line 80.0%") || !tt.HasText("Liquidation line 100.0%") || !tt.HasText("120.0%") {
		t.Fatalf("lines: %q", tt.Texts())
	}
	marketsPanic(t, func() { MarginIndicator(1.0, MarginIndicatorOptions{Warning: 2, Liquidation: 1}) })
}

func TestMarginIndicatorSnapshot(t *testing.T) {
	snapshot(t, "margin_indicator", 340, 120, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { MarginIndicator(0.86, MarginIndicatorOptions{}) })
	})
}
