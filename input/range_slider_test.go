package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rangeRun is a RangeSlider 216 wide, whose track runs from x=8 to x=208, and what its OnChange heard.
type rangeRun struct {
	low, high *ui.Signal[float64]
	heard     [][2]float64
}

func rangeTester(t *testing.T, low, high float64, opts RangeSliderOptions) (*rangeRun, *ui.Tester) {
	r := &rangeRun{low: ui.NewSignal(low), high: ui.NewSignal(high)}
	tt := open(t, 300, 120, func() {
		ui.Column().Style(s.Width(216)).Children(func() {
			RangeSlider(r.low, r.high, opts).OnChange(func() {
				r.heard = append(r.heard, [2]float64{r.low.Peek(), r.high.Peek()})
			})
		})
	})
	return r, tt
}

func (r *rangeRun) want(t *testing.T, step string, low, high float64, changes int) {
	t.Helper()
	if r.low.Peek() != low || r.high.Peek() != high || len(r.heard) != changes {
		t.Fatalf("%s: %v to %v, heard %v; want %v to %v and %d changes", step, r.low.Peek(), r.high.Peek(), r.heard, low, high, changes)
	}
}

// rangeAt is the point of the track part of the way along it.
func rangeAt(part float32) ui.Point { return ui.Point{X: 8 + 200*part, Y: 18} }

func TestRangeSliderKeysPerThumb(t *testing.T) {
	r, tt := rangeTester(t, 20, 80, RangeSliderOptions{Step: 10, Label: "Price"})
	keys(tt, ui.KeyTab)
	if !tt.Focused("Price minimum") {
		t.Fatal("first Tab did not focus the low thumb")
	}
	keys(tt, ui.KeyRight)
	r.want(t, "Right", 30, 80, 1)
	keys(tt, ui.KeyEnd)
	r.want(t, "End on low", 80, 80, 2)
	keys(tt, ui.KeyRight)
	r.want(t, "low at high", 80, 80, 2)
	keys(tt, ui.KeyTab)
	if !tt.Focused("Price maximum") {
		t.Fatal("second Tab did not focus the high thumb")
	}
	keys(tt, ui.KeyLeft)
	r.want(t, "high at low", 80, 80, 2)
	keys(tt, ui.KeyEnd)
	r.want(t, "End on high", 80, 100, 3)
	keys(tt, ui.KeyHome)
	r.want(t, "Home on high", 80, 80, 4)
}

func TestRangeSliderKeepsTheGrid(t *testing.T) {
	r, tt := rangeTester(t, 0.3, 99.8, RangeSliderOptions{Step: 0.1})
	keys(tt, ui.KeyTab, ui.KeyLeft, ui.KeyTab, ui.KeyRight)
	r.want(t, "a step of 0.1", 0.2, 99.9, 2)
	r, tt = rangeTester(t, 0, 3, RangeSliderOptions{Max: 10, Step: 3})
	keys(tt, ui.KeyTab, ui.KeyTab, ui.KeyEnd)
	r.want(t, "a step of 3 up to 10", 0, 9, 1)
}

func TestRangeSliderDragMovesNearerThumb(t *testing.T) {
	r, tt := rangeTester(t, 0, 100, RangeSliderOptions{Step: 1, Label: "Price"})
	tt.Press(rangeAt(0.9), 0)
	r.want(t, "press", 0, 90, 1)
	if !tt.Focused("Price maximum") {
		t.Error("the press did not focus the thumb it moves")
	}
	tt.MoveTo(rangeAt(0.7))
	tt.Release(rangeAt(0.7))
	r.want(t, "drag", 0, 70, 2)
	tt.MoveTo(rangeAt(0.5))
	r.want(t, "move after the release", 0, 70, 2)
	tt.Press(rangeAt(0.1), 0)
	tt.MoveTo(rangeAt(0.95))
	tt.Release(rangeAt(0.95))
	r.want(t, "low dragged past high", 70, 70, 4)
}

// TestRangeSliderPressOnMetThumbs holds v0.8.3: where both thumbs meet, the high one lies on top.
func TestRangeSliderPressOnMetThumbs(t *testing.T) {
	r, tt := rangeTester(t, 0, 0, RangeSliderOptions{Step: 1})
	tt.Press(rangeAt(0), 0)
	tt.MoveTo(rangeAt(0.4))
	tt.Release(rangeAt(0.4))
	r.want(t, "drag from the start", 0, 40, 1)
}

func TestRangeSliderFollowsValues(t *testing.T) {
	r, tt := rangeTester(t, 60, 10, RangeSliderOptions{Step: 5, Label: "Price"})
	r.want(t, "swapped ends", 10, 60, 0)
	before := picture(t, tt)
	r.low.Set(31)
	r.high.Set(88)
	if bytes.Equal(before, picture(t, tt)) {
		t.Error("values set from outside do not show")
	}
	r.want(t, "values off the grid", 30, 90, 0)
	low, high := access(t, tt, "Price minimum"), access(t, tt, "Price maximum")
	if low.Now != 30 || high.Now != 90 || low.Min != 0 || low.Max != 100 {
		t.Errorf("reads %v and %v, the low one from %v to %v", low.Now, high.Now, low.Min, low.Max)
	}
	if x := low.Bounds.Center().X; x < 67.5 || x > 68.5 {
		t.Errorf("the low thumb is read at %v, drawn at 68", x)
	}
}

func TestRangeSliderKeysRightToLeft(t *testing.T) {
	r, tt := rangeTester(t, 20, 80, RangeSliderOptions{Step: 10})
	tt.SetDirection(ui.RightToLeft)
	keys(tt, ui.KeyTab, ui.KeyRight)
	r.want(t, "Right moves the thumb right", 30, 80, 1)
}

func TestRangeSliderDisabled(t *testing.T) {
	low, high, off, n := ui.NewSignal(20.0), ui.NewSignal(80.0), ui.NewSignal(false), 0
	tt := open(t, 216, 120, func() {
		RangeSlider(low, high, RangeSliderOptions{Step: 1}).Disabled(off).OnChange(func() { n++ })
	})
	tt.Press(rangeAt(0.8), 0)
	off.Set(true)
	tt.MoveTo(rangeAt(0.6))
	tt.Release(rangeAt(0.6))
	tt.Press(rangeAt(0), 0)
	tt.Release(rangeAt(0))
	keys(tt, ui.KeyTab, ui.KeyRight)
	if low.Peek() != 20 || high.Peek() != 80 || n != 0 {
		t.Errorf("a disabled range moved to %v and %v, %d changes", low.Peek(), high.Peek(), n)
	}
}

func TestRangeSliderShowsHoverAndValue(t *testing.T) {
	r, tt := rangeTester(t, 20, 80, RangeSliderOptions{ShowValue: true})
	var seen [][]byte
	for _, x := range []float32{250, 8 + 200*0.5, 8 + 200*0.2, 8 + 200*0.8} {
		tt.MoveTo(ui.Point{X: x, Y: 18 + sliderBubble})
		img := picture(t, tt)
		for i, o := range seen {
			if bytes.Equal(o, img) {
				t.Errorf("the pointer at %v looks as place %d", x, i)
			}
		}
		seen = append(seen, img)
	}
	r.want(t, "hover", 20, 80, 0)
}

func TestRangeSliderPanics(t *testing.T) {
	v := ui.NewSignal(1.0)
	const bare = `mujica: RangeSlider "Price" requires non-nil value signal`
	panics(t, bare, func() { RangeSlider(nil, v, RangeSliderOptions{Label: "Price"}) })
	panics(t, bare, func() { RangeSlider(v, nil, RangeSliderOptions{Label: "Price"}) })
	panics(t, "mujica: slider needs Min < Max and Step >= 0", func() { RangeSlider(v, v, RangeSliderOptions{Min: 5, Max: 1}) })
}

func TestRangeSliderSnapshot(t *testing.T) {
	snapshot(t, "range_slider", 420, 170, func() {
		marks := []SliderMark{{0, "0"}, {50, "50"}, {100, "100"}}
		ui.Column().Style(s.Padding(20), s.Gap(8), s.Width(380)).Children(func() {
			RangeSlider(ui.NewSignal(20.0), ui.NewSignal(70.0), RangeSliderOptions{Step: 5, Marks: marks, ShowValue: true, Label: "Price"})
			RangeSlider(ui.NewSignal(30.0), ui.NewSignal(60.0), RangeSliderOptions{}).Disabled(true)
		})
	})
}
