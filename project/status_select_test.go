package project

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func statusTester(v *ui.Signal[string], n *int, disabled ...bool) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				StatusSelect(v, projStatuses, StatusSelectOptions{}).Disabled(len(disabled) > 0).OnChange(func() { *n++ })
			})
		})
	}, 400, 520)
}

func TestStatusSelectGroupsAndPick(t *testing.T) {
	v, n := ui.NewSignal("todo"), 0
	tt := statusTester(v, &n)
	_ = tt.Click("Status")
	for _, g := range []string{"Backlog", "To do", "In progress", "Done", "Canceled"} {
		if !tt.HasText(g) {
			t.Fatalf("group %q missing: %v", g, tt.Texts())
		}
	}
	_ = tt.Click("In Review")
	if v.Peek() != "review" || n != 1 {
		t.Fatalf("picked %q", v)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != "done" || n != 2 {
		t.Fatalf("keyboard picked %q", v)
	}
}

func TestStatusSelectDisabledAndInvalid(t *testing.T) {
	v, n := ui.NewSignal("todo"), 0
	tt := statusTester(v, &n, true)
	_ = tt.Click("Status")
	tt.Key(0, ui.KeyDown)
	if tt.HasText("In Review") || v.Peek() != "todo" || n != 0 {
		t.Fatal("disabled select opened")
	}
	for _, bad := range []string{"nope", ""} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%q: expected panic", bad)
				}
			}()
			statusTester(ui.NewSignal(bad), &n)
		}()
	}
}

func TestStatusSelectSnapshot(t *testing.T) {
	values := []string{"backlog", "todo", "doing", "done", "dropped"}
	snapshot(t, "status_select", 440, 176, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8), s.Wrap(true)).Children(func() {
			for i := range values {
				StatusSelect(ui.NewSignal(values[i]), projStatuses, StatusSelectOptions{})
			}
		})
	})
}

func TestStatusSelectAncestorDisableCloses(t *testing.T) {
	value, disabled := ui.NewSignal("todo"), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Disabled(disabled.Get).Children(func() { StatusSelect(value, projStatuses, StatusSelectOptions{}) })
		})
	}, 400, 520)
	if err := tt.Click("Status"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("In Review") {
		t.Fatal("ancestor-disabled popup remains visible")
	}
	disabled.Set(false)
	tt.Frame()
	if tt.HasText("In Review") {
		t.Fatal("popup reopens after enabling")
	}
}
