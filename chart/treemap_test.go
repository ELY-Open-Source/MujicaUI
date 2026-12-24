package chart

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func chartTree() ChartNode {
	return ChartNode{Name: "Abbey", Children: []ChartNode{
		{Name: "Library", Children: []ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}}},
		{Name: "Kitchen", Value: 25},
		{Name: "Garden", Children: []ChartNode{{Name: "Herbs", Value: 12}, {Name: "Vines", Value: 8}}},
		{Name: "Cell of a very long-winded brother", Value: 3},
	}}
}

func TestSquarifyFills(t *testing.T) {
	rects := squarify([]float64{6, 6, 4, 3, 2, 2, 1}, ui.Rect{W: 600, H: 400})
	area := float32(0)
	for _, r := range rects {
		area += r.W * r.H
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("empty tile %v", r)
		}
	}
	if area < 600*400-1 || area > 600*400+1 {
		t.Fatalf("tiles cover %v of %v", area, 600*400)
	}
}

func chartPathSignal(path ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(path, nil)
}

func TestTreemapDrillAndBack(t *testing.T) {
	path := chartPathSignal()
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return Treemap(path, chartTree, TreemapOptions{Frame: ChartFrame{Label: "Rooms"}}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 560, 440)
	tabTo(t, tt, "Rooms")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Library · 40 · 45.5% · Enter opens" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	if fmt.Sprint(path.Peek()) != "[Library]" || values != 1 || !tt.HasText("Library") {
		t.Fatalf("drill path %v events %d", path.Peek(), values)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter) // a leaf stays
	if fmt.Sprint(path.Peek()) != "[Library]" || values != 1 {
		t.Fatalf("leaf drilled: %v", path.Peek())
	}
	tt.Key(0, ui.KeyBackspace)
	if len(path.Peek()) != 0 || values != 2 {
		t.Fatalf("Backspace kept %v", path.Peek())
	}
	path.Set([]string{"Garden"})
	tt.Frame()
	if !tt.HasText("Garden") || values != 2 {
		t.Fatalf("set from outside: %q (%d)", tt.Texts(), values)
	}
	tabTo(t, tt, "Rooms")
	tt.Key(0, ui.KeyHome)
	if got := chartReadout(tt); got != "Herbs · 12 · 60.0%" {
		t.Fatalf("set from outside readout %q", got)
	}
	if err := tt.Click("Back"); err != nil || len(path.Peek()) != 0 || values != 3 {
		t.Fatalf("Back: %v %v (%d)", err, path.Peek(), values)
	}
	snaptest.Clean(t, tt)
}

func TestTreemapBadPath(t *testing.T) {
	marketsPanic(t, func() {
		Treemap(chartPathSignal("Nowhere"), chartTree, TreemapOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestTreemapSnapshot(t *testing.T) {
	snapshot(t, "treemap", 560, 340, func() {
		path := chartPathSignal()
		ui.Column().Style(style.Padding(16)).Children(func() {
			Treemap(path, chartTree, TreemapOptions{Frame: ChartFrame{Label: "Rooms"}})
		})
	})
}
