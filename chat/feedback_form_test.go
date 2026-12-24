package chat

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func feedbackSignal(v FeedbackValue) *ui.Signal[FeedbackValue] { return ui.NewSignalFunc(v, nil) }

func TestFeedbackFormReasonsAndSubmit(t *testing.T) {
	v, submitted, changes := feedbackSignal(FeedbackValue{}), 0, 0
	tt := chatTester(480, 420, func() {
		FeedbackForm(v, func() { submitted++ }, FeedbackFormOptions{Rating: func() FeedbackRating { return FeedbackDown }}).
			OnChange(func() { changes++ })
	})
	if !tt.HasText("What went wrong?") || !tt.HasText("Harmful or unsafe") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Incorrect")
	_ = tt.Click("Not helpful")
	_ = tt.Click("Incorrect")
	if !slices.Equal(v.Peek().Reasons, []string{"Not helpful"}) || changes != 3 {
		t.Fatalf("reasons %q changes %d", v.Peek().Reasons, changes)
	}
	_ = tt.Click("Tell us more (optional)")
	tt.Type("Wrong date")
	_ = tt.Click("Submit")
	if submitted != 1 || v.Peek().Comment != "Wrong date" || changes <= 3 {
		t.Fatalf("submit %d comment %q changes %d", submitted, v.Peek().Comment, changes)
	}
}

func TestFeedbackFormFollowsValue(t *testing.T) {
	v := feedbackSignal(FeedbackValue{})
	tt := chatTester(480, 420, func() { FeedbackForm(v, func() {}, FeedbackFormOptions{}) })
	v.Set(FeedbackValue{Reasons: []string{"Accurate"}, Comment: "From outside"})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("From outside") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFeedbackFormCancelAndUpReasons(t *testing.T) {
	cancelled := false
	tt := chatTester(480, 420, func() {
		FeedbackForm(feedbackSignal(FeedbackValue{}), func() {}, FeedbackFormOptions{Reasons: []string{"Elegant"}, OnCancel: func() { cancelled = true }})
	})
	if !tt.HasText("What did you like?") || !tt.HasText("Elegant") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	if !cancelled {
		t.Fatal("Escape did not cancel")
	}
}

func TestFeedbackFormBlocked(t *testing.T) {
	for _, tc := range []struct {
		name             string
		disabled, submit bool
	}{{"disabled", true, false}, {"submitting", false, true}} {
		v, submitted := feedbackSignal(FeedbackValue{}), false
		tt := chatTester(480, 420, func() {
			FeedbackForm(v, func() { submitted = true }, FeedbackFormOptions{Submitting: func() bool { return tc.submit }}).
				Disabled(func() bool { return tc.disabled })
		})
		_ = tt.Click("Accurate")
		_ = tt.Click("Submit")
		if submitted || len(v.Peek().Reasons) != 0 {
			t.Fatalf("%s: blocked form acted", tc.name)
		}
	}
}

func TestFeedbackFormSnapshot(t *testing.T) {
	snapshot(t, "feedback_form", 480, 300, func() {
		v := feedbackSignal(FeedbackValue{Reasons: []string{"Incorrect"}})
		ui.Column().Style(s.Padding(16)).Children(func() {
			FeedbackForm(v, func() {}, FeedbackFormOptions{Rating: func() FeedbackRating { return FeedbackDown }})
		})
	})
}

func TestChatNilArgumentPanics(t *testing.T) {
	mustPanic(t, "mujica: FeedbackForm needs a value", func() { render(func() { FeedbackForm(nil, func() {}, FeedbackFormOptions{}) }) })
	mustPanic(t, "mujica: FeedbackForm requires non-nil onSubmit", func() {
		render(func() { FeedbackForm(feedbackSignal(FeedbackValue{}), nil, FeedbackFormOptions{}) })
	})
	mustPanic(t, `mujica: ConversationList "History" requires non-nil selected`, func() {
		render(func() { ConversationList(nil, chatConversations(), ConversationListOptions{Label: "History"}, nil) })
	})
	mustPanic(t, "mujica: ConversationItem needs a conversation with an ID", func() {
		render(func() { ConversationItem(nil, ConversationItemOptions{}) })
	})
	mustPanic(t, "mujica: ConversationSearch requires non-nil onChoose", func() {
		render(func() {
			ConversationSearch(ui.NewSignal(""), []ConversationSearchHit{}, nil, ConversationSearchOptions{})
		})
	})
	mustPanic(t, `mujica: ConversationExport "T" requires non-nil onExport`, func() {
		render(func() {
			ConversationExport(&ConversationExportState{}, chatMessages(), nil, ConversationExportOptions{Title: "T"})
		})
	})
}
