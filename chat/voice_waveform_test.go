package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func floats(v []float32) *ui.Signal[[]float32] {
	return ui.NewSignalFunc(v, func(a, b []float32) bool { return false })
}

func voiceLevels(n int, v float32) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestVoiceWaveformSilenceHint(t *testing.T) {
	levels := floats(append(voiceLevels(30, 0.6), voiceLevels(10, 0.01)...))
	tt := open(t, 400, 100, func() { VoiceWaveform(levels, VoiceWaveformOptions{SilentFor: 12}) })
	if tt.HasText("No sound detected") {
		t.Fatal("hint before 12 silent samples")
	}
	levels.Set(append(levels.Peek(), voiceLevels(2, 0.02)...))
	tt.Frame()
	if !tt.HasText("No sound detected") {
		t.Fatal("no hint after 12 silent samples")
	}
	if _, ok := tt.Find("Input level"); !ok {
		t.Fatal("meter not named")
	}
}

func TestVoiceWaveformBadLevels(t *testing.T) {
	for _, l := range [][]float32{{-0.1}, {1.5}} {
		mustPanic(t, "mujica: VoiceWaveform levels must be from 0 to 1", func() {
			render(func() { VoiceWaveform(l, VoiceWaveformOptions{}) })
		})
	}
}

func TestVoiceWaveformSnapshot(t *testing.T) {
	levels := make([]float32, 60)
	for i := range levels {
		levels[i] = float32((i*7)%10) / 10
	}
	snapshot(t, "voice_waveform", 420, 110, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			VoiceWaveform(levels, VoiceWaveformOptions{})
			VoiceWaveform(voiceLevels(40, 0), VoiceWaveformOptions{Width: 160})
		})
	})
}
