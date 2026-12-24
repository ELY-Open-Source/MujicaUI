package chart

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

var pieSlices = []ChartSlice{{"Wax", 50}, {"Oil", 30}, {"Myrrh", 12}, {"Salt", 4}, {"Ash", 4}}

func TestPieMerge(t *testing.T) {
	got := PieMerge(pieSlices, 20, "Other")
	if fmt.Sprint(got) != "[{Wax 50} {Oil 30} {Myrrh 12} {Other 8}]" {
		t.Fatalf("merge 20°: %v", got)
	}
	if got := PieMerge(pieSlices[:4], 20, "Other"); len(got) != 4 {
		t.Fatalf("a single narrow slice merged: %v", got)
	}
}

func TestPieChartReadoutAndHover(t *testing.T) {
	minAngle := func() float64 { return 20 }
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return PieChart(pieSlices, PieChartOptions{Frame: ChartFrame{Label: "Stores", OnPoint: on}, Donut: true, MinAngle: minAngle})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	if !tt.HasText("Other") {
		t.Fatalf("legend lacks Other: %q", tt.Texts())
	}
	tabTo(t, tt, "Stores")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Other · 8 · 8.0%" {
		t.Fatalf("readout %q", got)
	}
	b := h.box(tt)
	plotTop := b.Y + 38 // below the one-line legend
	cy := plotTop + 120
	tt.MoveTo(ui.Point{X: b.X + b.W/2 + 60, Y: cy - 40}) // upper right: the first slice
	if got := chartReadout(tt); got != "Wax · 50 · 50.0%" {
		t.Fatalf("hover %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: cy}) // the hole
	if h.point() != -1 {
		t.Fatalf("hole picked %d", h.point())
	}
}

func TestPieChartBad(t *testing.T) {
	for _, s := range [][]ChartSlice{{{"a", -1}}, {{"", 1}}} {
		marketsPanic(t, func() { PieChart(s, PieChartOptions{Frame: ChartFrame{Label: "x"}}) })
	}
	tt := ui.NewTester(func() {
		core.Use(nil, func() { PieChart([]ChartSlice{{"a", 0}}, PieChartOptions{Frame: ChartFrame{Label: "x"}}) })
	}, 300, 300)
	if !tt.HasText("No data") {
		t.Fatal("zero total is not empty")
	}
}

func TestPieChartFollowsSlices(t *testing.T) {
	slices := ui.NewSignalFunc([]ChartSlice{{"Wax", 1}}, nil)
	tt := ui.NewTester(func() {
		core.Use(nil, func() { PieChart(slices, PieChartOptions{Frame: ChartFrame{Label: "x"}}) })
	}, 520, 420)
	slices.Set([]ChartSlice{{"Wax", 1}, {"Salt", 3}})
	tt.Frame()
	tabTo(t, tt, "x")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Salt · 3 · 75.0%" {
		t.Fatalf("readout %q", got)
	}
	snaptest.Clean(t, tt)
}

func TestPieChartSnapshot(t *testing.T) {
	snapshot(t, "pie_chart", 640, 360, func() {
		ui.Row().Style(style.Padding(16), style.Gap(16)).Children(func() {
			ui.Column().Style(style.Width(296)).Children(func() {
				PieChart(pieSlices, PieChartOptions{Frame: ChartFrame{Label: "Pie", Height: 220}})
			})
			ui.Column().Style(style.Width(296)).Children(func() {
				PieChart(pieSlices, PieChartOptions{Frame: ChartFrame{Label: "Donut", Height: 220}, Donut: true, MinAngle: func() float64 { return 20 }})
			})
		})
	})
}
