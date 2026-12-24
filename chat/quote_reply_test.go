package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestQuoteReplyJumpsAndFlattensExcerpt(t *testing.T) {
	jumps, off := 0, ui.NewSignal(false)
	tt := open(t, 400, 200, func() {
		ui.Column().Disabled(off).Children(func() {
			QuoteReply("Marie", "Let them\n  eat cake.", func() { jumps++ })
		})
	})
	if !tt.HasText("Let them eat cake.") {
		t.Fatalf("excerpt %q", tt.Texts())
	}
	_ = tt.Click("Reply to Marie: Let them eat cake.")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if jumps != 2 {
		t.Fatalf("jumps %d", jumps)
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Reply to Marie: Let them eat cake.")
	if jumps != 2 {
		t.Fatal("disabled quote jumped")
	}
}

func TestQuoteReplyNeedsAuthor(t *testing.T) {
	mustPanic(t, "mujica: QuoteReply needs an author", func() {
		render(func() { QuoteReply("", "x", func() {}) })
	})
	mustPanic(t, `mujica: QuoteReply "Marie" requires non-nil onJump`, func() {
		render(func() { QuoteReply("Marie", "x", nil) })
	})
}

func TestQuoteReplySnapshot(t *testing.T) {
	snapshot(t, "quote_reply", 420, 70, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			QuoteReply("Herald", "The ball begins at nine in the Hall of Mirrors, and every guest must arrive by the east door.", func() {})
		})
	})
}
