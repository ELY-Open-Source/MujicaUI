package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBulkActionBarCountActionsClear(t *testing.T) {
	selected, off, deletes, clears := ui.NewSignal(0), ui.NewSignal(false), 0, 0
	tt := open(t, 600, 300, func() {
		Button("Select", func() { selected.Set(selected.Peek() + 3) }, ButtonOptions{})
		BulkActionBar(selected.Get, func() {
			Button("Delete", func() { deletes++ }, ButtonOptions{Variant: fixed(Danger)})
		}).Disabled(off).OnChange(func() {
			clears++
			selected.Set(0)
		})
	})
	if tt.HasText("selected") {
		t.Fatal("bar shown with nothing selected")
	}
	must(t, tt.Click("Select"))
	if !tt.HasText("3 selected") || !slices.Contains(tt.Announcements(), "3 selected") {
		t.Fatalf("texts %q", tt.Texts())
	}
	must(t, tt.Click("Delete"))
	if deletes != 1 {
		t.Fatal("action slot did not run")
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Clear selection")
	if selected.Peek() != 3 || clears != 0 {
		t.Fatal("disabled bar cleared")
	}
	off.Set(false)
	tt.Frame()
	must(t, tt.Click("Delete")) // focus inside the bar
	keys(tt, ui.KeyEscape)
	if selected.Peek() != 0 || clears != 1 || tt.HasText("selected") {
		t.Fatalf("Escape left %d selected, %d clears", selected.Peek(), clears)
	}
	must(t, tt.Click("Select"))
	must(t, tt.Click("Clear selection"))
	if selected.Peek() != 0 || clears != 2 {
		t.Fatalf("clear button: %d, %d clears", selected.Peek(), clears)
	}
}

func TestBulkActionBarFollowsCount(t *testing.T) {
	selected, clears := ui.NewSignal(2), 0
	tt := open(t, 600, 300, func() { BulkActionBar(selected.Get, nil).OnChange(func() { clears++ }) })
	selected.Set(5)
	tt.Frame()
	if !tt.HasText("5 selected") || tt.HasText("2 selected") || clears != 0 {
		t.Errorf("shows %q, OnChange ran %d times", tt.Texts(), clears)
	}
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "5 selected"); !ok {
		t.Error("the bar's name does not follow the count")
	}
}

func TestBulkActionBarRejectsNegative(t *testing.T) {
	const negative = "mujica: BulkActionBar selected -1 is negative"
	panics(t, negative, func() { BulkActionBar(fixed(-1), nil) })
	panics(t, "mujica: BulkActionBar requires non-nil selected", func() { BulkActionBar(nil, nil) })
	selected := ui.NewSignal(1)
	tt := open(t, 200, 100, func() { BulkActionBar(selected.Get, nil) })
	panicsLater(t, tt, negative, func() { selected.Set(-1) })
	selected.Set(1)
}

func TestBulkActionBarSnapshot(t *testing.T) {
	snapshot(t, "bulk_action_bar", 600, 90, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			BulkActionBar(fixed(12), func() {
				Button("Archive", func() {}, ButtonOptions{Variant: fixed(Secondary)})
				Button("Delete", func() {}, ButtonOptions{Variant: fixed(Danger)})
			})
		})
	})
}
