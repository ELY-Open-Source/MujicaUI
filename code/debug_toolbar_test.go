package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func debugTester(t *testing.T, state *ui.Signal[DebugState], disabled bool, got *[]DebugAction) *ui.Tester {
	t.Helper()
	return open(t, 480, 120, func() {
		DebugToolbar(state.Get, func(a DebugAction) { *got = append(*got, a) }).Disabled(disabled)
	})
}

func TestDebugEnabledRules(t *testing.T) {
	cases := []struct {
		state DebugState
		on    []DebugAction
	}{
		{DebugStopped, []DebugAction{DebugContinue}},
		{DebugRunning, []DebugAction{DebugPause, DebugRestart, DebugStop}},
		{DebugPaused, []DebugAction{DebugContinue, DebugStepOver, DebugStepInto, DebugStepOut, DebugRestart, DebugStop}},
	}
	for _, tc := range cases {
		n := 0
		for a := DebugContinue; a <= DebugStop; a++ {
			if DebugEnabled(tc.state, a) {
				n++
			}
		}
		if n != len(tc.on) {
			t.Fatalf("state %d enables %d actions, want %d", tc.state, n, len(tc.on))
		}
		for _, a := range tc.on {
			if !DebugEnabled(tc.state, a) {
				t.Fatalf("state %d disables %d", tc.state, a)
			}
		}
	}
}

func TestDebugToolbarClicksFollowState(t *testing.T) {
	state := ui.NewSignal(DebugPaused)
	var got []DebugAction
	tt := debugTester(t, state, false, &got)
	for _, name := range []string{"Step over", "Step into", "Step out", "Continue"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	want := []DebugAction{DebugStepOver, DebugStepInto, DebugStepOut, DebugContinue}
	if len(got) != 4 || got[0] != want[0] || got[3] != want[3] {
		t.Fatalf("actions %v", got)
	}
	state.Set(DebugRunning)
	tt.Frame()
	_ = tt.Click("Step over")
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[4] != DebugPause {
		t.Fatalf("running: actions %v", got)
	}
	state.Set(DebugStopped)
	tt.Frame()
	if _, ok := tt.Find("Start"); !ok {
		t.Fatal("stopped toolbar does not offer Start")
	}
}

func TestDebugToolbarShortcuts(t *testing.T) {
	state := ui.NewSignal(DebugPaused)
	var got []DebugAction
	tt := debugTester(t, state, false, &got)
	tt.Key(0, ui.KeyF10)
	tt.Key(ui.Shift, ui.KeyF11)
	tt.Key(ui.Shift, ui.KeyF5)
	state.Set(DebugStopped)
	tt.Frame()
	tt.Key(0, ui.KeyF10)
	tt.Key(0, ui.KeyF5)
	want := []DebugAction{DebugStepOver, DebugStepOut, DebugStop, DebugContinue}
	if len(got) != len(want) {
		t.Fatalf("actions %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("actions %v, want %v", got, want)
		}
	}
}

func TestDebugToolbarDisabled(t *testing.T) {
	state := ui.NewSignal(DebugPaused)
	var got []DebugAction
	tt := debugTester(t, state, true, &got)
	_ = tt.Click("Continue")
	tt.Key(0, ui.KeyF10)
	if len(got) != 0 {
		t.Fatalf("disabled toolbar acted: %v", got)
	}
}

func TestDebugToolbarSnapshot(t *testing.T) {
	snapshot(t, "debug_toolbar", 340, 70, func() {
		ui.Row().Style(s.Padding(12)).Children(func() {
			DebugToolbar(func() DebugState { return DebugPaused }, func(DebugAction) {})
		})
	})
}
