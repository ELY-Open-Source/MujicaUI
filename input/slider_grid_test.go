package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sliderRecord holds the values of a Slider and a RangeSlider and those each OnChange reported.
type sliderRecord struct {
	v, low, high      *ui.Signal[float64]
	single, lows, his []float64
}

func newSliderRecord(v, low, high float64) *sliderRecord {
	return &sliderRecord{v: ui.NewSignal(v), low: ui.NewSignal(low), high: ui.NewSignal(high)}
}

func sliderGridTester(t *testing.T, r *sliderRecord, min, max, step float64) *ui.Tester {
	t.Helper()
	return open(t, 300, 300, func() {
		ui.Column().Style(s.Width(216), s.Gap(10)).Children(func() {
			Slider(r.v, SliderOptions{Min: min, Max: max, Step: step, Label: "One"}).OnChange(func() {
				r.single = append(r.single, r.v.Peek())
			})
			RangeSlider(r.low, r.high, RangeSliderOptions{Min: min, Max: max, Step: step, Label: "Two"}).OnChange(func() {
				r.lows, r.his = append(r.lows, r.low.Peek()), append(r.his, r.high.Peek())
			})
		})
	})
}

func TestSliderEndSnapsToStepGrid(t *testing.T) {
	r := newSliderRecord(3, 0, 3)
	tt := sliderGridTester(t, r, 0, 10, 3)
	keys(tt, ui.KeyTab, ui.KeyEnd)
	if len(r.single) != 1 || r.single[0] != 9 || r.v.Peek() != 9 {
		t.Fatalf("Slider End reported %v, value %v", r.single, r.v.Peek())
	}
	keys(tt, ui.KeyTab, ui.KeyTab, ui.KeyEnd)
	if len(r.his) != 1 || r.his[0] != 9 || r.high.Peek() != 9 {
		t.Fatalf("RangeSlider End reported %v, high %v", r.his, r.high.Peek())
	}
}

func TestSliderTinyStep(t *testing.T) {
	r := newSliderRecord(0, 0, 1e-9)
	tt := sliderGridTester(t, r, 0, 1e-9, 1e-10)
	keys(tt, ui.KeyTab, ui.KeyRight)
	if r.v.Peek() != 1e-10 {
		t.Fatalf("Slider Right: %v", r.v.Peek())
	}
	keys(tt, ui.KeyTab, ui.KeyRight)
	if r.low.Peek() != 1e-10 {
		t.Fatalf("RangeSlider Right: %v", r.low.Peek())
	}
}

func TestSliderKeepsPreciseMin(t *testing.T) {
	const lo = 0.1234567891
	r := newSliderRecord(0.5, 0.5, 0.6)
	tt := sliderGridTester(t, r, lo, 1, 0.1)
	keys(tt, ui.KeyTab, ui.KeyHome)
	if r.v.Peek() != lo {
		t.Fatalf("Slider Home: %v, Min %v", r.v.Peek(), lo)
	}
	keys(tt, ui.KeyTab, ui.KeyHome)
	if r.low.Peek() != lo {
		t.Fatalf("RangeSlider Home: %v, Min %v", r.low.Peek(), lo)
	}
}
