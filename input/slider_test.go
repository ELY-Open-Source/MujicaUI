package input

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sliderTester(t *testing.T, value *ui.Signal[float64], opts SliderOptions, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 300, 120, func() {
		ui.Column().Style(s.Width(216)).Children(func() {
			Slider(value, opts).OnChange(func() { *changes++ })
		})
	})
}

func TestSliderKeysMoveOneStep(t *testing.T) {
	v, changes := ui.NewSignal(40.0), 0
	tt := sliderTester(t, v, SliderOptions{Step: 10, Label: "Volume"}, &changes)
	keys(tt, ui.KeyTab, ui.KeyRight)
	if v.Peek() != 50 || changes != 1 {
		t.Fatalf("Right: %v changes %d, want 50 and 1", v.Peek(), changes)
	}
	keys(tt, ui.KeyDown, ui.KeyDown)
	if v.Peek() != 30 {
		t.Fatalf("Down twice: %v, want 30", v.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 100 {
		t.Fatalf("End: %v", v.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if v.Peek() != 100 || changes != 4 {
		t.Fatalf("past the end: %v, changes %d", v.Peek(), changes)
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek() != 0 {
		t.Fatalf("Home: %v", v.Peek())
	}
}

func TestSliderLeavesOtherKeysToTheWindow(t *testing.T) {
	heard, value := 0, ui.NewSignal(40.0)
	tt := open(t, 300, 120, func() {
		ui.Column().OnKey(func(ui.KeyEvent) bool {
			heard++
			return false
		}).Children(func() { Slider(value, SliderOptions{Step: 10}) })
	})
	keys(tt, ui.KeyTab, ui.KeyRight)
	if heard != 0 {
		t.Fatalf("the slider let %d keys of its own go", heard)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Alt, ui.KeyRight)
	if heard != 2 || value.Peek() != 50 {
		t.Fatalf("heard %d keys, value %v; want 2 and 50", heard, value.Peek())
	}
}

func TestSliderDragSnaps(t *testing.T) {
	v, changes := ui.NewSignal(0.0), 0
	tt := sliderTester(t, v, SliderOptions{Min: 0, Max: 10, Step: 2}, &changes)
	// The track runs from x=8 to x=208: 200 DIPs for 0 to 10.
	tt.Press(ui.Point{X: 8, Y: 18}, 0)
	tt.MoveTo(ui.Point{X: 8 + 200*0.55, Y: 18})
	if v.Peek() != 6 || changes != 1 {
		t.Fatalf("drag to 5.5: %v changes %d, want 6 and 1", v.Peek(), changes)
	}
	tt.MoveTo(ui.Point{X: 8 + 200*0.58, Y: 18})
	if v.Peek() != 6 || changes != 1 {
		t.Fatalf("a drag inside the step: %v changes %d", v.Peek(), changes)
	}
	tt.MoveTo(ui.Point{X: 400, Y: 18})
	tt.Release(ui.Point{X: 400, Y: 18})
	if v.Peek() != 10 || changes != 2 {
		t.Fatalf("drag past the end: %v changes %d", v.Peek(), changes)
	}
}

func TestSliderClampsOutOfRangeValue(t *testing.T) {
	v, changes := ui.NewSignal(250.0), 0
	tt := sliderTester(t, v, SliderOptions{}, &changes)
	tt.Frame()
	if v.Peek() != 100 || changes != 0 {
		t.Fatalf("value %v changes %d", v.Peek(), changes)
	}
	v.Set(-5)
	tt.Frame()
	if v.Peek() != 0 || changes != 0 {
		t.Fatalf("set later: value %v changes %d", v.Peek(), changes)
	}
}

func TestSliderFollowsValue(t *testing.T) {
	v, changes := ui.NewSignal(3.0), 0
	tt := sliderTester(t, v, SliderOptions{Step: 5}, &changes)
	if v.Peek() != 5 {
		t.Fatalf("off the grid at first: %v", v.Peek())
	}
	before := picture(t, tt)
	v.Set(52)
	if after := picture(t, tt); v.Peek() != 50 || changes != 0 || bytes.Equal(before, after) {
		t.Fatalf("value %v changes %d, drawn anew %v", v.Peek(), changes, !bytes.Equal(before, after))
	}
}

func TestSliderShowsPointerAndFocus(t *testing.T) {
	v, changes := ui.NewSignal(50.0), 0
	tt := sliderTester(t, v, SliderOptions{Step: 5, ShowValue: true}, &changes)
	plain := picture(t, tt)
	at := ui.Point{X: 108, Y: 44}
	tt.MoveTo(at)
	hover := picture(t, tt)
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: 108, Y: 110})
	held := picture(t, tt)
	tt.Release(ui.Point{X: 108, Y: 110})
	focused := picture(t, tt)
	if bytes.Equal(plain, hover) || bytes.Equal(plain, held) || bytes.Equal(held, focused) || bytes.Equal(plain, focused) {
		t.Fatal("hover, a held press or the focus does not show")
	}
}

func TestSliderPanics(t *testing.T) {
	const bad = "mujica: slider needs Min < Max and Step >= 0"
	panics(t, bad, func() { Slider(ui.NewSignal(0.0), SliderOptions{Min: 5, Max: 1}) })
	panics(t, bad, func() { Slider(ui.NewSignal(0.0), SliderOptions{Step: -1}) })
	panics(t, `mujica: Slider "Volume" requires non-nil value signal`, func() { Slider(nil, SliderOptions{Label: "Volume"}) })
}

func TestSliderSnapshot(t *testing.T) {
	var focus ui.Element
	marks := []SliderMark{{0, "0"}, {25, "25"}, {50, "50"}, {75, "75"}, {100, "100"}}
	snapshotAfter(t, "slider", 420, 230, func() {
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Width(380)).Children(func() {
			Slider(ui.NewSignal(30.0), SliderOptions{Step: 5})
			focus = Slider(ui.NewSignal(60.0), SliderOptions{Step: 25, Marks: marks, ShowValue: true, Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) }})
			Slider(ui.NewSignal(50.0), SliderOptions{}).Disabled(true)
		})
	}, func(*ui.Tester) { focus.Focus() })
}
