package account

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func coachmarkView(open *ui.Signal[bool], step *ui.Signal[int], opts CoachmarkOptions) {
	var a, b ui.Element
	ui.Row().Style(s.Gap(40), s.Padding(20)).Children(func() {
		a = input.Button("Compose", func() {}, input.ButtonOptions{})
		b = input.Button("Archive", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	})
	Coachmark(open, step, []CoachmarkStep{
		{Anchor: a, Title: "Write here", Body: "Start a new letter."},
		{Anchor: b, Title: "Keep it tidy", Body: "Archive finished threads."},
	}, opts)
}

func TestCoachmarkStepsAndEscape(t *testing.T) {
	open, step := ui.NewSignal(true), ui.NewSignal(0)
	done, dismissed := 0, 0
	tt := accountTester(t, 600, 400, func() {
		coachmarkView(open, step, CoachmarkOptions{
			OnAction: func(id string) {
				if id == CoachmarkDone {
					done++
				}
			},
			OnClose: func() { dismissed++ },
		})
	})
	tt.Frame()
	if !tt.HasText("Write here") || !tt.HasText("1 of 2") {
		t.Fatalf("first: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if step.Peek() != 1 || !tt.HasText("Keep it tidy") {
		t.Fatalf("next: %d", step.Peek())
	}
	_ = tt.Click("Done")
	if done != 1 || open.Peek() {
		t.Fatal("done not reported")
	}
	step.Set(0)
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || dismissed != 1 || done != 1 {
		t.Fatalf("escape: open %v dismissed %d", open.Peek(), dismissed)
	}
}

func TestCoachmarkSnapshot(t *testing.T) {
	snapshot(t, "coachmark", 420, 230, func() {
		coachmarkView(ui.NewSignal(true), ui.NewSignal(0), CoachmarkOptions{})
	})
}

func TestCoachmarkDisabledAnchorCloses(t *testing.T) {
	open, step, disabled := ui.NewSignal(true), ui.NewSignal(0), ui.NewSignal(false)
	closed := 0
	tt := accountTester(t, 600, 400, func() {
		a := input.Button("Compose", func() {}, input.ButtonOptions{}).Disabled(disabled.Get)
		Coachmark(open, step, []CoachmarkStep{{Anchor: a, Title: "Write here"}}, CoachmarkOptions{OnClose: func() { closed++ }})
	})
	disabled.Set(true)
	tt.Frame()
	if open.Peek() || closed != 0 || tt.HasText("Write here") {
		t.Fatal("disabled anchor retains coachmark")
	}
}

func TestCoachmarkInvalidStep(t *testing.T) {
	open, step := ui.NewSignal(true), ui.NewSignal(1)
	accountPanics(t, func() { Coachmark(open, step, []CoachmarkStep{{Title: "Only step"}}, CoachmarkOptions{}) })
}
