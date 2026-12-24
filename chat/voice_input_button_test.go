package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestVoiceInputButtonStartStopAndTime(t *testing.T) {
	recording, started := ui.NewSignal(false), ui.NewSignal(time.Time{})
	presses := 0
	var tt *ui.Tester
	tt = open(t, 300, 100, func() {
		VoiceInputButton(func() {
			presses++
			if recording.Peek() {
				recording.Set(false)
				return
			}
			started.Set(tt.Now().Add(-65 * time.Second))
			recording.Set(true)
		}, VoiceInputOptions{Recording: recording.Get, Started: started.Get})
	})
	_ = tt.Click("Start voice input")
	tt.Frame()
	if !recording.Peek() || !tt.HasText("1:05") {
		t.Fatalf("recording %v texts %q", recording.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if recording.Peek() || presses != 2 {
		t.Fatalf("stop: recording %v presses %d", recording.Peek(), presses)
	}
}

func TestVoiceInputButtonDeniedAndDisabled(t *testing.T) {
	off, presses := ui.NewSignal(false), 0
	tt := open(t, 400, 100, func() {
		VoiceInputButton(func() { presses++ }, VoiceInputOptions{Denied: func() bool { return true }}).Disabled(off)
	})
	if !tt.HasText("Microphone access denied") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Start voice input")
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Start voice input")
	if presses != 1 {
		t.Fatalf("presses %d, want 1 (retry once, then disabled)", presses)
	}
}

func TestVoiceInputButtonRecordingNeedsStart(t *testing.T) {
	mustPanic(t, "mujica: VoiceInputButton recording needs Started and no Denied", func() {
		render(func() { VoiceInputButton(func() {}, VoiceInputOptions{Recording: func() bool { return true }}) })
	})
}

func TestVoiceInputButtonSnapshot(t *testing.T) {
	yes := func() bool { return true }
	snapshot(t, "voice_input_button", 360, 170, func() {
		started := ui.Current().Now().Add(-12 * time.Second)
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			VoiceInputButton(func() {}, VoiceInputOptions{})
			VoiceInputButton(func() {}, VoiceInputOptions{Recording: yes, Started: func() time.Time { return started }})
			VoiceInputButton(func() {}, VoiceInputOptions{Denied: yes})
		})
	})
}
