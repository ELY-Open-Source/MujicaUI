package chart

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestViolinPlotReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ViolinPlot(append(densityGroups(), boxGroups[0]), ViolinPlotOptions{Frame: ChartFrame{Label: "Hymns", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Hymns")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Choir · median 5.5 · quartiles 3.25–7.75 · 10 values" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	b := h.box(tt)
	tt.MoveTo(ui.Point{X: b.X + 52 + (b.W-64)/6, Y: b.Y + 120})
	if h.point() != 0 {
		t.Fatalf("hover %d", h.point())
	}
}

func TestViolinPlotBad(t *testing.T) {
	marketsPanic(t, func() {
		ViolinPlot([]BoxGroup{{Values: []float64{1}}}, ViolinPlotOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestViolinPlotSnapshot(t *testing.T) {
	snapshot(t, "violin_plot", 520, 320, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ViolinPlot(densityGroups(), ViolinPlotOptions{Frame: ChartFrame{Label: "Hymns"}})
		})
	})
}

func TestViolinPlotFiniteBandwidthAndFlatShape(t *testing.T) {
	marketsPanic(t, func() {
		ViolinPlot([]BoxGroup{{Name: "Flat", Values: []float64{4, 4}}}, ViolinPlotOptions{Frame: ChartFrame{Label: "Flat"}, Bandwidth: func() float64 { return math.NaN() }})
	})
}

func TestViolinPlotLargeDataAndDisabled(t *testing.T) {
	values := make([]float64, 100_000)
	for i := range values {
		values[i] = float64(i % 100)
	}
	groups := []BoxGroup{{Name: "Sample", Values: values}}
	disabled := ui.NewSignal(false)
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ui.Column().Disabled(disabled.Get).Children(func() {
			ViolinPlot(groups, ViolinPlotOptions{Frame: ChartFrame{Label: "Large violin", OnPoint: on}})
		})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Large violin")
	tt.Key(0, ui.KeyRight)
	if chartReadout(tt) != "Sample · median 49.5 · quartiles 24.75–74.25 · 100000 values" {
		t.Fatalf("large readout %q", chartReadout(tt))
	}
	if got := violinShapes(groups, 0); len(got) != 1 || len(got[0].ys) != violinPoints || len(got[0].dens) != violinPoints {
		t.Fatalf("built %d violins", len(got))
	}
	disabled.Set(true)
	tt.Frame()
	if h.point() != -1 {
		t.Fatalf("disabled violin %d", h.point())
	}
}
