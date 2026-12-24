package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSendButtonSendStopDisabled(t *testing.T) {
	streaming, disabled := ui.NewSignal(false), ui.NewSignal(false)
	sends, stops := 0, 0
	tt := open(t, 200, 100, func() {
		SendButton(func() { sends++ }, SendButtonOptions{Shortcut: "Enter", Streaming: streaming.Get, Disabled: disabled.Get, OnStop: func() { stops++ }})
	})
	_ = tt.Click("Send")
	streaming.Set(true)
	tt.Frame()
	_ = tt.Click("Stop generating")
	streaming.Set(false)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Send")
	streaming.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if sends != 1 || stops != 2 {
		t.Fatalf("sends %d stops %d (disabled blocks send, not stop)", sends, stops)
	}
}

func TestSendButtonSnapshot(t *testing.T) {
	on := func() bool { return true }
	snapshot(t, "send_button", 200, 70, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			SendButton(func() {}, SendButtonOptions{})
			SendButton(func() {}, SendButtonOptions{Streaming: on})
			SendButton(func() {}, SendButtonOptions{Disabled: on})
		})
	})
}
