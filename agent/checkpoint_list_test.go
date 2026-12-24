package agent

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var checkpointsSample = []Checkpoint{
	{ID: "c3", Label: "Seats assigned", Note: "12 files changed"},
	{ID: "c2", Label: "Menu drafted", Note: "3 files changed"},
	{ID: "c1", Label: "Start"},
}

func checkpointTester(cur *ui.Signal[string], points []Checkpoint, changes *int, disabled bool) *ui.Tester {
	return ui.NewTester(view(func() {
		CheckpointList(cur, func() []Checkpoint { return points }, CheckpointListOptions{}).Disabled(disabled).
			OnChange(func() { *changes++ })
	}), 560, 420)
}

func TestCheckpointListRollbackConfirm(t *testing.T) {
	sig, changes := ui.NewSignal("c3"), 0
	cur := sig.Peek
	tt := checkpointTester(sig, checkpointsSample, &changes, false)
	if !tt.HasText("Current") || !tt.HasText("12 files changed") {
		t.Fatalf("texts %q", tt.Texts())
	}
	rolls, _ := tt.Find("Roll back")
	tt.ClickAt(ui.Point{X: rolls.X + 4, Y: rolls.Y + 4}) // Menu drafted
	if !tt.HasText("Roll back to “Menu drafted”?") || !tt.Focused("Cancel") {
		t.Fatalf("confirm: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter) // Enter on Cancel cancels
	if cur() != "c3" || changes != 0 {
		t.Fatalf("Enter rolled back: %s", cur())
	}
	tt.ClickAt(ui.Point{X: rolls.X + 4, Y: rolls.Y + 4})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if cur() != "c2" || changes != 1 {
		t.Fatalf("rollback: cur %s changes %d", cur(), changes)
	}
}

func TestCheckpointListDisabledEmptyAndMany(t *testing.T) {
	sig, n := ui.NewSignal("c3"), 0
	cur := sig.Peek
	tt := checkpointTester(sig, checkpointsSample, &n, true)
	_ = tt.Click("Roll back")
	if tt.HasText("Roll back to “Menu drafted”?") || cur() != "c3" {
		t.Fatal("disabled list asked")
	}
	tt = checkpointTester(sig, nil, &n, false)
	if !tt.HasText("No checkpoints yet") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	many := make([]Checkpoint, 100000)
	for i := range many {
		many[i] = Checkpoint{ID: fmt.Sprint(i), Label: fmt.Sprintf("point %d", i)}
	}
	tt = checkpointTester(sig, many, &n, false)
	if got := len(tt.Texts()); got > 300 {
		t.Fatalf("%d texts built for 100000 checkpoints", got)
	}
}

func TestCheckpointListSnapshot(t *testing.T) {
	snapshot(t, "checkpoint_list", 520, 240, func() {
		cur := ui.NewSignal("c2")
		ui.Column().Style(s.Padding(16)).Children(func() {
			CheckpointList(cur, checkpointsSample, CheckpointListOptions{})
		})
	})
}

func TestCheckpointListFollowsCurrent(t *testing.T) {
	sig, n := ui.NewSignal("c3"), 0
	tt := checkpointTester(sig, checkpointsSample, &n, false)
	before, _ := tt.Find("Current")
	sig.Set(checkpointsSample[len(checkpointsSample)-1].ID)
	tt.Frame()
	after, ok := tt.Find("Current")
	if !ok || after.Y <= before.Y || n != 0 {
		t.Fatalf("outside set: mark %v then %v, changes %d", before, after, n)
	}
}
