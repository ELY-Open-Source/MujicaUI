package git

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCommitInputCommitOnceWhileBusy(t *testing.T) {
	m := ui.NewSignal(CommitMessage{})
	busy := ui.NewSignal(false)
	changed := 0
	commits, amends := 0, 0
	tt := show(t, 600, 400, func() {
		CommitInput(m, func() { commits++ }, CommitInputOptions{Busy: busy.Get, OnAmend: func() { amends++ }}).
			OnChange(func() { changed++ })
	})
	_ = tt.Click("Commit")
	if commits != 0 {
		t.Fatal("empty title committed")
	}
	if err := tt.Click("Summary"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Add git components")
	if changed == 0 || m.Peek().Title != "Add git components" {
		t.Fatalf("changed %d message %+v", changed, m.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Commit")
	if commits != 1 {
		t.Fatalf("commits %d, want 1 before Busy clears", commits)
	}
	busy.Set(true)
	tt.Frame()
	_ = tt.Click("Commit")
	_ = tt.Click("Amend")
	busy.Set(false)
	tt.Frame()
	if commits != 1 || amends != 0 {
		t.Fatalf("busy: commits %d amends %d", commits, amends)
	}
	_ = tt.Click("Amend")
	if amends != 1 {
		t.Fatalf("amends %d", amends)
	}
}

func TestCommitInputTitleHint(t *testing.T) {
	m := ui.NewSignal(CommitMessage{Title: strings.Repeat("x", 55)})
	tt := show(t, 600, 400, func() {
		CommitInput(m, func() {}, CommitInputOptions{})
	})
	if _, ok := tt.Find("Summary is 5 characters over the suggested length"); !ok {
		t.Fatal("over-length hint not named")
	}
	m.Set(CommitMessage{Title: "short"})
	tt.Frame()
	if _, ok := tt.Find("5 of 50 characters"); !ok {
		t.Fatal("count not named")
	}
}

func TestCommitInputDisabledAndInvalid(t *testing.T) {
	m := ui.NewSignal(CommitMessage{Title: "x"})
	acted := false
	tt := show(t, 600, 400, func() {
		CommitInput(m, func() { acted = true }, CommitInputOptions{OnAmend: func() { acted = true }}).Disabled(true)
	})
	_ = tt.Click("Commit")
	_ = tt.Click("Amend")
	if acted {
		t.Fatal("disabled input committed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		CommitInput(m, func() {}, CommitInputOptions{TitleLimit: -1})
	})
}

func TestCommitInputSnapshot(t *testing.T) {
	snapshot(t, "commit_input", 520, 280, func() {
		m := ui.NewSignal(CommitMessage{Title: "Add CommitGraph lanes with merge lines", Body: "Lanes are laid out once per history."})
		ui.Column().Style(s.Padding(16)).Children(func() {
			CommitInput(m, func() {}, CommitInputOptions{})
		})
	})
}
