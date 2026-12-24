package project

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func assigneeTester(ids *ui.Signal[[]string], opts AssigneePickerOptions, n *int, disabled ...bool) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				AssigneePicker(ids, projMembers, opts).Disabled(len(disabled) > 0).OnChange(func() { *n++ })
			})
		})
	}, 520, 520)
}

func TestAssigneePickerSearchAndAvatars(t *testing.T) {
	ids, n := sig([]string{"saki"}), 0
	tt := assigneeTester(ids, AssigneePickerOptions{}, &n)
	if !tt.HasText("Sakiko Togawa") {
		t.Fatalf("avatar label missing: %v", tt.Texts())
	}
	_ = tt.Click("Assignees")
	tt.Type("mutsu")
	if tt.HasText("Uika Misumi") {
		t.Fatalf("search should filter: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Contains(ids.Peek(), "mutsu") || n == 0 {
		t.Fatalf("ids %v", ids)
	}
}

func TestAssigneePickerMaxDisabledInvalid(t *testing.T) {
	ids, n := sig([]string{"saki"}), 0
	tt := assigneeTester(ids, AssigneePickerOptions{}, &n, true)
	_ = tt.Click("Assignees")
	tt.Type("mutsu")
	tt.Key(0, ui.KeyEnter)
	if len(ids.Peek()) != 1 || n != 0 {
		t.Fatal("disabled picker changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for an unknown member")
		}
	}()
	assigneeTester(sig([]string{"ghost"}), AssigneePickerOptions{}, &n)
}

func TestAssigneePickerSnapshot(t *testing.T) {
	ids := sig([]string{"saki", "mutsu", "uika", "nyamu"})
	snapshot(t, "assignee_picker", 560, 80, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { AssigneePicker(ids, projMembers, AssigneePickerOptions{}) })
	})
}

func TestAssigneePickerAncestorDisableCloses(t *testing.T) {
	ids, disabled := sig([]string{}), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Disabled(disabled.Get).Children(func() { AssigneePicker(ids, projMembers, AssigneePickerOptions{}) })
		})
	}, 500, 520)
	if err := tt.Click("Assignees"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Select all") {
		t.Fatal("ancestor-disabled popup remains visible")
	}
	if err := tt.Click("Sakiko Togawa"); err == nil && len(ids.Peek()) != 0 {
		t.Fatal("disabled popup selected a member")
	}
}

func TestAssigneePickerLargeData(t *testing.T) {
	members := make([]ProjectMember, 100000)
	for i := range members {
		members[i] = ProjectMember{ID: fmt.Sprint(i), Name: fmt.Sprintf("Member %d", i)}
	}
	ids := sig([]string{})
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			AssigneePicker(ids, members, AssigneePickerOptions{})
		})
	}, 500, 520)
	if err := tt.Click("Assignees"); err != nil {
		t.Fatal(err)
	}
	if built := len(tt.Texts()); built > 200 {
		t.Fatalf("built %d labels", built)
	}
	tt.Type("Member 99999")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"99999"}) {
		t.Fatalf("selected %v", ids)
	}
}

func TestAssigneePickerFullKeyboardSkipsDisabled(t *testing.T) {
	ids, changes := sig([]string{"mutsu"}), 0
	tt := assigneeTester(ids, AssigneePickerOptions{Max: 1}, &changes)
	if err := tt.Click("Assignees"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(ids.Peek()) != 0 || changes != 1 {
		t.Fatalf("selected = %v, changes = %d", ids, changes)
	}
}

func TestAssigneePickerVersionRefreshAndBulkClear(t *testing.T) {
	ids, changes := sig([]string{"saki"}), 0
	tt := assigneeTester(ids, AssigneePickerOptions{}, &changes)
	if err := tt.Click("Assignees"); err != nil {
		t.Fatal(err)
	}
	ids.Set([]string{"mutsu"})
	tt.Frame()
	tt.Type("Mutsumi")
	if err := tt.Click("Select all"); err != nil {
		t.Fatal(err)
	}
	if len(ids.Peek()) != 0 || changes != 1 {
		t.Fatalf("selected = %v, changes = %d", ids, changes)
	}
}

func TestAssigneePickerCompactHitAreas(t *testing.T) {
	ids := sig([]string{})
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Density: theme.Compact} }, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				AssigneePicker(ids, []ProjectMember{{ID: "only", Name: "Only Member"}}, AssigneePickerOptions{})
			})
		})
	}, 500, 520)
	if err := tt.Click("Assignees"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Select all", "Only Member"} {
		box, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok || box.Bounds.H < 28 {
			t.Fatalf("%s hit height = %g", label, box.Bounds.H)
		}
	}
}
