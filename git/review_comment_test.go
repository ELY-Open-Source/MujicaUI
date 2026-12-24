package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func reviewSample() ReviewThread {
	return ReviewThread{File: "commit_graph.go", Line: 88, Messages: []ReviewMessage{
		{Author: "Uika", When: gitTestTime, Body: "Should merge lanes reuse the parent's color?"},
		{Author: "Sakiko", When: gitTestTime, Body: "Yes, the first parent keeps it."},
	}}
}

func TestReviewCommentReplyResolveReopen(t *testing.T) {
	thread := ui.NewSignalFunc(reviewSample(), nil)
	draft := ui.NewSignal("")
	changed := 0
	resolve := func(on bool) {
		t := thread.Peek()
		t.Resolved = on
		thread.Set(t)
	}
	var replies []string
	resolves, reopens := 0, 0
	tt := show(t, 600, 500, func() {
		ReviewComment(thread.Get, draft, ReviewCommentOptions{
			OnReply:   func(text string) { replies = append(replies, text) },
			OnResolve: func() { resolves++; resolve(true) },
			OnReopen:  func() { reopens++; resolve(false) },
		}).OnChange(func() { changed++ })
	})
	if !tt.HasText("commit_graph.go:88") || !tt.HasText("Yes, the first parent keeps it.") {
		t.Fatalf("thread: %q", tt.Texts())
	}
	_ = tt.Click("Reply")
	if len(replies) != 0 {
		t.Fatal("empty reply sent")
	}
	if err := tt.Click("Reply text"); err != nil {
		t.Fatal(err)
	}
	tt.Type("  Agreed.  ")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(replies) != 1 || replies[0] != "Agreed." || draft.Peek() != "" || changed == 0 {
		t.Fatalf("replies %q draft %q", replies, draft.Peek())
	}
	_ = tt.Click("Resolve")
	if resolves != 1 || !tt.HasText("Resolved") || tt.HasText("Reply text") {
		t.Fatalf("resolve: %d %q", resolves, tt.Texts())
	}
	_ = tt.Click("Reopen")
	if reopens != 1 || !tt.HasText("Reply") {
		t.Fatalf("reopen: %d", reopens)
	}
}

func TestReviewCommentDisabledAndInvalid(t *testing.T) {
	draft := ui.NewSignal("Text")
	acted := false
	tt := show(t, 600, 500, func() {
		ReviewComment(reviewSample, draft, ReviewCommentOptions{
			OnReply:   func(string) { acted = true },
			OnResolve: func() { acted = true },
		}).Disabled(true)
	})
	_ = tt.Click("Resolve")
	_ = tt.Click("Reply")
	if acted || draft.Peek() != "Text" {
		t.Fatal("disabled thread acted")
	}
	for _, th := range []ReviewThread{{Line: 1, Messages: reviewSample().Messages}, {File: "a", Messages: reviewSample().Messages}, {File: "a", Line: 1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", th)
				}
			}()
			render(func() {
				ReviewComment(func() ReviewThread { return th }, draft, ReviewCommentOptions{})
			})
		}()
	}
}

func TestReviewCommentFollowsDraft(t *testing.T) {
	draft := ui.NewSignal("")
	tt := show(t, 600, 500, func() { ReviewComment(reviewSample, draft, ReviewCommentOptions{}) })
	draft.Set("From outside")
	tt.Frame()
	if !tt.HasText("From outside") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestReviewCommentSnapshot(t *testing.T) {
	snapshot(t, "review_comment", 560, 420, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ReviewComment(reviewSample, ui.NewSignal(""), ReviewCommentOptions{})
		})
	})
}
