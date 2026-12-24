package chart

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var scatterGroups = []ScatterGroup{
	{Name: "Monks", Points: []ScatterPoint{{1, 2, 4}, {3, 5, 9}, {6, 4, 1}}},
	{Name: "Nuns", Points: []ScatterPoint{{2, 7, 16}, {8, 9, 2}}},
}

func TestScatterChartKeyboardSelect(t *testing.T) {
	sel := ui.NewSignalFunc([]ScatterKey(nil), nil)
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ScatterChart(sel, scatterGroups, ScatterChartOptions{Frame: ChartFrame{Label: "Choir", OnPoint: on}, Bubbles: true}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Choir")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if fmt.Sprint(sel.Peek()) != "[{0 1}]" || values != 1 {
		t.Fatalf("Space selected %v (%d events)", sel.Peek(), values)
	}
	if got := chartReadout(tt); got != "Monks · x 3 · y 5 · size 9 · selected" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	if len(sel.Peek()) != 0 || values != 2 {
		t.Fatalf("Enter did not unselect: %v", sel.Peek())
	}
	sel.Set([]ScatterKey{{0, 1}})
	tt.Frame()
	if got := chartReadout(tt); got != "Monks · x 3 · y 5 · size 9 · selected" || values != 2 {
		t.Fatalf("set from outside %q (%d events)", got, values)
	}
}

func TestScatterChartBoxSelect(t *testing.T) {
	sel := ui.NewSignalFunc([]ScatterKey(nil), nil)
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ScatterChart(sel, scatterGroups, ScatterChartOptions{Frame: ChartFrame{Label: "Choir", OnPoint: on}}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	top := b.Y + 38
	// Nice domains: x 0..10 over 52..W-12; y 0..10 over top+8..top+214.
	x := func(v float32) float32 { return b.X + 52 + (b.W-64)*v/10 }
	y := func(v float32) float32 { return top + 8 + 206*(1-v/10) }
	tt.Press(ui.Point{X: x(0.5), Y: y(6)}, 0)
	tt.MoveTo(ui.Point{X: x(4), Y: y(4)})
	tt.MoveTo(ui.Point{X: x(6.5), Y: y(1.5)})
	tt.Release(ui.Point{X: x(6.5), Y: y(1.5)})
	if fmt.Sprint(sel.Peek()) != "[{0 0} {0 1} {0 2}]" || values != 1 {
		t.Fatalf("box chose %v (%d events)", sel.Peek(), values)
	}
	// A drag that starts on a dot keeps the box's marks: its click toggles nothing.
	tt.Press(ui.Point{X: x(6.1), Y: y(3.5)}, 0)
	tt.MoveTo(ui.Point{X: x(4), Y: y(4)})
	tt.Release(ui.Point{X: x(2.5), Y: y(5.5)})
	if fmt.Sprint(sel.Peek()) != "[{0 1} {0 2}]" || values != 2 {
		t.Fatalf("drag from a dot %v (%d events)", sel.Peek(), values)
	}
	snaptest.Clean(t, tt)
}

func TestScatterChartBad(t *testing.T) {
	marketsPanic(t, func() {
		ScatterChart(ui.NewSignalFunc([]ScatterKey(nil), nil), []ScatterGroup{{Name: "a", Points: []ScatterPoint{{1, 1, -1}}}}, ScatterChartOptions{Frame: ChartFrame{Label: "x"}})
	})
	marketsPanic(t, func() { ScatterChart(nil, scatterGroups, ScatterChartOptions{Frame: ChartFrame{Label: "x"}}) })
}

func TestScatterChartSnapshot(t *testing.T) {
	snapshot(t, "scatter_chart", 520, 340, func() {
		sel := ui.NewSignalFunc([]ScatterKey{{1, 0}}, nil)
		ui.Column().Style(s.Padding(16)).Children(func() {
			ScatterChart(sel, scatterGroups, ScatterChartOptions{Frame: ChartFrame{Label: "Choir"}, Bubbles: true})
		})
	})
}
