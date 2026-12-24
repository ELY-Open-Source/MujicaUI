package media

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func annotatorTester(t *testing.T, notes *ui.Signal[[]Annotation], disabled bool, n *int) *ui.Tester {
	src := mediaTestBitmap(400, 200)
	return snaptest.Open(t, 520, 360, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(440)).Disabled(disabled).Children(func() {
			ImageAnnotator(src, notes, ImageAnnotatorOptions{Height: 200}).OnChange(func() { *n++ })
		})
	})
}

// annotatorAt maps image pixel (x, y) to window DIPs on the stage.
func annotatorAt(tt *ui.Tester, x, y float32) (float32, float32) {
	r, _ := tt.Find("Annotations")
	scale := min(r.W/400, r.H/200)
	return r.X + (r.W-400*scale)/2 + x*scale, r.Y + (r.H-200*scale)/2 + y*scale
}

func annotatorDrag(tt *ui.Tester, x0, y0, x1, y1 float32) {
	ax, ay := annotatorAt(tt, x0, y0)
	bx, by := annotatorAt(tt, x1, y1)
	tt.Press(ui.Point{X: ax, Y: ay}, 0)
	tt.MoveTo(ui.Point{X: (ax + bx) / 2, Y: (ay + by) / 2})
	tt.MoveTo(ui.Point{X: bx, Y: by})
	tt.Release(ui.Point{X: bx, Y: by})
}

func TestImageAnnotatorDrawShapes(t *testing.T) {
	notes := ui.NewSignalFunc([]Annotation{}, nil)
	n := 0
	tt := annotatorTester(t, notes, false, &n)
	if err := tt.Click("Rectangle"); err != nil {
		t.Fatal(err)
	}
	annotatorDrag(tt, 40, 40, 140, 100)
	if err := tt.Click("Arrow"); err != nil {
		t.Fatal(err)
	}
	annotatorDrag(tt, 200, 150, 300, 60)
	if err := tt.Click("Text"); err != nil {
		t.Fatal(err)
	}
	x, y := annotatorAt(tt, 250, 20)
	tt.ClickAt(ui.Point{X: x, Y: y})
	got := notes.Peek()
	if len(got) != 3 || n != 3 {
		t.Fatalf("notes %+v, changes %d", got, n)
	}
	near := func(p, q image.Point) bool { return absInt(p.X-q.X) <= 2 && absInt(p.Y-q.Y) <= 2 }
	if got[0].Kind != AnnotateRect || !near(got[0].From, image.Pt(40, 40)) || !near(got[0].To, image.Pt(140, 100)) {
		t.Fatalf("rect %+v", got[0])
	}
	if got[1].Kind != AnnotateArrow || !near(got[1].To, image.Pt(300, 60)) {
		t.Fatalf("arrow %+v", got[1])
	}
	if got[2].Kind != AnnotateText || got[2].Text != "Note" {
		t.Fatalf("text %+v", got[2])
	}
	notes.Set([]Annotation{})
	tt.Frame()
	if !tt.HasText("0 annotations") || n != 3 {
		t.Fatalf("the app's notes: %v changes %d", tt.Texts(), n)
	}
}

func TestImageAnnotatorSelectMoveDelete(t *testing.T) {
	notes := ui.NewSignalFunc([]Annotation{{Kind: AnnotateRect, From: image.Pt(40, 40), To: image.Pt(140, 100)}, {Kind: AnnotateArrow, From: image.Pt(200, 150), To: image.Pt(300, 60)}}, nil)
	n := 0
	tt := annotatorTester(t, notes, false, &n)
	x, y := annotatorAt(tt, 90, 70)
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !tt.Focused("Annotations") {
		t.Fatal("stage not focused")
	}
	tt.Key(0, ui.KeyRight)
	if notes.Peek()[0].From != image.Pt(44, 40) {
		t.Fatalf("Right moved %+v", notes.Peek()[0])
	}
	tt.Key(0, ui.KeyBracketRight)
	tt.Key(0, ui.KeyDelete)
	if got := notes.Peek(); len(got) != 1 || got[0].Kind != AnnotateRect {
		t.Fatalf("delete left %+v", got)
	}
	data, err := ExportAnnotations(notes.Peek())
	if err != nil || string(data) != `[{"kind":"rect","x0":44,"y0":40,"x1":144,"y1":100}]` {
		t.Fatalf("export %s %v", data, err)
	}
}

func TestImageAnnotatorDisabledAndBad(t *testing.T) {
	notes := ui.NewSignalFunc([]Annotation{}, nil)
	n := 0
	tt := annotatorTester(t, notes, true, &n)
	_ = tt.Click("Rectangle")
	annotatorDrag(tt, 40, 40, 140, 100)
	if len(notes.Peek()) != 0 || n != 0 {
		t.Fatalf("disabled annotator drew %+v", notes.Peek())
	}
	bad := ui.NewSignalFunc([]Annotation{{Kind: AnnotateText}}, nil)
	mediaPanics(t, "empty text", func() {
		ImageAnnotator(mediaTestBitmap(10, 10), bad, ImageAnnotatorOptions{})
	})
}

func TestImageAnnotatorSnapshot(t *testing.T) {
	src := mediaTestBitmap(400, 200)
	notes := ui.NewSignalFunc([]Annotation{
		{Kind: AnnotateRect, From: image.Pt(30, 40), To: image.Pt(150, 120)},
		{Kind: AnnotateArrow, From: image.Pt(330, 160), To: image.Pt(220, 80)},
		{Kind: AnnotateText, From: image.Pt(230, 30), To: image.Pt(230, 30), Text: "Chandelier"},
	}, nil)
	snapshot(t, "image_annotator", 460, 320, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() {
			ImageAnnotator(src, notes, ImageAnnotatorOptions{Height: 220})
		})
	})
}
