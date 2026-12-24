package chart

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type brushHarness struct {
	value    *ui.Signal[[2]float64]
	disabled *ui.Signal[bool]
	changes  int
	root     ui.Element
}

func newBrush(lo, hi float64) *brushHarness {
	return &brushHarness{value: ui.NewSignal([2]float64{lo, hi}), disabled: ui.NewSignal(false)}
}

func (h *brushHarness) view() {
	core.Use(func() core.Settings { return core.Settings{Mode: core.Light} }, func() {
		ui.Column().Style(s.Padding(10), s.Width(420)).Children(func() {
			h.root = ChartBrush(h.value, ChartBrushOptions{Label: "Months", Min: 0, Max: 100, Step: 1}).
				Disabled(h.disabled).OnChange(func() { h.changes++ })
		})
	})
}

func TestChartBrushKeyboard(t *testing.T) {
	h := newBrush(20, 40)
	tt := ui.NewTester(h.view, 460, 200)
	tabTo(t, tt, "Months: 20 to 40")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if h.value.Peek() != [2]float64{22, 42} || h.changes != 2 {
		t.Fatalf("window moved to %v (%d)", h.value.Peek(), h.changes)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Range end 42") {
		t.Fatal("Tab did not reach the end handle")
	}
	tt.Key(0, ui.KeyPageUp)
	tt.Key(0, ui.KeyEnd)
	if h.value.Peek() != [2]float64{22, 100} {
		t.Fatalf("end handle: %v", h.value.Peek())
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnd) // the start cannot pass the end
	if h.value.Peek() != [2]float64{99, 100} || !tt.HasText("99 – 100") {
		t.Fatalf("start to End: %v %q", h.value.Peek(), tt.Texts())
	}
}

func TestChartBrushDrag(t *testing.T) {
	h := newBrush(20, 40)
	tt := ui.NewTester(h.view, 460, 200)
	tt.Frame() // Bounds reads the previous frame
	b := h.root.Bounds()
	x := func(v float32) float32 { return b.X + 400*v/100 }
	y := b.Y + 24
	tt.Press(ui.Point{X: x(30), Y: y}, 0) // inside the window
	tt.MoveTo(ui.Point{X: x(40), Y: y})
	tt.MoveTo(ui.Point{X: x(50), Y: y})
	tt.Release(ui.Point{X: x(50), Y: y})
	if h.value.Peek() != [2]float64{40, 60} {
		t.Fatalf("window drag: %v", h.value.Peek())
	}
	tt.Press(ui.Point{X: x(60), Y: y}, 0) // the end handle
	tt.MoveTo(ui.Point{X: x(70), Y: y})
	tt.MoveTo(ui.Point{X: x(75), Y: y})
	tt.Release(ui.Point{X: x(75), Y: y})
	if h.value.Peek() != [2]float64{40, 75} {
		t.Fatalf("end drag: %v", h.value.Peek())
	}
	tt.Press(ui.Point{X: x(85), Y: y}, 0) // outside: a new range
	tt.MoveTo(ui.Point{X: x(90), Y: y})
	tt.MoveTo(ui.Point{X: x(95), Y: y})
	tt.Release(ui.Point{X: x(95), Y: y})
	if h.value.Peek() != [2]float64{85, 95} {
		t.Fatalf("new range: %v", h.value.Peek())
	}
}

func TestChartBrushDisabledAndBad(t *testing.T) {
	h := newBrush(20, 40)
	h.disabled.Set(true)
	tt := ui.NewTester(h.view, 460, 200)
	tt.Frame() // Bounds reads the previous frame
	b := h.root.Bounds()
	tt.Press(ui.Point{X: b.X + 120, Y: b.Y + 24}, 0)
	tt.MoveTo(ui.Point{X: b.X + 200, Y: b.Y + 24})
	tt.Release(ui.Point{X: b.X + 200, Y: b.Y + 24})
	for range 3 {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
	}
	if h.value.Peek() != [2]float64{20, 40} || h.changes != 0 {
		t.Fatalf("disabled brush moved: %v", h.value.Peek())
	}
	for _, v := range [][2]float64{{50, 40}, {-1, 10}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v: no panic", v)
				}
			}()
			ui.NewTester(used(func() { ChartBrush(ui.NewSignal(v), ChartBrushOptions{Label: "x", Max: 100}) }), 300, 100)
		}()
	}
}

func TestChartBrushOutsideSet(t *testing.T) {
	h := newBrush(20, 40)
	tt := ui.NewTester(h.view, 460, 200)
	h.value.Set([2]float64{60, 80})
	tt.Frame()
	if !tt.HasText("60 – 80") || h.changes != 0 {
		t.Fatalf("outside set: %d %q", h.changes, tt.Texts())
	}
	if _, ok := tt.Find("Range end 80"); !ok {
		t.Fatal("end handle kept its old name")
	}
}

func TestChartBrushSnapshot(t *testing.T) {
	vals := make([]float64, 60)
	for i := range vals {
		vals[i] = float64((i*7)%13) + float64(i)/6
	}
	snapshot(t, "chart_brush", 460, 110, func() {
		v := ui.NewSignal([2]float64{18, 42})
		ui.Column().Style(s.Padding(16)).Children(func() {
			ChartBrush(v, ChartBrushOptions{Label: "Months", Min: 0, Max: 59, Step: 1, Values: vals, Format: func(f float64) string { return fmt.Sprintf("week %.0f", f) }})
		})
	})
}

func TestChartBrushWindowDragPreservesSpanAtEdges(t *testing.T) {
	h := newBrush(20, 60)
	tt := ui.NewTester(h.view, 460, 200)
	tt.Frame() // Bounds reads the previous frame
	b := h.root.Bounds()
	tt.Press(ui.Point{X: b.X + 160, Y: b.Y + 24}, 0)
	tt.MoveTo(ui.Point{X: b.X + 380, Y: b.Y + 24})
	tt.Release(ui.Point{X: b.X + 380, Y: b.Y + 24})
	if h.value.Peek() != [2]float64{60, 100} {
		t.Fatalf("right edge shrank window: %v", h.value.Peek())
	}
	tt.Press(ui.Point{X: b.X + 320, Y: b.Y + 24}, 0)
	tt.MoveTo(ui.Point{X: b.X - 50, Y: b.Y + 24})
	tt.Release(ui.Point{X: b.X - 50, Y: b.Y + 24})
	if h.value.Peek() != [2]float64{0, 40} {
		t.Fatalf("left edge shrank window: %v", h.value.Peek())
	}
}

func TestChartBrushInvalidMetrics(t *testing.T) {
	for _, o := range []ChartBrushOptions{
		{Label: "Range", Max: 100, Step: math.Inf(1)},
		{Label: "Range", Max: math.Inf(1)},
		{Label: "Range", Max: 100, Height: 10},
	} {
		charts2MustPanic(t, func() { ChartBrush(ui.NewSignal([2]float64{20, 40}), o) })
	}
}

func TestChartBrushNarrowRangeHitAndAnnouncement(t *testing.T) {
	h := newBrush(40, 41)
	tt := ui.NewTester(h.view, 460, 200)
	b, ok := tt.Find("Months: 40 to 41")
	if !ok || b.W < 28 || b.H < 28 {
		t.Fatalf("window hit area %v", b)
	}
	tabTo(t, tt, "Months: 40 to 41")
	tt.Key(0, ui.KeyRight)
	if said := tt.Announcements(); len(said) == 0 || said[len(said)-1] != "Months: 41 to 42" {
		t.Fatalf("window announcement %q", said)
	}
}
