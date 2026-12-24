package feedback

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInterruptButtonDirectAndConfirmed(t *testing.T) {
	running, interrupting, confirm := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	stops := 0
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.DynamicOn(confirm.Get, func(ask bool) {
				InterruptButton(running, func() { stops++ }, InterruptButtonOptions{Confirm: ask, Interrupting: interrupting.Get})
			})
		})
	}, 400, 300)
	click(t, tt, "Stop")
	if stops != 1 {
		t.Fatalf("direct stop %d", stops)
	}
	confirm.Set(true)
	tt.Frame()
	_ = tt.Click("Stop")
	if stops != 1 || !tt.HasText("Stop the agent?") {
		t.Fatalf("confirm not asked: %q", tt.Texts())
	}
	_ = tt.Click("Keep running")
	tt.Frame()
	if stops != 1 || tt.HasText("Stop the agent?") {
		t.Fatal("cancel interrupted")
	}
	_ = tt.Click("Stop")
	tt.Key(0, ui.KeyTab) // Danger focuses Cancel first; Tab reaches Stop
	tt.Key(0, ui.KeyEnter)
	if stops != 2 {
		t.Fatalf("confirmed stop %d: %q", stops, tt.Texts())
	}
	interrupting.Set(true)
	tt.Frame()
	_ = tt.Click("Stopping")
	if stops != 2 || !tt.HasText("Stopping") {
		t.Fatalf("interrupting: stops %d %q", stops, tt.Texts())
	}
	interrupting.Set(false)
	running.Set(false)
	tt.Frame()
	_ = tt.Click("Stop")
	if stops != 2 {
		t.Fatal("idle button interrupted")
	}
}

func TestInterruptButtonInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.Render(used(func() {
		InterruptButton(false, func() {}, InterruptButtonOptions{Interrupting: func() bool { return true }})
	}), 100, 50, 1)
}

func TestInterruptButtonSnapshot(t *testing.T) {
	snapshot(t, "interrupt_button", 460, 90, func() {
		ui.Row().Style(s.Padding(20), s.Gap(12)).Children(func() {
			InterruptButton(true, func() {}, InterruptButtonOptions{})
			InterruptButton(true, func() {}, InterruptButtonOptions{Interrupting: func() bool { return true }})
			InterruptButton(false, func() {}, InterruptButtonOptions{Label: "Cancel run"})
		})
	})
}

func TestInterruptButtonAncestorDisabledClosesConfirmation(t *testing.T) {
	disabled := ui.NewSignal(false)
	stops := 0
	tt := motionFrames(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			InterruptButton(true, func() { stops++ }, InterruptButtonOptions{Confirm: true})
		})
	}, 400, 300)
	_ = tt.Click("Stop")
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Stop the agent?") || stops != 0 {
		t.Fatal("disabled confirmation retained")
	}
	_ = tt.Click("Stop")
	tt.Key(0, ui.KeyEnter)
	if stops != 0 {
		t.Fatal("disabled interrupt delivered")
	}
}
