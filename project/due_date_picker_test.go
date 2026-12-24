package project

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func dueTester(v *ui.Signal[core.Date], done, disabled *ui.Signal[bool], n *int) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				root, _ := DueDatePicker(v, DueDatePickerOptions{Today: calendarToday, Done: done.Get})
				root.Disabled(disabled.Get).OnChange(func() { *n++ })
			})
		})
	}, 480, 520)
}

func TestDueDatePickerShortcuts(t *testing.T) {
	v, n := ui.NewSignal(core.Date{}), 0
	tt := dueTester(v, ui.NewSignal(false), ui.NewSignal(false), &n)
	_ = tt.Click("Tomorrow")
	if v.Peek() != oct(6) || n != 1 || !tt.HasText("Due tomorrow") {
		t.Fatalf("tomorrow %v", v)
	}
	_ = tt.Click("Next week")
	if v.Peek() != oct(11) {
		t.Fatalf("next week (Sunday start) %v", v)
	}
	_ = tt.Click("Today")
	if v.Peek() != oct(5) || !tt.HasText("Due today") {
		t.Fatalf("today %v", v)
	}
	_ = tt.Click("Open calendar")
	_ = tt.Click(datetimeTestLabel(oct(20)))
	if v.Peek() != oct(20) || n != 4 {
		t.Fatalf("calendar pick %v (%d)", v, n)
	}
}

func TestDueDatePickerOverdueAndDone(t *testing.T) {
	v, n := ui.NewSignal(oct(2)), 0
	done, disabled := ui.NewSignal(false), ui.NewSignal(false)
	tt := dueTester(v, done, disabled, &n)
	if !tt.HasText("Overdue by 3 days") {
		t.Fatalf("overdue missing: %v", tt.Texts())
	}
	done.Set(true)
	tt.Frame()
	if tt.HasText("Overdue") {
		t.Fatal("a done task is not overdue")
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Today")
	if v.Peek() != oct(2) || n != 0 {
		t.Fatal("disabled picker changed")
	}
}

func TestDueDatePickerSnapshot(t *testing.T) {
	v := ui.NewSignal(oct(2))
	snapshot(t, "due_date_picker", 360, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { DueDatePicker(v, DueDatePickerOptions{Today: calendarToday}) })
	})
}

func TestDueDatePickerSelectedShortcutMark(t *testing.T) {
	v, n := ui.NewSignal(oct(5)), 0
	tt := dueTester(v, ui.NewSignal(false), ui.NewSignal(false), &n)
	if !tt.HasText("✓ Today") {
		t.Fatal("selected shortcut needs a non-color mark")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != oct(6) || n != 1 {
		t.Fatalf("keyboard shortcut date %v, changes %d", v, n)
	}
}
