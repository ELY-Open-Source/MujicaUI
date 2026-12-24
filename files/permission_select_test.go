package files

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func permissionSelectTester(t *testing.T, v *ui.Signal[Permission], disabled bool, changed *int) *ui.Tester {
	return show(t, 360, 260, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			PermissionSelect(v, PermissionSelectOptions{Label: "Ada"}).Disabled(disabled).OnChange(func() { *changed++ })
		})
	})
}

func TestPermissionSelectChoose(t *testing.T) {
	v, n := ui.NewSignal(PermissionView), 0
	tt := permissionSelectTester(t, v, false, &n)
	if err := tt.Click("Can view"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Can edit"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != PermissionEdit || n != 1 {
		t.Fatalf("value %d changed %d", v.Peek(), n)
	}
}

func TestPermissionSelectKeyboard(t *testing.T) {
	v, n := ui.NewSignal(PermissionEdit), 0
	tt := permissionSelectTester(t, v, false, &n)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Ada") {
		t.Fatal("Tab did not reach the select")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != PermissionComment {
		t.Fatalf("keys chose %d", v.Peek())
	}
}

func TestPermissionSelectDisabledAndInvalid(t *testing.T) {
	v, n := ui.NewSignal(PermissionComment), 0
	tt := permissionSelectTester(t, v, true, &n)
	_ = tt.Click("Can comment")
	_ = tt.Click("Can edit")
	if v.Peek() != PermissionComment || n != 0 {
		t.Fatal("disabled select changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("bad permission did not panic")
		}
	}()
	ui.NewTester(func() {
		core.Use(nil, func() { PermissionSelect(ui.NewSignal(Permission(7)), PermissionSelectOptions{}) })
	}, 360, 260)
}

func TestPermissionSelectSnapshot(t *testing.T) {
	snapshot(t, "permission_select", 260, 70, func() {
		ui.Column().Style(s.Padding(12)).Children(func() { PermissionSelect(ui.NewSignal(PermissionComment), PermissionSelectOptions{}) })
	})
}

func TestPermissionSelectFollowsSignal(t *testing.T) {
	v, n := ui.NewSignal(PermissionView), 0
	tt := permissionSelectTester(t, v, false, &n)
	v.Set(PermissionEdit)
	tt.Frame()
	if !tt.HasText("Can edit") || n != 0 {
		t.Fatalf("texts %q changed %d", tt.Texts(), n)
	}
}

func TestPermissionSelectDisabledClosesAndStaysClosed(t *testing.T) {
	v, disabled := ui.NewSignal(PermissionView), ui.NewSignal(false)
	tt := show(t, 400, 300, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { PermissionSelect(v, PermissionSelectOptions{Label: "Permission"}) })
	})
	if err := tt.Click("Can view"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Can edit") {
		t.Fatal("disabled permission popup stayed open")
	}
	disabled.Set(false)
	tt.Frame()
	if tt.HasText("Can edit") {
		t.Fatal("reenabling permission reopened popup")
	}
}
