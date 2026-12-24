package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSliderFineStepNearEnds(t *testing.T) {
	v, changes := ui.NewSignal(99.2), 0
	tt := sliderTester(t, v, SliderOptions{Step: 0.1, Label: "Gain"}, &changes)
	keys(tt, ui.KeyTab, ui.KeyRight)
	if v.Peek() != 99.3 {
		t.Fatalf("Right from 99.2: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 100 {
		t.Fatalf("End: %v", v.Peek())
	}
	v.Set(0.5)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 0.4 {
		t.Fatalf("Left from 0.5: %v", v.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek() != 0 {
		t.Fatalf("Home: %v", v.Peek())
	}
}

func TestRangeSliderFineStepNearEnds(t *testing.T) {
	r, tt := rangeTester(t, 0.3, 99.8, RangeSliderOptions{Step: 0.1, Label: "Band"})
	keys(tt, ui.KeyTab, ui.KeyLeft)
	if r.low.Peek() != 0.2 {
		t.Fatalf("Left from 0.3: %v", r.low.Peek())
	}
	keys(tt, ui.KeyTab, ui.KeyRight)
	if r.high.Peek() != 99.9 {
		t.Fatalf("Right from 99.8: %v", r.high.Peek())
	}
}

func TestSliderFormatKeepsStepDecimals(t *testing.T) {
	for _, tc := range []struct {
		g    SliderGeom
		v    float64
		want string
	}{
		{SliderGeom{lo: 0, hi: 1, step: 0.25}, 0.75, "0.75"},
		{SliderGeom{lo: 0.5, hi: 10, step: 1}, 2.5, "2.5"},
		{SliderGeom{lo: 0, hi: 100, step: 5}, 35, "35"},
	} {
		if got := sliderFormat(nil, tc.g)(tc.v); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.g, got, tc.want)
		}
	}
}

func TestSliderMarksFollowTextScale(t *testing.T) {
	marks := []SliderMark{{Value: 0, Label: "Low"}, {Value: 100, Label: "High"}}
	for name, slider := range map[string]func(){
		"Slider":      func() { Slider(ui.NewSignal(50.0), SliderOptions{Marks: marks}) },
		"RangeSlider": func() { RangeSlider(ui.NewSignal(20.0), ui.NewSignal(80.0), RangeSliderOptions{Marks: marks}) },
	} {
		render := func(scale float32) []byte {
			tt := open(t, 320, 200, func() { ui.Column().Style(s.Width(300)).Children(slider) })
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: scale})
			return picture(t, tt)
		}
		if bytes.Equal(render(1), render(2)) {
			t.Errorf("%s: mark captions ignore the text scale", name)
		}
	}
}
