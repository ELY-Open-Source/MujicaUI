package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func knobTester(t *testing.T, v *ui.Signal[float64], opts KnobOptions, off *ui.Signal[bool], n *int) *ui.Tester {
	t.Helper()
	return open(t, 300, 300, func() {
		ui.Row().Style(s.Padding(40)).Children(func() { Knob(v, opts).Disabled(off).OnChange(func() { *n++ }) })
	})
}

func TestKnobKeysAndStepGrid(t *testing.T) {
	v, n := ui.NewSignal(0.0), 0
	tt := knobTester(t, v, KnobOptions{Max: 1, Step: 0.1, Label: "Gain"}, ui.NewSignal(false), &n)
	keys(tt, ui.KeyTab, ui.KeyUp, ui.KeyUp, ui.KeyUp)
	if v.Peek() != 0.3 || n != 3 || !tt.HasText("0.3") {
		t.Fatalf("three Ups: %v (%d) %q", v.Peek(), n, tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 0.2 {
		t.Fatalf("Left: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 1 {
		t.Fatalf("End: %v", v.Peek())
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 1 || n != 5 {
		t.Fatalf("past the end: %v %d", v.Peek(), n)
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek() != 0 {
		t.Fatalf("Home: %v", v.Peek())
	}
}

// knobAt is the dial's center: padding 40, caption and gap above it.
var knobAt = ui.Point{X: 68, Y: 40 + 21 + 30}

func TestKnobDragAndDisabled(t *testing.T) {
	v, off, n := ui.NewSignal(50.0), ui.NewSignal(false), 0
	tt := knobTester(t, v, KnobOptions{Step: 1, Label: "Volume"}, off, &n)
	up := ui.Point{X: knobAt.X, Y: knobAt.Y - 32} // a fifth of 160 DIPs: 20 of 100
	tt.Press(knobAt, 0)
	if v.Peek() != 50 || !tt.Focused("Volume") {
		t.Fatalf("a press alone: %v, focused %v", v.Peek(), tt.Focused("Volume"))
	}
	tt.MoveTo(up)
	tt.Release(up)
	if v.Peek() != 70 || n != 1 {
		t.Fatalf("drag up 32 DIPs: %v, %d changes", v.Peek(), n)
	}
	tt.Press(knobAt, 0)
	off.Set(true)
	tt.Frame()
	tt.MoveTo(up)
	tt.Release(up)
	tt.Press(knobAt, 0)
	tt.MoveTo(up)
	tt.Release(up)
	keys(tt, ui.KeyTab, ui.KeyUp)
	if v.Peek() != 70 || n != 1 {
		t.Fatalf("disabled knob moved: %v, %d changes", v.Peek(), n)
	}
}

func TestKnobDragGathersSmallMovesAndStopsAtTheEnds(t *testing.T) {
	v, n := ui.NewSignal(0.0), 0
	tt := knobTester(t, v, KnobOptions{Step: 10, Label: "Volume"}, ui.NewSignal(false), &n)
	tt.Press(knobAt, 0)
	for i := range 16 {
		tt.MoveTo(ui.Point{X: knobAt.X, Y: knobAt.Y - float32(i+1)}) // each a sixteenth of a step
	}
	if v.Peek() != 10 || n != 1 {
		t.Fatalf("16 moves of one DIP: %v, %d changes", v.Peek(), n)
	}
	tt.MoveTo(ui.Point{X: knobAt.X, Y: knobAt.Y + 200})
	tt.MoveTo(ui.Point{X: knobAt.X, Y: knobAt.Y + 184})
	if v.Peek() != 10 || n != 3 {
		t.Fatalf("back from past the end: %v, %d changes", v.Peek(), n)
	}
}

func TestKnobFollowsValueAndPointer(t *testing.T) {
	v, n := ui.NewSignal(20.0), 0
	tt := knobTester(t, v, KnobOptions{Step: 5, Label: "Gain"}, ui.NewSignal(false), &n)
	before := picture(t, tt)
	v.Set(62)
	after := picture(t, tt)
	if v.Peek() != 60 || n != 0 || !tt.HasText("60") || bytes.Equal(before, after) {
		t.Fatalf("set from outside: %v, %d changes, texts %q", v.Peek(), n, tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "Gain"); !ok || info.Now != 60 {
		t.Fatalf("read as %+v", info)
	}
	tt.MoveTo(knobAt)
	hover := picture(t, tt)
	tt.MoveTo(ui.Point{X: 290, Y: 290})
	if bytes.Equal(after, hover) || !bytes.Equal(after, picture(t, tt)) {
		t.Fatal("the hover does not come and go")
	}
	tt.Key(0, ui.KeyTab)
	if bytes.Equal(after, picture(t, tt)) {
		t.Fatal("no focus ring")
	}
}

func TestKnobRejects(t *testing.T) {
	v := ui.NewSignal(0.0)
	panics(t, "mujica: Knob needs a value", func() { Knob(nil, KnobOptions{}) })
	panics(t, "mujica: Knob Ticks -1 or Size 0 invalid", func() { Knob(v, KnobOptions{Ticks: -1}) })
	panics(t, "mujica: Knob Ticks 0 or Size -1 invalid", func() { Knob(v, KnobOptions{Size: -1}) })
	panics(t, "mujica: slider needs Min < Max and Step >= 0", func() { Knob(v, KnobOptions{Min: 5, Max: 1}) })
}

func TestKnobSnapshot(t *testing.T) {
	a, b, d := ui.NewSignal(35.0), ui.NewSignal(0.8), ui.NewSignal(10.0)
	snapshot(t, "knob", 320, 130, func() {
		ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
			Knob(a, KnobOptions{Label: "Gain", Ticks: 11})
			Knob(b, KnobOptions{Max: 1, Step: 0.1, Label: "Mix", Size: 72})
			Knob(d, KnobOptions{Label: "Off"}).Disabled(true)
		})
	})
}

func TestKnobHoverAndDisabledDragEditNothing(t *testing.T) {
	v, off, n := ui.NewSignal(50.0), ui.NewSignal(false), 0
	tt := open(t, 200, 200, func() { Knob(v, KnobOptions{Label: "Gain"}).Disabled(off).OnChange(func() { n++ }) })
	dial, ok := tt.AccessByRole(ui.RoleSlider, "Gain")
	if !ok {
		t.Fatalf("no slider in %q", tt.Texts())
	}
	b := dial.Bounds
	at := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.MoveTo(at)
	tt.MoveTo(ui.Point{X: at.X, Y: at.Y + 15})
	if v.Peek() != 50 || n != 0 {
		t.Fatalf("a hover: %v, %d changes", v.Peek(), n)
	}
	tt.ClickAt(at)
	if !tt.Focused("Gain") || n != 0 {
		t.Fatalf("a click focuses %v, %d changes", tt.Focused("Gain"), n)
	}
	off.Set(true)
	tt.Frame()
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X, Y: 0})
	tt.Release(ui.Point{X: at.X, Y: 0})
	if v.Peek() != 50 || n != 0 {
		t.Fatalf("a drag while disabled: %v, %d changes", v.Peek(), n)
	}
}
