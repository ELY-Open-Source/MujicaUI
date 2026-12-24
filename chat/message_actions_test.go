package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMessageActionsByRole(t *testing.T) {
	for role, want := range map[MessageRole][]string{
		MessageUser:      {"Copy", "Edit"},
		MessageAssistant: {"Copy", "Regenerate", "Good response", "Bad response", "Read aloud", "Share"},
		MessageSystem:    {"Copy"},
		MessageError:     {"Copy", "Regenerate"},
	} {
		tt := chatTester(400, 100, func() {
			MessageActions(role, func(MessageAction) {}, MessageActionsOptions{Feedback: ui.NewSignal(FeedbackNone)})
		})
		for _, name := range want {
			if _, ok := tt.Find(name); !ok {
				t.Errorf("role %v: missing %q", role, name)
			}
		}
		if _, ok := tt.Find("Edit"); ok != (role == MessageUser) {
			t.Errorf("role %v: edit shown %v", role, ok)
		}
	}
}

func TestMessageActionsChooseAndRate(t *testing.T) {
	fb := ui.NewSignal(FeedbackNone)
	var got []MessageAction
	changes := 0
	tt := chatTester(400, 100, func() {
		MessageActions(MessageAssistant, func(a MessageAction) { got = append(got, a) }, MessageActionsOptions{Feedback: fb}).
			OnChange(func() { changes++ })
	})
	_ = tt.Click("Regenerate")
	_ = tt.Click("Good response")
	if fb.Peek() != FeedbackLiked || changes != 1 {
		t.Fatalf("feedback %v changes %d after like", fb.Peek(), changes)
	}
	_ = tt.Click("Bad response")
	if fb.Peek() != FeedbackDisliked {
		t.Fatalf("feedback %v after dislike", fb.Peek())
	}
	_ = tt.Click("Bad response")
	if fb.Peek() != FeedbackNone {
		t.Fatalf("feedback %v after undoing dislike", fb.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	// Tab returns to the last focused action, Dislike; Right moves to Read aloud.
	want := []MessageAction{ActionRegenerate, ActionLike, ActionDislike, ActionDislike, ActionSpeak}
	if len(got) != len(want) {
		t.Fatalf("actions %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("actions %v, want %v", got, want)
		}
	}
}

func TestMessageActionsOutsideSet(t *testing.T) {
	fb := ui.NewSignal(FeedbackNone)
	acted, changes := 0, 0
	tt := chatTester(400, 100, func() {
		MessageActions(MessageAssistant, func(MessageAction) { acted++ }, MessageActionsOptions{Feedback: fb}).
			OnChange(func() { changes++ })
	})
	fb.Set(FeedbackLiked)
	tt.Frame()
	if acted != 0 || changes != 0 {
		t.Fatalf("outside Set acted %d changes %d", acted, changes)
	}
	// The like shows as on, so a click takes it back.
	_ = tt.Click("Good response")
	if fb.Peek() != FeedbackNone {
		t.Fatalf("feedback %v", fb.Peek())
	}
}

func TestMessageActionsHideRatingAndDisable(t *testing.T) {
	n := 0
	tt := chatTester(400, 100, func() {
		MessageActions(MessageAssistant, func(MessageAction) { n++ }, MessageActionsOptions{}).Disabled(func() bool { return true })
	})
	if _, ok := tt.Find("Good response"); ok {
		t.Fatal("rating shown without Feedback")
	}
	_ = tt.Click("Copy")
	if n != 0 {
		t.Fatal("disabled actions fired")
	}
	mustPanic(t, "mujica: MessageActions requires non-nil onAction", func() { render(func() { MessageActions(MessageUser, nil, MessageActionsOptions{}) }) })
}

func TestMessageActionsSnapshot(t *testing.T) {
	snapshot(t, "message_actions", 300, 70, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			MessageActions(MessageAssistant, func(MessageAction) {}, MessageActionsOptions{Feedback: ui.NewSignal(FeedbackLiked)})
		})
	})
}
