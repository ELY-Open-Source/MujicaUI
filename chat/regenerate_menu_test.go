package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func regenerateTester(opts RegenerateMenuOptions, got *[]RegenerateChoice) *ui.Tester {
	return chatTester(500, 420, func() {
		RegenerateMenu(func(ch RegenerateChoice) { *got = append(*got, ch) }, opts)
	})
}

func TestRegenerateMenuChoices(t *testing.T) {
	var got []RegenerateChoice
	tt := regenerateTester(RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"}, &got)
	_ = tt.Click("Regenerate")
	_ = tt.Click("Try again")
	_ = tt.Click("Regenerate")
	_ = tt.Click("Shorter")
	if len(got) != 2 || got[0].Kind != RegenerateAgain || got[1] != (RegenerateChoice{Kind: RegenerateVariant, Variant: "Shorter"}) {
		t.Fatalf("choices %+v", got)
	}
	_ = tt.Click("Regenerate")
	_ = tt.Click("Try another model")
	if tt.HasText("Opus") || !tt.HasText("Sonnet") {
		t.Fatalf("model submenu %q", tt.Texts())
	}
	_ = tt.Click("Sonnet")
	if len(got) != 3 || got[2] != (RegenerateChoice{Kind: RegenerateModel, Model: "Sonnet"}) {
		t.Fatalf("choices %+v", got)
	}
}

func TestRegenerateMenuKeyboardAndVariants(t *testing.T) {
	var got []RegenerateChoice
	tt := regenerateTester(RegenerateMenuOptions{Variants: []string{"In verse"}}, &got)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].Kind != RegenerateAgain {
		t.Fatalf("keys chose %+v", got)
	}
	_ = tt.Click("Regenerate")
	if !tt.HasText("In verse") || tt.HasText("Longer") {
		t.Fatalf("variants %q", tt.Texts())
	}
}

func TestRegenerateMenuDisabled(t *testing.T) {
	var got []RegenerateChoice
	tt := chatTester(500, 420, func() {
		RegenerateMenu(func(ch RegenerateChoice) { got = append(got, ch) }, RegenerateMenuOptions{}).Disabled(func() bool { return true })
	})
	_ = tt.Click("Regenerate")
	_ = tt.Click("Try again")
	if len(got) != 0 || tt.HasText("Try again") {
		t.Fatalf("disabled menu chose %+v", got)
	}
	mustPanic(t, "mujica: RegenerateMenu requires non-nil onChoose", func() { render(func() { RegenerateMenu(nil, RegenerateMenuOptions{}) }) })
}

func TestRegenerateMenuSnapshot(t *testing.T) {
	snapshotAfter(t, "regenerate_menu", 360, 330, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			RegenerateMenu(func(RegenerateChoice) {}, RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"})
		})
	}, func(tt *ui.Tester) { _ = tt.Click("Regenerate") })
}
