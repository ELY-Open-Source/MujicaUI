package agent

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAgentProgressValueAndAction(t *testing.T) {
	value, action := ui.NewSignal(0.25), ui.NewSignal("Reading ledger.md")
	tt := ui.NewTester(view(func() {
		AgentProgress(value, AgentProgressOptions{Action: action.Get, Still: true})
	}), 400, 200)
	if !tt.HasText("25%") || !tt.HasText("Reading ledger.md") || !tt.HasText("Progress") {
		t.Fatalf("texts %q", tt.Texts())
	}
	value.Set(0.8)
	action.Set("Writing summary.md")
	tt.Frame()
	if !tt.HasText("80%") || !tt.HasText("Writing summary.md") || tt.HasText("Reading ledger.md") {
		t.Fatalf("update: %q", tt.Texts())
	}
}

func TestAgentProgressIndeterminate(t *testing.T) {
	tt := ui.NewTester(view(func() {
		AgentProgress(ui.NewSignal(0.0), AgentProgressOptions{Label: "Research", Indeterminate: func() bool { return true }, Still: true})
	}), 400, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if tt.HasText("0%") || !tt.HasText("Research") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestAgentProgressRejectsOutOfRange(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.NewTester(view(func() {
		AgentProgress(ui.NewSignal(1.5), AgentProgressOptions{})
	}), 200, 100)
}

func TestAgentProgressSnapshot(t *testing.T) {
	snapshot(t, "agent_progress", 420, 110, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			AgentProgress(ui.NewSignal(0.62), AgentProgressOptions{Label: "Preparing the ball", Action: func() string { return "Writing the seating chart" }})
		})
	})
}
