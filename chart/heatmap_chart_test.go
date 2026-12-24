package chart

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var heatRows = []string{"Mon", "Tue", "Wed"}
var heatCols = []string{"Matins", "Lauds", "Vespers", "Compline"}

func heatValues() [][]float64 {
	return [][]float64{{1, 4, 9, 2}, {3, math.NaN(), 7, 5}, {8, 6, 0, 3}}
}

func TestHeatmapChartKeyboard2D(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return HeatmapChart(heatRows, heatCols, heatValues(), HeatmapChartOptions{Frame: ChartFrame{Label: "Hours", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Hours")
	tt.Key(0, ui.KeyRight) // enters at the first cell
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if got := chartReadout(tt); got != "Tue · Lauds · no value" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Wed · Compline · 3" {
		t.Fatalf("End %q", got)
	}
}

func TestHeatmapChartHover(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return HeatmapChart(heatRows, heatCols, heatValues(), HeatmapChartOptions{Frame: ChartFrame{Label: "Hours", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	plotW := b.W - 72 - 64
	tt.MoveTo(ui.Point{X: b.X + 72 + plotW*0.6, Y: b.Y + 4 + 212*0.2}) // third column, first row
	if got := chartReadout(tt); got != "Mon · Vespers · 9" {
		t.Fatalf("hover %q", got)
	}
}

func TestHeatmapChartBad(t *testing.T) {
	marketsPanic(t, func() {
		HeatmapChart(heatRows[:1], heatCols, [][]float64{{1}}, HeatmapChartOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestHeatmapChartSnapshot(t *testing.T) {
	snapshot(t, "heatmap_chart", 520, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			HeatmapChart(heatRows, heatCols, heatValues(), HeatmapChartOptions{Frame: ChartFrame{Label: "Hours", Height: 220}})
		})
	})
}

func TestHeatmapChartFollowsValues(t *testing.T) {
	values := ui.NewSignalFunc(heatValues(), nil)
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return HeatmapChart(heatRows, heatCols, values, HeatmapChartOptions{Frame: ChartFrame{Label: "Hours", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Hours")
	tt.Key(0, ui.KeyRight)
	next := heatValues()
	next[0][0] = 7
	values.Set(next)
	tt.Frame()
	if got := chartReadout(tt); got != "Mon · Matins · 7" {
		t.Fatalf("readout %q", got)
	}
}
