package chart

import (
	"bytes"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChartAnnotationDrag(t *testing.T) {
	notes := noteSignal([]ChartNote{
		{Kind: NoteHLine, Value: 50, Text: "Goal", Draggable: true},
		{Kind: NoteVLine, Value: 3},
		{Kind: NoteBand, Value: 6, End: 8, Text: "Lent", Draggable: true},
		{Kind: NoteText, Value: 1, End: 90, Text: "Feast"},
	}...)
	h := &chartHarness{build: func(on func(int)) ui.Element { return partsChart(notes, false, on) }}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	plot := ChartInset(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: 240}, 52, 26)
	yAt := func(v float32) float32 { return plot.Y + plot.H*(1-v/100) }
	xAt := func(v float32) float32 { return plot.X + plot.W*v/10 }
	// Drag Goal from 50 to 70.
	tt.Press(ui.Point{X: xAt(4), Y: yAt(50)}, 0)
	tt.MoveTo(ui.Point{X: xAt(4), Y: yAt(60)})
	tt.MoveTo(ui.Point{X: xAt(4), Y: yAt(70)})
	tt.Release(ui.Point{X: xAt(4), Y: yAt(70)})
	if math.Abs(notes.Peek()[0].Value-70) > 0.5 {
		t.Fatalf("Goal at %v", notes.Peek()[0].Value)
	}
	// The band moves as a whole and keeps its width.
	tt.Press(ui.Point{X: xAt(7), Y: yAt(20)}, 0)
	tt.MoveTo(ui.Point{X: xAt(8), Y: yAt(20)})
	tt.Release(ui.Point{X: xAt(8), Y: yAt(20)})
	if math.Abs(notes.Peek()[2].Value-7) > 0.1 || math.Abs(notes.Peek()[2].End-notes.Peek()[2].Value-2) > 1e-9 {
		t.Fatalf("band %v..%v", notes.Peek()[2].Value, notes.Peek()[2].End)
	}
	// The fixed line stays.
	tt.Press(ui.Point{X: xAt(3), Y: yAt(20)}, 0)
	tt.MoveTo(ui.Point{X: xAt(5), Y: yAt(20)})
	tt.Release(ui.Point{X: xAt(5), Y: yAt(20)})
	if notes.Peek()[1].Value != 3 {
		t.Fatalf("fixed line moved to %v", notes.Peek()[1].Value)
	}
}

func TestChartAnnotationDisabledAndBad(t *testing.T) {
	notes := noteSignal(ChartNote{Kind: NoteHLine, Value: 50, Draggable: true})
	h := &chartHarness{disabled: true, build: func(on func(int)) ui.Element { return partsChart(notes, false, on) }}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	plot := ChartInset(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: 240}, 52, 26)
	tt.Press(ui.Point{X: plot.X + 100, Y: plot.Y + plot.H/2}, 0)
	tt.MoveTo(ui.Point{X: plot.X + 100, Y: plot.Y + 20})
	tt.Release(ui.Point{X: plot.X + 100, Y: plot.Y + 20})
	if notes.Peek()[0].Value != 50 {
		t.Fatalf("disabled chart dragged a note to %v", notes.Peek()[0].Value)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for an empty band")
		}
	}()
	ui.NewTester(used(func() { partsChart(noteSignal(ChartNote{Kind: NoteBand, Value: 2, End: 2}), false, nil) }), 300, 300)
}

func TestChartAnnotationSnapshot(t *testing.T) {
	snapshot(t, "chart_annotation", 520, 340, func() {
		notes := noteSignal([]ChartNote{
			{Kind: NoteHLine, Value: 65, Text: "Goal", Draggable: true},
			{Kind: NoteVLine, Value: 3, Text: "Advent"},
			{Kind: NoteBand, Value: 6, End: 8, Text: "Lent"},
			{Kind: NoteText, Value: 1, End: 90, Text: "Feast"},
		}...)
		ui.Column().Style(s.Padding(16)).Children(func() { partsChart(notes, false, nil) })
	})
}

func TestChartAnnotationReportsAndFollows(t *testing.T) {
	notes := noteSignal(ChartNote{Kind: NoteHLine, Value: 50, Draggable: true})
	changes := 0
	tt := ui.NewTester(used(func() {
		x := ChartAxis(ChartAxisOptions{Max: 10})
		y := ChartAxis(ChartAxisOptions{Side: SideLeft, Max: 100})
		part := ChartAnnotation(notes, ChartAnnotationOptions{X: &x, Y: &y})
		inset := func(r ui.Rect) ui.Rect { return ChartInset(r, 52, 26) }
		box := ui.Box()
		box.Style(s.Size(400, 240)).Focusable().Label("Notes").Draw(func(p *ui.Painter, r ui.Rect) { part.Draw(p, inset(r)) })
		box.OnChange(func() { changes++ })
		part.Drag(box, inset)
	}), 400, 240)
	tabTo(t, tt, "Notes")
	tt.Key(ui.Alt, ui.KeyUp)
	if notes.Peek()[0].Value != 51 || changes != 1 {
		t.Fatalf("keyboard edit: %v, %d changes", notes.Peek(), changes)
	}
	before := encode(t, tt.Image())
	notes.Set([]ChartNote{{Kind: NoteHLine, Value: 20}})
	tt.Frame()
	if bytes.Equal(before, encode(t, tt.Image())) || changes != 1 {
		t.Fatalf("outside set not shown, or reported: %d", changes)
	}
}

func TestChartAnnotationKeyboardEditsEveryKind(t *testing.T) {
	notes := noteSignal([]ChartNote{
		{Kind: NoteHLine, Value: 50, Draggable: true},
		{Kind: NoteVLine, Value: 3, Draggable: true},
		{Kind: NoteBand, Value: 6, End: 8, Draggable: true},
		{Kind: NoteText, Value: 1, End: 90, Text: "Feast", Draggable: true},
	}...)
	h := &chartHarness{build: func(on func(int)) ui.Element { return partsChart(notes, false, on) }}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Parts")
	tt.Key(ui.Alt, ui.KeyUp)
	if notes.Peek()[0].Value != 51 {
		t.Fatalf("horizontal line %v", notes.Peek()[0].Value)
	}
	if said := tt.Announcements(); len(said) == 0 || !strings.Contains(said[len(said)-1], "y 51") {
		t.Fatalf("horizontal readout %q", said)
	}
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Key(ui.Alt, ui.KeyRight)
	if notes.Peek()[1].Value != 3.1 {
		t.Fatalf("vertical line %v", notes.Peek()[1].Value)
	}
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Key(ui.Alt, ui.KeyRight)
	if math.Abs(notes.Peek()[2].Value-6.1) > 1e-9 || notes.Peek()[2].End-notes.Peek()[2].Value != 2 {
		t.Fatalf("band %+v", notes.Peek()[2])
	}
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Key(ui.Alt, ui.KeyUp)
	if notes.Peek()[3].End != 91 {
		t.Fatalf("text %+v", notes.Peek()[3])
	}
	h.el.Disabled(true)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyUp)
	if notes.Peek()[3].End != 91 {
		t.Fatalf("disabled text %+v", notes.Peek()[3])
	}
}
