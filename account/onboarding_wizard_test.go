package account

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestOnboardingWizardStepsSkipFinish(t *testing.T) {
	step, name := ui.NewSignal(0), ui.NewSignal("")
	var finished, skipped, edits int
	steps := []WizardStep{
		{ID: "welcome", Title: "Welcome", Description: "A short tour."},
		{ID: "name", Title: "Your name", Ready: func() bool { return name.Get() != "" }},
		{ID: "done", Title: "Done"},
	}
	tt := accountTester(t, 600, 500, func() {
		steps[1].Content = func() { input.TextInput(name, input.TextInputOptions{Label: "Name"}) }
		OnboardingWizard(step, steps, OnboardingWizardOptions{OnFinish: func() { finished++ }, OnSkip: func() { skipped++ }}).
			OnChange(func() { edits++ })
	})
	if !tt.HasText("Step 1 of 3") || !tt.Focused("Next") {
		t.Fatalf("first step: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Next")
	if step.Peek() != 1 || edits != 1 {
		t.Fatalf("not ready but moved: %d", step.Peek())
	}
	_ = tt.Click("Name")
	tt.Type("Sakiko")
	_ = tt.Click("Next")
	_ = tt.Click("Back")
	_ = tt.Click("Next")
	if step.Peek() != 2 || tt.HasText("Skip") {
		t.Fatalf("step %d", step.Peek())
	}
	_ = tt.Click("Finish")
	if finished != 1 || skipped != 0 {
		t.Fatalf("finished %d", finished)
	}
	step.Set(0)
	tt.Frame()
	if !tt.HasText("Step 1 of 3") {
		t.Fatalf("outside set: %q", tt.Texts())
	}
	_ = tt.Click("Skip")
	if skipped != 1 {
		t.Fatal("skip not reported")
	}
}

func TestOnboardingWizardSnapshot(t *testing.T) {
	snapshot(t, "onboarding_wizard", 580, 330, func() {
		step := ui.NewSignal(1)
		padded(func() {
			OnboardingWizard(step, []WizardStep{{ID: "a", Title: "Welcome"}, {ID: "b", Title: "Pick a theme", Description: "You can change it later in Settings."}, {ID: "c", Title: "Done"}}, OnboardingWizardOptions{})
		})
	})
}

func TestOnboardingWizardDisabledAndSingleStep(t *testing.T) {
	step, done := ui.NewSignal(0), 0
	disabled := ui.NewSignal(true)
	tt := accountTester(t, 600, 500, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			OnboardingWizard(step, []WizardStep{{Title: "Only step"}}, OnboardingWizardOptions{NoSkip: true, OnFinish: func() { done++ }})
		})
	})
	if err := tt.Click("Finish"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if done != 0 || step.Peek() != 0 || tt.HasText("Skip") || tt.HasText("Back") {
		t.Fatal("disabled single step acts")
	}
	disabled.Set(false)
	tt.Frame()
	if err := tt.Click("Finish"); err != nil {
		t.Fatal(err)
	}
	if done != 1 {
		t.Fatal("single step cannot finish")
	}
	bad := ui.NewSignal(1)
	accountPanics(t, func() {
		OnboardingWizard(bad, []WizardStep{{Title: "Only step"}}, OnboardingWizardOptions{})
	})
}
