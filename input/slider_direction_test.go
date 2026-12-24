package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// One step this small vanishes in a rounding to 1e-9; the key decides the direction.
func sliderDirectionRun(t *testing.T, key ui.Key, want float64) {
	t.Helper()
	r := newSliderRecord(6e-10, 6e-10, 8e-10)
	tt := sliderGridTester(t, r, 0, 1e-8, 1e-10)
	keys(tt, ui.KeyTab, key)
	if r.v.Peek() != want || len(r.single) != 1 {
		t.Errorf("Slider: %v, reported %v; want %v", r.v.Peek(), r.single, want)
	}
	keys(tt, ui.KeyTab, key)
	if r.low.Peek() != want || len(r.lows) != 1 {
		t.Errorf("RangeSlider low: %v, reported %v; want %v", r.low.Peek(), r.lows, want)
	}
}

func TestSliderLeftUnderMyGoRounding(t *testing.T) { sliderDirectionRun(t, ui.KeyLeft, 5e-10) }

func TestSliderRightUnderMyGoRounding(t *testing.T) { sliderDirectionRun(t, ui.KeyRight, 7e-10) }
