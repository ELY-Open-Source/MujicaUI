package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestQuotedTextAndStrip(t *testing.T) {
	if got := QuoteStrip("> a\n>b\n> > c"); got != "a\nb\n> c" {
		t.Fatalf("strip %q", got)
	}
	open, text := ui.NewSignal(false), ui.NewSignal("> first\n> second")
	changes := 0
	tt := mediaOpen(t, 400, 200, func() { QuotedText(text, open).OnChange(func() { changes++ }) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || changes != 1 || !tt.HasText("first\nsecond") || !tt.HasText("Hide quoted text") {
		t.Fatalf("not expanded: %v", tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	if open.Peek() || changes != 2 {
		t.Fatal("Space did not fold")
	}
	open.Set(true)
	text.Set("> third")
	tt.Frame()
	if !tt.HasText("third") || !tt.HasText("Hide quoted text") || changes != 2 {
		t.Fatalf("outside set not shown: %v", tt.Texts())
	}
	mediaPanics(t, "mujica: QuotedText requires non-nil open", func() { QuotedText("x", nil) })
}

func TestQuotedTextSnapshot(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(true)
	snapshot(t, "quoted_text", 420, 180, func() {
		ui.Column().Style(s.Padding(20), s.Gap(8)).Children(func() {
			QuotedText("> Can you send the score?\n> Thanks", a)
			QuotedText("> Rehearsal moves to nine.\n> Bring the masks.", b)
		})
	})
}

func TestQuotedTextSingleLineCopy(t *testing.T) {
	open := ui.NewSignal(false)
	tt := mediaOpen(t, 400, 200, func() { QuotedText("> One line", open) })
	if !tt.HasText("Show quoted text (1 line)") {
		t.Fatal("singular quote label missing")
	}
}
