package chat

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var welcomePrompts = []Suggestion{{ID: "ball", Text: "Plan a ball"}, {ID: "sonnet", Text: "Write a sonnet"}}

func TestWelcomeScreenGreetsAndChooses(t *testing.T) {
	input, got := ui.NewSignal(""), ""
	tt := open(t, 900, 600, func() {
		WelcomeScreen(WelcomeScreenOptions{Greeting: "Good evening", Subtitle: "How may I serve?", Cards: chatCards(),
			OnExample: func(ex string) { got = ex }, Prompts: func() { SuggestionChips(input, welcomePrompts[:1], SuggestionChipsOptions{}) }})
	})
	for _, s := range []string{"Good evening", "How may I serve?", "Research"} {
		if !tt.HasText(s) {
			t.Fatalf("%q missing from %q", s, tt.Texts())
		}
	}
	_ = tt.Click("“Explain the minuet”")
	if got != "Explain the minuet" {
		t.Fatalf("example %q", got)
	}
	_ = tt.Click("Plan a ball")
	if input.Peek() != "Plan a ball" {
		t.Fatalf("slot prompt left %q", input.Peek())
	}
}

func TestWelcomeScreenDisabled(t *testing.T) {
	got := ""
	tt := open(t, 900, 600, func() {
		WelcomeScreen(WelcomeScreenOptions{Greeting: "Hello", Cards: chatCards(), OnExample: func(ex string) { got = ex }}).Disabled(true)
	})
	_ = tt.Click("“Explain the minuet”")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got != "" {
		t.Fatalf("disabled screen chose %q", got)
	}
}

func TestWelcomeScreenNeedsGreeting(t *testing.T) {
	mustPanic(t, "mujica: WelcomeScreen needs a Greeting", func() {
		render(func() { WelcomeScreen(WelcomeScreenOptions{}) })
	})
}

func TestWelcomeScreenSnapshot(t *testing.T) {
	in := ui.NewSignal("")
	snapshot(t, "welcome_screen", 900, 420, func() {
		WelcomeScreen(WelcomeScreenOptions{Greeting: "Good afternoon", Subtitle: "How may I serve the court?", Cards: chatCards(),
			Prompts: func() { SuggestionChips(in, welcomePrompts, SuggestionChipsOptions{}) }})
	})
}
