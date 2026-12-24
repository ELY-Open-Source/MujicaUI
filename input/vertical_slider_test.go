package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func verticalTester(t *testing.T, v *ui.Signal[float64], off *ui.Signal[bool], opts VerticalSliderOptions, n *int) *ui.Tester {
	t.Helper()
	return open(t, 300, 300, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			VerticalSlider(v, opts).Disabled(off).OnChange(func() { *n++ })
		})
	})
}

func TestVerticalSliderKeysAndPointer(t *testing.T) {
	v, off, n := ui.NewSignal(0.0), ui.NewSignal(false), 0
	tt := verticalTester(t, v, off, VerticalSliderOptions{Step: 10, Label: "Level", Height: 216}, &n)
	keys(tt, ui.KeyTab, ui.KeyUp, ui.KeyRight)
	if v.Peek() != 20 || n != 2 {
		t.Fatalf("Up, Right: %v %d", v.Peek(), n)
	}
	tt.Key(0, ui.KeyDown)
	if v.Peek() != 10 {
		t.Fatalf("Down: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 100 {
		t.Fatalf("End: %v", v.Peek())
	}
	r, _ := tt.Find("Level")
	// Track runs from y+8 (100) to y+208 (0): a quarter up is 25, snapped to 30 or 20.
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + 8 + 150}
	tt.Press(at, 0)
	tt.Release(at)
	if v.Peek() != 30 && v.Peek() != 20 {
		t.Fatalf("press at a quarter height: %v", v.Peek())
	}
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X, Y: r.Y})
	tt.Release(ui.Point{X: at.X, Y: r.Y})
	if v.Peek() != 100 {
		t.Fatalf("drag to the top: %v", v.Peek())
	}
	off.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: at.X, Y: r.Y + 200})
	if v.Peek() != 100 {
		t.Fatalf("disabled slider moved: %v", v.Peek())
	}
}

func TestVerticalSliderFollowsValue(t *testing.T) {
	v, n := ui.NewSignal(20.0), 0
	tt := verticalTester(t, v, ui.NewSignal(false), VerticalSliderOptions{Step: 10}, &n)
	before := picture(t, tt)
	v.Set(80)
	if after := picture(t, tt); n != 0 || bytes.Equal(before, after) {
		t.Fatalf("changes %d, drawn anew %v", n, !bytes.Equal(before, after))
	}
}

func TestVerticalSliderRejects(t *testing.T) {
	panics(t, "mujica: VerticalSlider Height must be finite and >= 0", func() { VerticalSlider(ui.NewSignal(0.0), VerticalSliderOptions{Height: -1}) })
	panics(t, "mujica: slider needs Min < Max and Step >= 0", func() { VerticalSlider(ui.NewSignal(0.0), VerticalSliderOptions{Step: -1}) })
	panics(t, "mujica: VerticalSlider needs a value", func() { VerticalSlider(nil, VerticalSliderOptions{}) })
}

func TestVerticalSliderSnapshot(t *testing.T) {
	snapshot(t, "vertical_slider", 260, 220, func() {
		ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
			VerticalSlider(ui.NewSignal(40.0), VerticalSliderOptions{Marks: []SliderMark{{Value: 0, Label: "0"}, {Value: 50, Label: "50"}, {Value: 100, Label: "100"}}})
			VerticalSlider(ui.NewSignal(70.0), VerticalSliderOptions{}).Disabled(true)
		})
	})
}
