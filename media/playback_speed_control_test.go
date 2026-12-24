package media

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func speedTester(t *testing.T, rate *ui.Signal[float64], disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 300, 400, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Disabled(disabled).Children(func() {
			PlaybackSpeedControl(rate, PlaybackSpeedControlOptions{}).OnChange(func() { *n++ })
		})
	})
}

func TestPlaybackSpeedChoose(t *testing.T) {
	rate, n := ui.NewSignal(1.0), 0
	tt := speedTester(t, rate, false, &n)
	if !tt.HasText("1×") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Playback speed"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"0.5×", "0.75×", "1.25×", "1.5×", "2×"} {
		if !tt.HasText(want) {
			t.Fatalf("no %s in %v", want, tt.Texts())
		}
	}
	if err := tt.Click("2×"); err != nil {
		t.Fatal(err)
	}
	if rate.Peek() != 2 || n != 1 {
		t.Fatalf("rate %v changes %d", rate.Peek(), n)
	}
	rate.Set(0.75)
	tt.Frame()
	if !tt.HasText("0.75×") || n != 1 {
		t.Fatalf("the app's rate: texts %v changes %d", tt.Texts(), n)
	}
}

func TestPlaybackSpeedKeyboardAndDisabled(t *testing.T) {
	rate, n := ui.NewSignal(1.0), 0
	tt := speedTester(t, rate, false, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if rate.Peek() != 1.25 {
		t.Fatalf("keyboard chose %v", rate.Peek())
	}
	rate2, n2 := ui.NewSignal(1.0), 0
	off := speedTester(t, rate2, true, &n2)
	_ = off.Click("Playback speed")
	_ = off.Click("2×")
	if rate2.Peek() != 1 || n2 != 0 {
		t.Fatalf("disabled chose %v", rate2.Peek())
	}
}

func TestPlaybackSpeedBadOptions(t *testing.T) {
	odd := ui.NewSignal(3.0)
	mediaPanics(t, "rate not offered", func() { PlaybackSpeedControl(odd, PlaybackSpeedControlOptions{}) })
	one := ui.NewSignal(1.0)
	mediaPanics(t, "unsorted", func() {
		PlaybackSpeedControl(one, PlaybackSpeedControlOptions{Rates: []float64{2, 1}})
	})
}

func TestPlaybackSpeedSnapshot(t *testing.T) {
	rate := ui.NewSignal(1.25)
	snapshot(t, "playback_speed_control", 200, 80, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			PlaybackSpeedControl(rate, PlaybackSpeedControlOptions{})
		})
	})
}
