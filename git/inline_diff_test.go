package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInlineDiffNamesAndShowsBothLines(t *testing.T) {
	tt := show(t, 600, 120, func() {
		InlineDiff("The court meets at noon", "The court meets at dusk", InlineDiffOptions{})
	})
	if _, ok := tt.Find("Old: The court meets at noon"); !ok {
		t.Fatalf("old line: %q", tt.Texts())
	}
	if _, ok := tt.Find("New: The court meets at dusk"); !ok {
		t.Fatalf("new line: %q", tt.Texts())
	}
}

func TestInlineDiffFollowsText(t *testing.T) {
	to := ui.NewSignal("a c")
	tt := show(t, 300, 100, func() { InlineDiff("a b", to, InlineDiffOptions{Mono: true}) })
	made := tt.Remakes()
	tt.Frame()
	if len(tt.Remakes()) != len(made) {
		t.Fatal("word diff remade without a change")
	}
	to.Set("a d")
	tt.Frame()
	if _, ok := tt.Find("New: a d"); !ok {
		t.Fatalf("new text not diffed: %q", tt.Texts())
	}
}

func TestInlineDiffSnapshot(t *testing.T) {
	snapshot(t, "inline_diff", 560, 200, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			InlineDiff("The court meets at noon in the east hall.", "The council meets at dusk in the east hall.", InlineDiffOptions{})
			InlineDiff("return a + b", "return a - total", InlineDiffOptions{Mono: true})
		})
	})
}
