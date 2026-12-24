package agent

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAgentStatusWords(t *testing.T) {
	states := []AgentState{AgentPlanning, AgentRunning, AgentWaiting, AgentDone, AgentFailed}
	tt := ui.NewTester(view(func() {
		for _, s := range states {
			AgentStatus(func() AgentState { return s }, AgentStatusOptions{Still: true})
		}
		AgentStatus(func() AgentState { return AgentRunning }, AgentStatusOptions{Label: "Writing the report", Still: true})
	}), 400, 400)
	for _, w := range []string{"Planning", "Running", "Waiting", "Done", "Failed", "Writing the report"} {
		if !tt.HasText(w) {
			t.Fatalf("missing %q in %q", w, tt.Texts())
		}
	}
}

func TestAgentStatusAnimationStopsWhenStill(t *testing.T) {
	running := func() AgentState { return AgentRunning }
	shot := func(still bool) (string, string) {
		tt := ui.NewTester(view(func() {
			AgentStatus(running, AgentStatusOptions{Still: still})
		}), 300, 100)
		tt.Frame()
		a := string(tt.Image().Pix)
		tt.Advance(80 * time.Millisecond)
		return a, string(tt.Image().Pix)
	}
	if a, b := shot(false); a == b {
		t.Fatal("running status did not animate")
	}
	if a, b := shot(true); a != b {
		t.Fatal("still status kept moving")
	}
}

func TestAgentStatusFollowsState(t *testing.T) {
	state := ui.NewSignal(AgentPlanning)
	tt := ui.NewTester(view(func() { AgentStatus(state.Get, AgentStatusOptions{Still: true}) }), 300, 100)
	state.Set(AgentDone)
	tt.Frame()
	if !tt.HasText("Done") || tt.HasText("Planning") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestAgentStatusRejectsUnknownState(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.NewTester(view(func() {
		AgentStatus(func() AgentState { return AgentState(42) }, AgentStatusOptions{})
	}), 200, 100)
}

func TestAgentStatusSnapshot(t *testing.T) {
	snapshot(t, "agent_status", 480, 120, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, s := range []AgentState{AgentPlanning, AgentRunning, AgentWaiting, AgentDone, AgentFailed} {
				AgentStatus(func() AgentState { return s }, AgentStatusOptions{})
			}
		})
	})
}
