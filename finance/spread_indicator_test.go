package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSpreadIndicatorValueAndThreshold(t *testing.T) {
	ask := ui.NewSignal(100.05)
	tt := finOpen(t, 400, 100, func() { SpreadIndicator(99.95, ask, SpreadIndicatorOptions{WarnPercent: 0.5}) })
	if !tt.HasText("0.10 (0.100%)") || tt.HasText("Wide spread") {
		t.Fatalf("narrow: %q", tt.Texts())
	}
	ask.Set(101)
	tt.Frame()
	if !tt.HasText("Wide spread") {
		t.Fatalf("wide: %q", tt.Texts())
	}
	ask.Set(99)
	tt.Frame()
	if !tt.HasText("Crossed market") {
		t.Fatalf("crossed: %q", tt.Texts())
	}
	marketsPanic(t, func() { SpreadIndicator(1.0, 2.0, SpreadIndicatorOptions{WarnPercent: -1}) })
}

func TestSpreadIndicatorSnapshot(t *testing.T) {
	snapshot(t, "spread_indicator", 380, 100, func() {
		ui.Column().Style(s.Padding(20), s.Gap(10)).Children(func() {
			SpreadIndicator(99.95, 100.05, SpreadIndicatorOptions{WarnPercent: 0.5})
			SpreadIndicator(99.0, 101.0, SpreadIndicatorOptions{WarnPercent: 0.5})
		})
	})
}
