package media

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

type mediaCalls struct {
	play, pause int
	seeks       []time.Duration
}

func (m *mediaCalls) opts() AudioPlayerOptions {
	return AudioPlayerOptions{OnPlay: func() { m.play++ }, OnPause: func() { m.pause++ }, OnSeek: func(d time.Duration) { m.seeks = append(m.seeks, d) }}
}

func audioTester(t *testing.T, st *ui.Signal[AudioState], m *mediaCalls, disabled bool) *ui.Tester {
	return snaptest.Open(t, 600, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20)).Disabled(disabled).Children(func() { AudioPlayer(st.Get, m.opts()) })
	})
}

func TestAudioPlayerPlayPause(t *testing.T) {
	st := ui.NewSignal(AudioState{Title: "Ave Mujica", Position: 30 * time.Second, Duration: 3 * time.Minute})
	var m mediaCalls
	tt := audioTester(t, st, &m, false)
	if err := tt.Click("Play"); err != nil {
		t.Fatal(err)
	}
	v := st.Peek()
	v.Playing = true
	st.Set(v)
	tt.Frame()
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	if m.play != 1 || m.pause != 1 {
		t.Fatalf("play %d pause %d", m.play, m.pause)
	}
	if !tt.HasText("0:30 / 3:00") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestAudioPlayerKeyboard(t *testing.T) {
	st := ui.NewSignal(AudioState{Title: "Ave Mujica", Position: 30 * time.Second, Duration: 3 * time.Minute})
	var m mediaCalls
	tt := audioTester(t, st, &m, false)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if len(m.seeks) != 1 || m.seeks[0] != 35*time.Second {
		t.Fatalf("seeks %v", m.seeks)
	}
	tt.Key(0, ui.KeySpace)
	if m.play != 1 {
		t.Fatalf("Space on the timeline: play %d", m.play)
	}
}

func TestAudioPlayerDisabled(t *testing.T) {
	st := ui.NewSignal(AudioState{Title: "Ave Mujica", Duration: time.Minute})
	var m mediaCalls
	tt := audioTester(t, st, &m, true)
	_ = tt.Click("Play")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	if m.play != 0 || len(m.seeks) != 0 {
		t.Fatalf("disabled player reported %+v", m)
	}
}

func TestAudioPlayerNeedsCallbacks(t *testing.T) {
	mediaPanics(t, "no callbacks", func() { AudioPlayer(func() AudioState { return AudioState{} }, AudioPlayerOptions{}) })
}

func TestAudioPlayerSnapshot(t *testing.T) {
	var m mediaCalls
	playing := ui.NewSignal(AudioState{Title: "Ave Mujica — Overture", Position: 72 * time.Second, Duration: 4 * time.Minute, Playing: true})
	idle := ui.NewSignal(AudioState{Title: "Imprisoned XII", Duration: 5 * time.Minute})
	snapshot(t, "audio_player", 560, 200, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			AudioPlayer(playing.Get, m.opts())
			AudioPlayer(idle.Get, m.opts())
		})
	})
}
