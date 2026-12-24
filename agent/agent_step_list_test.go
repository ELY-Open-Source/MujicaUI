package agent

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var agentStepsSample = []AgentStep{
	{ID: "plan", Title: "Read the guest list", State: AgentDone, Duration: 800 * time.Millisecond, Detail: "42 guests, 3 late."},
	{ID: "seat", Title: "Assign the seats", State: AgentFailed, Duration: 2 * time.Second, Detail: "Table 4 is over capacity."},
	{ID: "send", Title: "Send the invitations", State: AgentRunning},
	{ID: "log", Title: "Record the ledger", State: AgentPending},
}

type stepEvent struct{ Retry, Toggled string }

func stepTester(steps []AgentStep, opts AgentStepListOptions, got *[]stepEvent, disabled bool) *ui.Tester {
	opts.OnRetry = func(id string) { *got = append(*got, stepEvent{Retry: id}) }
	opts.OnToggle = func(id string) { *got = append(*got, stepEvent{Toggled: id}) }
	return ui.NewTester(view(func() {
		AgentStepList(steps, opts).Disabled(disabled)
	}), 600, 500)
}

func TestAgentStepListCurrentDetailRetry(t *testing.T) {
	var got []stepEvent
	tt := stepTester(agentStepsSample, AgentStepListOptions{Still: true}, &got, false)
	if !tt.HasText("Current") || !tt.HasText("Running") || !tt.HasText("800 ms") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if tt.HasText("Table 4 is over capacity.") {
		t.Fatal("detail shown while closed")
	}
	_ = tt.Click("Assign the seats")
	if len(got) != 1 || got[0].Toggled != "seat" || !tt.HasText("Table 4 is over capacity.") {
		t.Fatalf("toggle: %+v", got)
	}
	_ = tt.Click("Retry")
	if len(got) != 2 || got[1].Retry != "seat" {
		t.Fatalf("retry: %+v", got)
	}
}

func TestAgentStepListKeyboard(t *testing.T) {
	var got []stepEvent
	tt := stepTester(agentStepsSample, AgentStepListOptions{Still: true}, &got, false)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].Toggled != "plan" || !tt.HasText("42 guests, 3 late.") {
		t.Fatalf("Enter on the first step: %+v", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // past Assign the seats onto its Retry
	tt.Key(0, ui.KeyEnter)
	if len(got) != 2 || got[1].Retry != "seat" {
		t.Fatalf("arrows to Retry: %+v", got)
	}
}

func TestAgentStepListDisabled(t *testing.T) {
	var got []stepEvent
	tt := stepTester(agentStepsSample, AgentStepListOptions{Still: true}, &got, true)
	_ = tt.Click("Assign the seats")
	_ = tt.Click("Retry")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 0 {
		t.Fatalf("disabled list reported %+v", got)
	}
}

func TestAgentStepListRejectsDuplicateIDs(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	stepTester([]AgentStep{{ID: "a", Title: "x"}, {ID: "a", Title: "y"}}, AgentStepListOptions{}, nil, false)
}

func TestAgentStepListSnapshot(t *testing.T) {
	snapshot(t, "agent_step_list", 520, 340, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { AgentStepList(agentStepsSample, AgentStepListOptions{Still: true}) })
	})
}
