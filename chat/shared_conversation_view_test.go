package chat

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSharedConversationViewShowsAndCopies(t *testing.T) {
	copies := 0
	tt := chatTester(560, 460, func() {
		SharedConversationView(chatMessages(), func() { copies++ }, SharedConversationViewOptions{Title: "Banquet seating", SharedBy: "Lady Ann", SharedAt: chatNow})
	})
	for _, want := range []string{"Banquet seating", "Shared by Lady Ann", "Read only", "You", "Assistant", "Lady Ann", "And the musicians?"} {
		if !tt.HasText(want) {
			t.Errorf("%q missing from %q", want, tt.Texts())
		}
	}
	_ = tt.Click("Copy link")
	tt.Key(0, ui.KeyEnter)
	if copies != 2 {
		t.Fatalf("copies %d", copies)
	}
}

func TestSharedConversationViewVirtualizes(t *testing.T) {
	msgs := make([]SessionMessage, 100000)
	for i := range msgs {
		msgs[i] = SessionMessage{Role: SessionRole(i % 2), Text: fmt.Sprintf("Message %d", i)}
	}
	tt := chatTester(560, 460, func() {
		SharedConversationView(msgs, func() {}, SharedConversationViewOptions{Title: "Long"})
	})
	if n := len(tt.Texts()); n > 80 {
		t.Fatalf("built %d texts for 100000 messages", n)
	}
}

func TestSharedConversationViewDisabledAndChecks(t *testing.T) {
	copies := 0
	tt := chatTester(560, 460, func() {
		SharedConversationView(chatMessages(), func() { copies++ }, SharedConversationViewOptions{Title: "T"}).Disabled(true)
	})
	_ = tt.Click("Copy link")
	if copies != 0 || !tt.HasText("Shared by someone") {
		t.Fatalf("copies %d texts %q", copies, tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a missing title")
		}
	}()
	render(func() { SharedConversationView([]SessionMessage(nil), func() {}, SharedConversationViewOptions{}) })
}

func TestSharedConversationViewSnapshot(t *testing.T) {
	snapshot(t, "shared_conversation_view", 560, 380, func() {
		ui.Column().Style(s.Padding(16), s.Height(380)).Children(func() {
			SharedConversationView(chatMessages(), func() {}, SharedConversationViewOptions{Title: "Banquet seating", SharedBy: "Lady Ann", SharedAt: ui.Current().Now()})
		})
	})
}
