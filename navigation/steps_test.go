package navigation

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func stepsSample() []Step {
	return []Step{
		{ID: "account", Title: "Account", Clickable: true},
		{ID: "profile", Title: "Profile", Clickable: true},
		{ID: "payment", Title: "Payment"},
		{ID: "confirm", Title: "Confirm"},
	}
}

func TestStepsClickable(t *testing.T) {
	cur, changes := ui.NewSignal(2), 0
	tt := open(t, 700, 120, func() { Steps(cur, stepsSample(), StepsOptions{}).OnChange(func() { changes++ }) })
	_ = tt.Click("Confirm")
	if cur.Peek() != 2 || changes != 0 {
		t.Fatalf("non-clickable step chosen: %d", cur.Peek())
	}
	must(t, tt.Click("Account"))
	if cur.Peek() != 0 || changes != 1 {
		t.Fatalf("click: cur %d changes %d", cur.Peek(), changes)
	}
	keys(tt, ui.KeyRight, ui.KeyEnter)
	if cur.Peek() != 1 || changes != 2 {
		t.Fatalf("keyboard: cur %d changes %d", cur.Peek(), changes)
	}
	keys(tt, ui.KeyEnter)
	if changes != 2 {
		t.Fatalf("the current step chosen again: changes %d", changes)
	}
}

func TestStepsStatesNamed(t *testing.T) {
	cur, changes := ui.NewSignal(1), 0
	steps := stepsSample()
	steps[2].Error = true
	list := ui.NewSignalFunc(steps, nil)
	tt := open(t, 400, 400, func() { Steps(cur, list, StepsOptions{Vertical: true}).OnChange(func() { changes++ }) })
	named := func(names ...string) {
		t.Helper()
		for _, name := range names {
			if _, ok := tt.Find(name); !ok {
				t.Errorf("missing %q in %q", name, tt.Texts())
			}
		}
	}
	named("Step 1 of 4: Account, done", "Step 2 of 4: Profile, current", "Step 3 of 4: Payment, failed", "Step 4 of 4: Confirm, waiting")
	// All done: current past the last step.
	cur.Set(4)
	tt.Frame()
	named("Step 4 of 4: Confirm, done")
	cur.Set(1)
	list.Set(stepsSample()[1:])
	tt.Frame()
	named("Step 1 of 3: Profile, done", "Step 2 of 3: Payment, current", "Step 3 of 3: Confirm, waiting")
	if changes != 0 {
		t.Errorf("the app's own Set ran OnChange %d times", changes)
	}
}

// TestStepsKeepFocus adds steps on both sides of the focused one.
func TestStepsKeepFocus(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		two, cur := stepsSample()[:2], ui.NewSignal(1)
		list := ui.NewSignalFunc(two, nil)
		tt := open(t, 900, 500, func() { Steps(cur, list, StepsOptions{Vertical: vertical}) })
		keys(tt, ui.KeyTab, ui.KeyRight)
		list.Set(stepsSample())
		tt.Frame()
		if !tt.Focused("Step 2 of 4: Profile, current") {
			t.Errorf("vertical=%v: steps after the last one took its focus", vertical)
		}
		keys(tt, ui.KeyLeft)
		list.Set(append([]Step{{ID: "start", Title: "Start"}}, stepsSample()...))
		tt.Frame()
		keys(tt, ui.KeyEnter)
		if !tt.Focused("Step 2 of 5: Account, current") {
			t.Errorf("vertical=%v: a step before the first one took its focus: %q", vertical, tt.Texts())
		}
	}
}

func TestStepsInvalid(t *testing.T) {
	const lost, unnamed = "mujica: Steps current out of range", "mujica: Step needs a Title"
	view := func(cur int, steps []Step) func() {
		return func() { Steps(ui.NewSignal(cur), steps, StepsOptions{}) }
	}
	viewPanics(t, "mujica: Steps needs at least one step", view(0, nil))
	viewPanics(t, lost, view(5, stepsSample()))
	viewPanics(t, lost, view(-1, stepsSample()))
	viewPanics(t, unnamed, view(0, []Step{{ID: "a"}}))
	viewPanics(t, "mujica: Steps duplicate key a (keys must be unique)", view(0, []Step{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}))
	viewPanics(t, `mujica: Steps "Sign-up" requires non-nil current signal`, func() { Steps(nil, stepsSample(), StepsOptions{Label: "Sign-up"}) })
	viewPanics(t, "mujica: Steps requires non-nil steps", func() { Steps(ui.NewSignal(0), (*ui.Signal[[]Step])(nil), StepsOptions{}) })
	cur := ui.NewSignal(0)
	laterPanics(t, lost, cur, 5, func() { Steps(cur, stepsSample(), StepsOptions{}) })
}

func TestStepsSnapshot(t *testing.T) {
	snapshot(t, "steps", 640, 380, func() {
		steps := []Step{
			{ID: "account", Title: "Account", Description: "Name and seal"},
			{ID: "profile", Title: "Profile", Description: "Titles and house"},
			{ID: "payment", Title: "Payment", Description: "Treasury"},
			{ID: "confirm", Title: "Confirm"},
		}
		ui.Column().Style(s.Padding(16), s.Gap(24)).Children(func() {
			Steps(ui.NewSignal(2), steps, StepsOptions{})
			v := append([]Step(nil), steps...)
			v[2].Error = true
			v[2].Description = "The card was declined"
			Steps(ui.NewSignal(1), v, StepsOptions{Vertical: true})
		})
	})
}
