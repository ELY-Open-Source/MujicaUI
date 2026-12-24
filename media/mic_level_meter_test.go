package media

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestMicLevelMeterPeakHold(t *testing.T) {
	level := ui.NewSignal(1.0)
	tt := snaptest.Open(t, 400, 100, core.Settings{}, ui.TesterOptions{}, func() {
		MicLevelMeter(level, MicLevelMeterOptions{Hold: 40 * time.Millisecond})
	})
	held := func(want string) bool {
		n, ok := tt.AccessNamed("Microphone level")
		return ok && strings.Contains(n.Description, want)
	}
	if !tt.HasText("0 dB") {
		t.Fatalf("texts %v", tt.Texts())
	}
	level.Set(0.1)
	tt.Frame()
	if !tt.HasText("-20 dB") {
		t.Fatalf("level readout %v", tt.Texts())
	}
	if r, ok := tt.Find("Microphone level"); !ok || r.W == 0 {
		t.Fatal("meter not named")
	}
	if !held("peak 0 dB") {
		t.Fatal("peak not held")
	}
	tt.Advance(60 * time.Millisecond)
	if !held("peak -20 dB") {
		t.Fatal("peak did not fall after the hold")
	}
}

func TestMicLevelMeterDB(t *testing.T) {
	for v, want := range map[float32]string{0: "-∞ dB", 1: "0 dB", 0.5: "-6 dB"} {
		if got := micDB(v); got != want {
			t.Errorf("%v: %s, want %s", v, got, want)
		}
	}
	mediaPanics(t, "over full scale", func() { MicLevelMeter(1.2, MicLevelMeterOptions{}) })
}

func TestMicLevelMeterSnapshot(t *testing.T) {
	snapshot(t, "mic_level_meter", 360, 150, func() {
		ui.Column().Style(s.Padding(20), s.Gap(8)).Children(func() {
			MicLevelMeter(0.35, MicLevelMeterOptions{})
			MicLevelMeter(0.8, MicLevelMeterOptions{})
			MicLevelMeter(0.97, MicLevelMeterOptions{})
		})
	})
}
