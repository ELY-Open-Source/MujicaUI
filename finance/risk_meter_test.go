package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRiskMeterLevelsAndText(t *testing.T) {
	level := ui.NewSignal(4)
	tt := finOpen(t, 400, 160, func() { RiskMeter(level.Get, RiskMeterOptions{}) })
	if !tt.HasText("Moderately high") || !tt.HasText("4 / 5") {
		t.Fatalf("default: %q", tt.Texts())
	}
	level.Set(1)
	tt.Frame()
	if !tt.HasText("1 / 5") {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
	levels := []RiskLevel{{Label: "Conservative", Description: "Capital first."}, {Label: "Balanced"}, {Label: "Aggressive", Description: "Losses can exceed half."}}
	tt = finOpen(t, 400, 160, func() { RiskMeter(func() int { return 3 }, RiskMeterOptions{Levels: levels}) })
	if !tt.HasText("Aggressive") || !tt.HasText("Losses can exceed half.") || !tt.HasText("3 / 3") {
		t.Fatalf("custom: %q", tt.Texts())
	}
	marketsPanic(t, func() { RiskMeter(func() int { return 0 }, RiskMeterOptions{}) })
}

func TestRiskMeterSnapshot(t *testing.T) {
	snapshot(t, "risk_meter", 320, 110, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			RiskMeter(func() int { return 4 }, RiskMeterOptions{Levels: []RiskLevel{{Label: "Low"}, {Label: "Medium"}, {Label: "Elevated"}, {Label: "High", Description: "Suited to experienced traders."}, {Label: "Extreme"}}})
		})
	})
}
