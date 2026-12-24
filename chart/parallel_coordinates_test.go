package chart

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var pcAxes = []string{"Age", "Hymns", "Vigils"}
var pcRows = [][]float64{{20, 3, 9}, {35, 8, 2}, {50, 5, 5}, {65, 1, math.NaN()}}
var pcNames = []string{"Agnès", "Clare", "Hild", "Bede"}

func pcFilters(m map[string][2]float64) *ui.Signal[map[string][2]float64] {
	return ui.NewSignalFunc(m, nil)
}

func TestParallelCoordinatesReadoutAndBrush(t *testing.T) {
	filters := pcFilters(map[string][2]float64{})
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ParallelCoordinates(filters, pcAxes, pcRows, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "Monks"}, Names: func() []string { return pcNames }}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Monks")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Bede · Age 65 · Hymns 1 · Vigils no value" {
		t.Fatalf("readout %q", got)
	}
	b := h.box(tt)
	plot := ui.Rect{X: b.X + 36, Y: b.Y + 24, W: b.W - 72, H: 240 - 32}
	// Age runs 20..80 on the first axis: brush 30..55.
	y := func(v float32) float32 { return plot.Y + plot.H*(1-(v-20)/60) }
	tt.Press(ui.Point{X: plot.X, Y: y(55)}, 0)
	tt.MoveTo(ui.Point{X: plot.X, Y: y(40)})
	tt.MoveTo(ui.Point{X: plot.X, Y: y(30)})
	tt.Release(ui.Point{X: plot.X, Y: y(30)})
	f, ok := filters.Peek()["Age"]
	if !ok || math.Abs(f[0]-30) > 0.5 || math.Abs(f[1]-55) > 0.5 || values != 1 {
		t.Fatalf("brush %v %v (%d)", f, ok, values)
	}
	tt.Key(0, ui.KeyHome)
	if got := chartReadout(tt); got != "Agnès · Age 20 · Hymns 3 · Vigils 9 · filtered out" {
		t.Fatalf("filtered readout %q", got)
	}
	tt.Press(ui.Point{X: plot.X, Y: y(45)}, 0) // a click on the axis clears it
	tt.Release(ui.Point{X: plot.X, Y: y(45)})
	if _, ok := filters.Peek()["Age"]; ok || values != 2 {
		t.Fatal("click did not clear the brush")
	}
	filters.Set(map[string][2]float64{"Age": {60, 80}})
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if got := chartReadout(tt); got != "Agnès · Age 20 · Hymns 3 · Vigils 9 · filtered out" || values != 2 {
		t.Fatalf("set from outside %q (%d)", got, values)
	}
	snaptest.Clean(t, tt)
}

func TestParallelCoordinatesHoverAndBad(t *testing.T) {
	filters := pcFilters(map[string][2]float64{})
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ParallelCoordinates(filters, pcAxes, pcRows, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "Monks", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	plot := ui.Rect{X: b.X + 36, Y: b.Y + 24, W: b.W - 72, H: 240 - 32}
	// Row 2 crosses this point between the first axes.
	tt.MoveTo(ui.Point{X: plot.X + plot.W/8, Y: plot.Y + plot.H*(1-0.53125)})
	if h.point() != 2 {
		t.Fatalf("hover picked %d", h.point())
	}
	marketsPanic(t, func() {
		ParallelCoordinates(filters, pcAxes, [][]float64{{1}}, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestParallelCoordinatesSnapshot(t *testing.T) {
	snapshot(t, "parallel_coordinates", 520, 320, func() {
		filters := pcFilters(map[string][2]float64{"Hymns": {2, 9}})
		ui.Column().Style(style.Padding(16)).Children(func() {
			ParallelCoordinates(filters, pcAxes, pcRows, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "Monks"}, Names: func() []string { return pcNames }})
		})
	})
}

func TestParallelCoordinatesKeyboardBrushAndDisabled(t *testing.T) {
	filters := pcFilters(map[string][2]float64{})
	var off *ui.Signal[bool]
	h := &chartHarness{build: func(on func(int)) ui.Element {
		off = ui.NewSignal(false)
		return ParallelCoordinates(filters, pcAxes, pcRows, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "Monks"}}).Disabled(off)
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Monks")
	tt.Key(ui.Alt, ui.KeyUp)
	f, ok := filters.Peek()["Age"]
	if !ok || math.Abs(f[0]-20.6) > 1e-9 || f[1] != 80 {
		t.Fatalf("keyboard brush %v", filters.Peek())
	}
	off.Set(true)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyUp)
	if filters.Peek()["Age"] != f {
		t.Fatal("disabled keyboard brush")
	}
	off.Set(false)
	tt.Frame()
	tabTo(t, tt, "Monks")
	tt.Key(ui.Alt, ui.KeyDelete)
	if len(filters.Peek()) != 0 {
		t.Fatalf("clear brush %v", filters.Peek())
	}
}

func TestParallelCoordinatesLargeDataBounded(t *testing.T) {
	rows := make([][]float64, 100_000)
	for i := range rows {
		rows[i] = []float64{float64(i % 70), float64(i % 11), float64(i % 17)}
	}
	filters := pcFilters(map[string][2]float64{})
	var shown *[]int
	h := &chartHarness{build: func(on func(int)) ui.Element {
		el, visible := parallelCoordinates(filters, pcAxes, rows, ParallelCoordinatesOptions{Frame: ChartFrame{Label: "Large parallel", OnPoint: on}})
		shown = visible
		return el
	}}
	tt := ui.NewTester(h.view, 520, 420)
	if len(*shown) == 0 || len(*shown) > 480 {
		t.Fatalf("built %d rows", len(*shown))
	}
	tabTo(t, tt, "Large parallel")
	tt.Key(0, ui.KeyEnd)
	if h.point() != 99_999 || len(*shown) > 481 {
		t.Fatalf("last row %d, built %d", h.point(), len(*shown))
	}
}
