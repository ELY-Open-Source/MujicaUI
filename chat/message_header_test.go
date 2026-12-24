package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMessageHeaderFieldsAndStatus(t *testing.T) {
	at := time.Date(2026, 3, 1, 14, 5, 0, 0, time.UTC)
	ran := 0
	for status, want := range map[MessageStatus]string{
		MessageSending: "Sending", MessageStreaming: "Generating", MessageSent: "Sent", MessageFailed: "Failed",
	} {
		ran++
		now := ui.NewSignal(MessageNoStatus)
		tt := open(t, 400, 100, func() { MessageHeader(MessageHeaderOptions{Model: "claude", Time: at, Status: now.Get}) })
		now.Set(status)
		tt.Frame()
		for _, s := range []string{"claude", "14:05", want} {
			if !tt.HasText(s) {
				t.Errorf("status %v: missing %q in %q", status, s, tt.Texts())
			}
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
	tt := open(t, 400, 100, func() { MessageHeader(MessageHeaderOptions{}) })
	if len(tt.Texts()) != 0 {
		t.Fatalf("zero header shows %q", tt.Texts())
	}
}

func TestMessageHeaderUnknownStatus(t *testing.T) {
	mustPanic(t, "mujica: unknown MessageStatus", func() {
		render(func() { MessageHeader(MessageHeaderOptions{Status: func() MessageStatus { return 99 }}) })
	})
}

func TestMessageHeaderSnapshot(t *testing.T) {
	at := time.Date(2026, 3, 1, 21, 30, 0, 0, time.UTC)
	snapshot(t, "message_header", 360, 150, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			for _, st := range []MessageStatus{MessageSending, MessageStreaming, MessageSent, MessageFailed} {
				MessageHeader(MessageHeaderOptions{Model: "herald-2", Time: at, Status: func() MessageStatus { return st }})
			}
		})
	})
}
