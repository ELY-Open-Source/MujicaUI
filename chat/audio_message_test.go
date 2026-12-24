package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var audioMessageWave = []float32{0.2, 0.5, 0.9, 0.4, 0.7, 0.3, 0.8, 0.6, 0.2, 0.5}

func TestAudioMessagePlaySeekAndKeys(t *testing.T) {
	playing, pos := ui.NewSignal(false), ui.NewSignal(10*time.Second)
	changes := 0
	tt := open(t, 400, 200, func() {
		AudioMessage(pos, AudioMessageOptions{Duration: time.Minute, Playing: playing.Get, Waveform: audioMessageWave,
			OnToggle: func() { playing.Set(!playing.Peek()) }}).OnChange(func() { changes++ })
	})
	if !tt.HasText("0:10 / 1:00") {
		t.Fatalf("times %q", tt.Texts())
	}
	_ = tt.Click("Play")
	if !playing.Peek() {
		t.Fatal("play not reported")
	}
	if _, ok := tt.Find("Pause"); !ok {
		t.Fatal("button did not turn to pause")
	}
	r, _ := tt.Find("Playback position")
	tt.ClickAt(ui.Point{X: r.X + r.W*0.75, Y: r.Y + r.H/2})
	if p := pos.Peek(); changes == 0 || p < 40*time.Second || p > 50*time.Second {
		t.Fatalf("click at 3/4 seeked to %v", p)
	}
	tt.Key(0, ui.KeyHome)
	if pos.Peek() != 0 {
		t.Fatalf("Home gave %v", pos.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if pos.Peek() != time.Minute {
		t.Fatalf("End gave %v", pos.Peek())
	}
	n := changes
	pos.Set(30 * time.Second)
	tt.Frame()
	if !tt.HasText("0:30 / 1:00") || changes != n {
		t.Fatalf("outside set: %q changes %d", tt.Texts(), changes)
	}
}

func TestAudioMessageDisabled(t *testing.T) {
	events := 0
	pos := ui.NewSignal(time.Duration(0))
	tt := open(t, 400, 200, func() {
		ui.Column().Disabled(true).Children(func() {
			AudioMessage(pos, AudioMessageOptions{Duration: time.Minute, OnToggle: func() { events++ }}).OnChange(func() { events++ })
		})
	})
	_ = tt.Click("Play")
	r, _ := tt.Find("Playback position")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if events != 0 || pos.Peek() != 0 {
		t.Fatalf("disabled audio reported %d events", events)
	}
}

func TestAudioMessageBadOptions(t *testing.T) {
	for _, c := range []struct {
		at   time.Duration
		opts AudioMessageOptions
		want string
	}{
		{0, AudioMessageOptions{}, "Duration > 0"},
		{2 * time.Second, AudioMessageOptions{Duration: time.Second}, "Duration > 0"},
		{0, AudioMessageOptions{Duration: time.Second, Waveform: []float32{2}}, "samples must be from 0 to 1"},
	} {
		mustPanic(t, c.want, func() { render(func() { AudioMessage(ui.NewSignal(c.at), c.opts) }) })
	}
}

func TestAudioMessageSnapshot(t *testing.T) {
	pos := ui.NewSignal(18 * time.Second)
	snapshot(t, "audio_message", 340, 80, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			AudioMessage(pos, AudioMessageOptions{Duration: 47 * time.Second, Playing: func() bool { return true }, Waveform: audioMessageWave})
		})
	})
}
