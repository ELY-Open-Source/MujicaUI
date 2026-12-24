package account

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var switcherSpaces = []Workspace{{ID: "ave", Name: "Ave Mujica", Detail: "5 members"}, {ID: "mygo", Name: "MyGO!!!!!", Detail: "5 members"}, {ID: "crychic", Name: "CRYCHIC", Detail: "Archived"}}

func TestWorkspaceSwitcherSearchAndSwitch(t *testing.T) {
	cur, n := ui.NewSignal("ave"), 0
	tt := accountTester(t, 500, 500, func() {
		WorkspaceSwitcher(cur, switcherSpaces).OnChange(func() { n++ })
	})
	if err := tt.Click("Ave Mujica"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Find a workspace") || !tt.HasText("CRYCHIC") {
		t.Fatalf("open: %q", tt.Texts())
	}
	tt.Type("arch")
	if tt.HasText("MyGO!!!!!") || !tt.HasText("CRYCHIC") {
		t.Fatalf("search: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "crychic" || n != 1 || has(tt, "Find a workspace") {
		t.Fatalf("enter: %q", cur.Peek())
	}
	_ = tt.Click("CRYCHIC")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "mygo" || n != 2 {
		t.Fatalf("arrow: %q", cur.Peek())
	}
	_ = tt.Click("MyGO!!!!!")
	tt.Type("zzz")
	if !tt.HasText("No workspace matches") {
		t.Fatal("no empty state")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("No workspace matches") || cur.Peek() != "mygo" {
		t.Fatal("escape did not close")
	}
	cur.Set("ave")
	tt.Frame()
	if _, ok := tt.Find("Ave Mujica"); !ok || n != 2 {
		t.Fatalf("outside set: %d %q", n, tt.Texts())
	}
}

func TestWorkspaceSwitcherSnapshot(t *testing.T) {
	snapshot(t, "workspace_switcher", 300, 90, func() {
		cur := ui.NewSignal("ave")
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() { WorkspaceSwitcher(cur, switcherSpaces) })
	})
}

func TestWorkspaceSwitcherLargeDataBuildsVisibleRows(t *testing.T) {
	items := make([]Workspace, 100000)
	for i := range items {
		items[i] = Workspace{ID: fmt.Sprint(i), Name: fmt.Sprintf("Workspace %d", i)}
	}
	cur := ui.NewSignal("0")
	tt := accountTester(t, 500, 500, func() { WorkspaceSwitcher(cur, items) })
	if err := tt.Click("Workspace 0"); err != nil {
		t.Fatal(err)
	}
	if n := len(tt.Texts()); n > 100 {
		t.Fatalf("built %d text elements for a bounded viewport", n)
	}
	tt.Type("99999")
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "99999" {
		t.Fatalf("large-list search choice %q", cur.Peek())
	}
}

func TestWorkspaceSwitcherDisablingClosesAndInvalidCurrent(t *testing.T) {
	cur, disabled := ui.NewSignal("ave"), ui.NewSignal(false)
	tt := accountTester(t, 600, 500, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { WorkspaceSwitcher(cur, switcherSpaces) })
	})
	if err := tt.Click("Ave Mujica"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if has(tt, "Find a workspace") || cur.Peek() != "ave" {
		t.Fatal("disabled workspace popup stays active")
	}
	bad := ui.NewSignal("unknown")
	accountPanics(t, func() { WorkspaceSwitcher(bad, switcherSpaces) })
}
