package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var funnelStages = []ChartSlice{{"Visitors", 1000}, {"Novices", 400}, {"Vows", 100}, {"Abbots", 0}}

func TestFunnelChartReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return FunnelChart(funnelStages, FunnelChartOptions{Frame: ChartFrame{Label: "Order", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Order")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Novices · 400 · 40.0% of the stage before · 40.0% of the first" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	b := h.box(tt)
	tt.MoveTo(ui.Point{X: b.X + b.W/3, Y: b.Y + 4 + 232*0.6}) // third stage band
	if got := chartReadout(tt); got != "Vows · 100 · 25.0% of the stage before · 10.0% of the first" {
		t.Fatalf("hover %q", got)
	}
}

func TestFunnelChartBadAndEmpty(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return FunnelChart([]ChartSlice{{"a", 0}}, FunnelChartOptions{Frame: ChartFrame{Label: "Order", OnPoint: on}})
	}}
	if tt := ui.NewTester(h.view, 520, 420); !tt.HasText("No data") {
		t.Fatal("all-zero funnel is not empty")
	}
	marketsPanic(t, func() {
		FunnelChart([]ChartSlice{{"a", -1}}, FunnelChartOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestFunnelChartSnapshot(t *testing.T) {
	snapshot(t, "funnel_chart", 520, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			FunnelChart(funnelStages[:3], FunnelChartOptions{Frame: ChartFrame{Label: "Order", Height: 220}})
		})
	})
}
