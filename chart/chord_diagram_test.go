package chart

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var chordNames = []string{"Nave", "Choir", "Crypt", "Cloister"}
var chordMatrix = [][]float64{{0, 5, 2, 3}, {4, 0, 1, 0}, {1, 2, 0, 6}, {2, 0, 3, 0}}

func TestChordPlace(t *testing.T) {
	l := chordPlace(chordMatrix)
	if l.total != 29 || len(l.pairs) != 5 {
		t.Fatalf("total %v pairs %v", l.total, l.pairs)
	}
	span := 2*math.Pi - 4*chordGap
	if got := l.arcs[0][1] - l.arcs[0][0]; math.Abs(got-span*10/29) > 1e-9 {
		t.Fatalf("Nave arc %v", got)
	}
	if l.sub[0][1][1]-l.sub[0][1][0] <= 0 || l.sub[1][3][1] != l.sub[1][3][0] {
		t.Fatal("sub-arcs not sized by the matrix")
	}
}

func TestChordDiagramReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return ChordDiagram(chordNames, chordMatrix, ChordDiagramOptions{Frame: ChartFrame{Label: "Paths", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Paths")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Nave · out 10 · in 7" {
		t.Fatalf("group %q", got)
	}
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Crypt → Cloister 6 · Cloister → Crypt 3" {
		t.Fatalf("chord %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	b := h.box(tt)
	cx, cy, rad := b.X+b.W/2, b.Y+120, float32(240)/2-30
	tt.MoveTo(ui.Point{X: cx + (rad+6)*0.5, Y: cy - (rad+6)*0.866}) // 30°: inside the first arc
	if h.point() != 0 {
		t.Fatalf("hover %d", h.point())
	}
	snaptest.Clean(t, tt)
}

func TestChordDiagramBad(t *testing.T) {
	ran := 0
	for name, m := range map[string][][]float64{"ragged": {{1, 2}, {1}}, "negative": {{0, -1}, {1, 0}}} {
		t.Run(name, func(t *testing.T) {
			marketsPanic(t, func() {
				ChordDiagram([]string{"a", "b"}, m, ChordDiagramOptions{Frame: ChartFrame{Label: "x"}})
			})
		})
		ran++
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestChordDiagramSnapshot(t *testing.T) {
	snapshot(t, "chord_diagram", 520, 340, func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
			ChordDiagram(chordNames, chordMatrix, ChordDiagramOptions{Frame: ChartFrame{Label: "Paths"}})
		})
	})
}

func TestChordPlaceSelfRelation(t *testing.T) {
	l := chordPlace([][]float64{{3}})
	if len(l.pairs) != 1 || l.pairs[0] != [2]int{0, 0} {
		t.Fatalf("self relation %v", l.pairs)
	}
}

func TestChordDiagramDenseDataBoundedAndDisabled(t *testing.T) {
	const n = 450
	names := make([]string, n)
	matrix := make([][]float64, n)
	for i := range matrix {
		names[i] = fmt.Sprint(i)
		matrix[i] = make([]float64, n)
		for j := range matrix[i] {
			matrix[i][j] = 1
		}
	}
	var shown *[]int
	var off *ui.Signal[bool]
	h := &chartHarness{build: func(on func(int)) ui.Element {
		off = ui.NewSignal(false)
		el, visible := chordDiagram(names, matrix, ChordDiagramOptions{Frame: ChartFrame{Label: "Dense chords", OnPoint: on}})
		shown = visible
		return el.Disabled(off)
	}}
	tt := ui.NewTester(h.view, 520, 420)
	if len(*shown) == 0 || len(*shown) > 360 {
		t.Fatalf("built %d chords", len(*shown))
	}
	tabTo(t, tt, "Dense chords")
	tt.Key(0, ui.KeyEnd)
	if h.point() != n+n*(n+1)/2-1 || len(*shown) > 361 {
		t.Fatalf("last relation %d, built %d", h.point(), len(*shown))
	}
	off.Set(true)
	tt.Frame()
	if h.point() != -1 {
		t.Fatalf("disabled chord %d", h.point())
	}
}
