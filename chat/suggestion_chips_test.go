package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chipTexts = []Suggestion{{ID: "ball", Text: "Plan a ball"}, {ID: "sonnet", Text: "Write a sonnet"}, {ID: "minuet", Text: "Explain the minuet"}}

func TestSuggestionChipsFill(t *testing.T) {
	input, changes, sends := ui.NewSignal("draft"), 0, 0
	var field ui.Element
	tt := open(t, 500, 200, func() {
		SuggestionChips(input, chipTexts, SuggestionChipsOptions{Label: "Suggestions", OnSend: func(string) { sends++ }}).OnChange(func() { changes++ })
		field = ui.Text(input)
	})
	_ = tt.Click("Write a sonnet")
	if input.Peek() != "Write a sonnet" || sends != 0 || changes != 1 {
		t.Fatalf("input %q sends %d changes %d", input.Peek(), sends, changes)
	}
	input.Set("outside")
	tt.Frame()
	if !field.Valid() || !tt.HasText("outside") || changes != 1 {
		t.Fatalf("outside set: %q changes %d", tt.Texts(), changes)
	}
}

func TestSuggestionChipsSendAndKeys(t *testing.T) {
	input, got := ui.NewSignal("draft"), ""
	tt := open(t, 500, 200, func() {
		SuggestionChips(input, chipTexts, SuggestionChipsOptions{Send: true, OnSend: func(text string) { got = text }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if got != "Explain the minuet" || input.Peek() != "draft" {
		t.Fatalf("chose %q input %q", got, input.Peek())
	}
}

func TestSuggestionChipsDisabled(t *testing.T) {
	input := ui.NewSignal("")
	tt := open(t, 500, 200, func() { SuggestionChips(input, chipTexts, SuggestionChipsOptions{}).Disabled(true) })
	_ = tt.Click("Plan a ball")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if input.Peek() != "" {
		t.Fatalf("disabled chips filled %q", input.Peek())
	}
}

func TestSuggestionChipsRejectEmpty(t *testing.T) {
	mustPanic(t, "mujica: SuggestionChips with an empty suggestion", func() {
		render(func() { SuggestionChips(ui.NewSignal(""), []Suggestion{{ID: "a"}}, SuggestionChipsOptions{}) })
	})
}

func TestSuggestionChipsSnapshot(t *testing.T) {
	in := ui.NewSignal("")
	snapshot(t, "suggestion_chips", 520, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			SuggestionChips(in, chipTexts, SuggestionChipsOptions{})
			SuggestionChips(in, chipTexts[:2], SuggestionChipsOptions{Send: true, OnSend: func(string) {}}).Disabled(true)
		})
	})
}
