package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBranchSelectorSearchAndChoose(t *testing.T) {
	sel, changes := ui.NewSignal("main"), 0
	tt := show(t, 600, 500, func() {
		BranchSelector(sel, branchSample(), BranchSelectorOptions{}).OnChange(func() { changes++ })
	})
	if err := tt.Click("Branch: main"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Local") || !tt.HasText("Remote") || !tt.HasText("origin/release") {
		t.Fatalf("groups: %q", tt.Texts())
	}
	tt.Type("rel")
	if tt.HasText("fix/blame") || !tt.HasText("origin/release") {
		t.Fatalf("filter: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "origin/release" || changes != 1 || tt.HasText("Remote") {
		t.Fatalf("Enter chose %q changes %d", sel.Peek(), changes)
	}
	_ = tt.Click("Branch: origin/release")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "fix/blame" {
		t.Fatalf("arrows chose %q", sel.Peek())
	}
	_ = tt.Click("Branch: fix/blame")
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Local") {
		t.Fatal("Escape did not close")
	}
}

func TestBranchSelectorCreateAndDisabled(t *testing.T) {
	sel, created, disabled := ui.NewSignal("main"), "", ui.NewSignal(false)
	tt := show(t, 600, 500, func() {
		BranchSelector(sel, branchSample(), BranchSelectorOptions{AllowCreate: true, OnCreate: func(name string) { created = name }}).Disabled(disabled.Get)
	})
	_ = tt.Click("Branch: main")
	tt.Type("feature/new")
	if !tt.HasText("Create branch “feature/new”") {
		t.Fatalf("create row: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if created != "feature/new" || sel.Peek() != "main" {
		t.Fatalf("created %q sel %q", created, sel.Peek())
	}
	_ = tt.Click("Branch: main")
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Local") {
		t.Fatal("popup stayed open on a disabled selector")
	}
	_ = tt.Click("Branch: main")
	if tt.HasText("Local") {
		t.Fatal("disabled selector opened")
	}
}

func TestBranchSelectorFollows(t *testing.T) {
	sel := ui.NewSignal("main")
	tt := show(t, 600, 200, func() { BranchSelector(sel, branchSample(), BranchSelectorOptions{}) })
	sel.Set("fix/blame")
	tt.Frame()
	if _, ok := tt.Find("Branch: fix/blame"); !ok || !tt.HasText("fix/blame") {
		t.Fatalf("look did not follow: %q", tt.Texts())
	}
}

func TestBranchSelectorSnapshot(t *testing.T) {
	snapshotAfter(t, "branch_selector", 420, 420, func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			BranchSelector(ui.NewSignal("main"), branchSample(), BranchSelectorOptions{AllowCreate: true})
		})
	}, func(tt *ui.Tester) {
		_ = tt.Click("Branch: main")
		tt.Type("ma")
	})
}
