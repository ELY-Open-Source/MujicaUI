package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func signatureStrokes(v ...[]SignaturePoint) *ui.Signal[[][]SignaturePoint] {
	return ui.NewSignalFunc(v, nil)
}

func signatureTester(t *testing.T, strokes *ui.Signal[[][]SignaturePoint], off *ui.Signal[bool], n *int) *ui.Tester {
	t.Helper()
	return open(t, 500, 300, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() {
			SignaturePad(strokes, SignaturePadOptions{}).Disabled(off).OnChange(func() { *n++ })
		})
	})
}

func TestSignaturePath(t *testing.T) {
	got := SignaturePath([][]SignaturePoint{{{1, 2}, {3.5, 4}}, {{10, 10}}})
	if want := "M 1 2 L 3.5 4 M 10 10"; got != want {
		t.Fatalf("path %q, want %q", got, want)
	}
	if SignaturePath(nil) != "" {
		t.Fatal("empty strokes made a path")
	}
}

func TestSignaturePadStrokesAndClear(t *testing.T) {
	strokes, off, n := signatureStrokes(), ui.NewSignal(false), 0
	tt := signatureTester(t, strokes, off, &n)
	tt.Press(ui.Point{X: 50, Y: 60}, 0)
	tt.MoveTo(ui.Point{X: 80, Y: 70})
	tt.MoveTo(ui.Point{X: 80.5, Y: 70}) // under a DIP: not kept
	tt.MoveTo(ui.Point{X: 120, Y: 90})
	if n != 0 {
		t.Fatalf("heard %d changes before the release", n)
	}
	tt.Release(ui.Point{X: 120, Y: 90})
	if all := strokes.Peek(); len(all) != 1 || len(all[0]) != 3 || all[0][0] != (SignaturePoint{30, 40}) || n != 1 {
		t.Fatalf("stroke %+v, changes %d", all, n)
	}
	tt.ClickAt(ui.Point{X: 200, Y: 60})
	if len(strokes.Peek()) != 2 || n != 2 {
		t.Fatalf("dot: %+v", strokes.Peek())
	}
	tt.Key(0, ui.KeyDelete) // drawing focused the pad
	if len(strokes.Peek()) != 0 || n != 3 {
		t.Fatalf("Delete kept %d strokes", len(strokes.Peek()))
	}
	tt.ClickAt(ui.Point{X: 50, Y: 60})
	if err := tt.Click("Clear"); err != nil || len(strokes.Peek()) != 0 || n != 5 {
		t.Fatalf("Clear button: %v %d changes %d", err, len(strokes.Peek()), n)
	}
	if !tt.Focused("Signature") {
		t.Fatal("the Clear button turned off and dropped the focus")
	}
	off.Set(true)
	tt.Frame()
	tt.Drag(ui.Point{X: 50, Y: 60}, ui.Point{X: 90, Y: 60})
	if len(strokes.Peek()) != 0 || n != 5 {
		t.Fatal("disabled pad drew")
	}
}

func TestSignaturePadHoldsThePointer(t *testing.T) {
	strokes, n := signatureStrokes(), 0
	tt := signatureTester(t, strokes, ui.NewSignal(false), &n)
	tt.Press(ui.Point{X: 50, Y: 60}, 0)
	tt.MoveTo(ui.Point{X: 450, Y: 280})
	tt.Release(ui.Point{X: 450, Y: 280})
	tt.MoveTo(ui.Point{X: 100, Y: 100})
	if all := strokes.Peek(); n != 1 || len(all) != 1 || len(all[0]) != 2 {
		t.Fatalf("a release outside: %+v changes %d", all, n)
	}
}

func TestSignaturePadFollowsStrokes(t *testing.T) {
	first := []SignaturePoint{{30, 30}, {90, 60}}
	strokes, n := signatureStrokes(), 0
	tt := signatureTester(t, strokes, ui.NewSignal(false), &n)
	blank := picture(t, tt)
	strokes.Set([][]SignaturePoint{first})
	if after := picture(t, tt); n != 0 || bytes.Equal(blank, after) {
		t.Fatalf("outside strokes: heard %d, drawn %v", n, !bytes.Equal(blank, after))
	}
	tt.Drag(ui.Point{X: 50, Y: 60}, ui.Point{X: 90, Y: 60})
	if len(first) != 2 || len(strokes.Peek()) != 2 {
		t.Fatalf("the caller's stroke was edited: %+v", first)
	}
}

func TestSignaturePadRejects(t *testing.T) {
	panics(t, "mujica: SignaturePad needs strokes", func() { SignaturePad(nil, SignaturePadOptions{}) })
	panics(t, "mujica: SignaturePad Height must be finite and >= 0", func() { SignaturePad(signatureStrokes(), SignaturePadOptions{Height: -1}) })
}

func TestSignaturePadSnapshot(t *testing.T) {
	strokes := signatureStrokes([]SignaturePoint{{30, 90}, {50, 60}, {60, 95}, {80, 55}, {95, 100}, {120, 70}, {150, 85}}, []SignaturePoint{{170, 60}, {175, 100}})
	snapshot(t, "signature_pad", 560, 260, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Width(250)).Children(func() { SignaturePad(strokes, SignaturePadOptions{Height: 180}) })
			ui.Column().Style(s.Width(250)).Children(func() { SignaturePad(signatureStrokes(), SignaturePadOptions{Height: 180}) })
		})
	})
}
