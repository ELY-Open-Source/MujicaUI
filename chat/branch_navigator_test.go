package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBranchNavigatorButtonsAndKeys(t *testing.T) {
	i, changes, off := ui.NewSignal(1), 0, ui.NewSignal(false)
	tt := open(t, 300, 100, func() {
		ui.Column().Disabled(off).Children(func() {
			BranchNavigator(i, func() int { return 3 }).OnChange(func() { changes++ })
		})
	})
	if !tt.HasText("2 / 3") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Next branch")
	_ = tt.Click("Next branch")
	if i.Peek() != 2 || changes != 1 {
		t.Fatalf("index %d changes %d at the end", i.Peek(), changes)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	if i.Peek() != 0 || changes != 3 {
		t.Fatalf("keys: index %d changes %d", i.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if i.Peek() != 2 {
		t.Fatalf("End gave %d", i.Peek())
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	_ = tt.Click("Previous branch")
	if i.Peek() != 2 {
		t.Fatalf("disabled navigator moved to %d", i.Peek())
	}
	i.Set(0)
	tt.Frame()
	if !tt.HasText("1 / 3") || changes != 4 {
		t.Fatalf("outside set: %q changes %d", tt.Texts(), changes)
	}
}

func TestBranchNavigatorBounds(t *testing.T) {
	mustPanic(t, "mujica: BranchNavigator needs 0 <= index < count", func() {
		render(func() { BranchNavigator(ui.NewSignal(3), func() int { return 3 }) })
	})
}

func TestBranchNavigatorSnapshot(t *testing.T) {
	i := ui.NewSignal(1)
	snapshot(t, "branch_navigator", 200, 60, func() {
		ui.Column().Style(s.Padding(12)).Children(func() { BranchNavigator(i, func() int { return 3 }) })
	})
}
