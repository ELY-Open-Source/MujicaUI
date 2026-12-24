package account

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestFeedbackWidgetValidatesSubmitsOnce(t *testing.T) {
	var s FeedbackWidgetState
	var sent []Feedback
	attached, edits := false, 0
	tt := accountTester(t, 500, 500, func() {
		FeedbackWidget(&s, func(f Feedback) { sent = append(sent, f) },
			FeedbackWidgetOptions{Attachments: func() { attached = true; ui.Text("screenshot slot") }}).OnChange(func() { edits++ })
	})
	if !attached || !tt.HasText("screenshot slot") {
		t.Fatal("attachment slot not built")
	}
	_ = tt.Click("Idea")
	if edits != 1 {
		t.Fatalf("kind edit: %d changes", edits)
	}
	_ = tt.Click("Message")
	tt.Type("short")
	_ = tt.Click("Send feedback")
	if len(sent) != 0 || !tt.HasText("Write at least 10 characters.") {
		t.Fatalf("short sent: %q", tt.Texts())
	}
	_ = tt.Click("Message")
	tt.Type(" but now long enough")
	_ = tt.Click("Send feedback")
	_ = tt.Click("Send feedback")
	if len(sent) != 1 || sent[0].Kind != FeedbackIdea || sent[0].Text != "short but now long enough" {
		t.Fatalf("sent %+v", sent)
	}
	s.EndSubmit("")
	tt.Frame()
	if s.Draft.Text.Peek() != "" {
		t.Fatal("sent draft kept")
	}
	before := edits
	s.Draft.Text.Set("set from outside")
	tt.Frame()
	if !tt.HasText("set from outside") || edits != before {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestFeedbackWidgetDisabled(t *testing.T) {
	s := draft(FeedbackBug, "A long enough message.")
	sent := 0
	tt := accountTester(t, 500, 500, func() {
		FeedbackWidget(s, func(Feedback) { sent++ }, FeedbackWidgetOptions{}).Disabled(true)
	})
	_ = tt.Click("Bug")
	_ = tt.Click("Praise")
	_ = tt.Click("Send feedback")
	if sent != 0 || s.Draft.Kind.Peek() != FeedbackBug {
		t.Fatal("disabled widget acted")
	}
}

func TestFeedbackWidgetSnapshot(t *testing.T) {
	st := draft(FeedbackBug, "The ticker stutters on resize.")
	snapshot(t, "feedback_widget", 460, 400, func() {
		padded(func() {
			FeedbackWidget(st, func(Feedback) {}, FeedbackWidgetOptions{Attachments: func() {
				input.Button("Attach screenshot", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			}})
		})
	})
}

func TestFeedbackWidgetPendingFreezesDraftAndAttachments(t *testing.T) {
	s := draft(FeedbackIdea, "A long enough message.")
	attachments := 0
	tt := accountTester(t, 500, 500, func() {
		FeedbackWidget(s, func(Feedback) {}, FeedbackWidgetOptions{Attachments: func() {
			input.Button("Attach", func() { attachments++ }, input.ButtonOptions{})
		}})
	})
	if err := tt.Click("Send feedback"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Praise"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("modified")
	if err := tt.Click("Attach"); err != nil {
		t.Fatal(err)
	}
	if s.Draft.Kind.Peek() != FeedbackIdea || s.Draft.Text.Peek() != "A long enough message." || attachments != 0 {
		t.Fatal("pending feedback changes its draft or attachments")
	}
}

func TestFeedbackWidgetFailurePreservesDraftAndInvalidLength(t *testing.T) {
	s := draft(FeedbackIdea, "A long enough message.")
	tt := accountTester(t, 600, 500, func() { FeedbackWidget(s, func(Feedback) {}, FeedbackWidgetOptions{}) })
	if err := tt.Click("Send feedback"); err != nil {
		t.Fatal(err)
	}
	s.EndSubmit("Send failed.")
	tt.Frame()
	if s.Draft.Text.Peek() != "A long enough message." || !tt.HasText("Send failed.") {
		t.Fatal("failed feedback loses its draft or message")
	}
	accountPanics(t, func() { FeedbackWidget(s, func(Feedback) {}, FeedbackWidgetOptions{MinLength: 2001}) })
}

func TestFeedbackWidgetDisabledKeepsFormState(t *testing.T) {
	s := draft(FeedbackBug, "A long enough message.")
	s.Form.Submit()
	sent := 0
	tt := accountTester(t, 600, 500, func() { FeedbackWidget(s, func(Feedback) { sent++ }, FeedbackWidgetOptions{}).Disabled(true) })
	tt.Frame()
	if s.Form.Submitting() || sent != 0 || s.Draft.Text.Peek() != "A long enough message." {
		t.Fatal("disabled widget submits")
	}
}

func draft(kind FeedbackKind, text string) *FeedbackWidgetState {
	s := &FeedbackWidgetState{}
	s.Draft.Kind.Set(kind)
	s.Draft.Text.Set(text)
	return s
}
