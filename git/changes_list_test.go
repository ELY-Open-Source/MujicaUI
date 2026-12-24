package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func changesSample() []ChangedFile {
	return []ChangedFile{
		{Path: "commit_graph.go", Status: GitAdded, Staged: true},
		{Path: "internal/git.go", Status: GitModified},
		{Path: "docs/old.md", Status: GitDeleted},
		{Path: "notes.txt", Status: GitUntracked},
	}
}

func TestChangesListGroupsAndStage(t *testing.T) {
	var state ChangesListState
	files := changesSample()
	var acted [][2]string
	changed := 0
	tt := show(t, 600, 360, func() {
		ChangesList(&state, files, ChangesListOptions{OnAction: func(a, item string) {
			acted = append(acted, [2]string{a, item})
		}}).Style(s.Height(320)).OnChange(func() { changed++ })
	})
	if !tt.HasText("Staged changes (1)") || !tt.HasText("Changes (3)") {
		t.Fatalf("groups: %q", tt.Texts())
	}
	for _, name := range []string{"Stage internal/git.go", "Unstage commit_graph.go", "Stage all", "Unstage all"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	want := [][2]string{{"stage", "internal/git.go"}, {"unstage", "commit_graph.go"}, {"stage_all", ""}, {"unstage_all", ""}}
	for i := range want {
		if i >= len(acted) || acted[i] != want[i] {
			t.Fatalf("actions %q, want %q", acted, want)
		}
	}
	if err := tt.Click("old.md"); err != nil {
		t.Fatal(err)
	}
	if got := state.Selected(); got != 2 {
		t.Fatalf("selected %d, want 2", got)
	}
	tt.Key(0, ui.KeyDown)
	if got := state.Selected(); got != 3 {
		t.Fatalf("Down selected %d", got)
	}
	if changed != 2 {
		t.Fatalf("changed %d", changed)
	}
}

func TestChangesListDisabledAndEmptyGroups(t *testing.T) {
	var state ChangesListState
	files := []ChangedFile{{Path: "a.go", Status: GitModified}}
	acted := false
	tt := show(t, 500, 240, func() {
		ChangesList(&state, files, ChangesListOptions{OnAction: func(string, string) { acted = true }}).
			Disabled(true).Style(s.Height(200)).OnChange(func() { acted = true })
	})
	if !tt.HasText("Staged changes (0)") {
		t.Fatalf("empty group: %q", tt.Texts())
	}
	_ = tt.Click("Stage a.go")
	_ = tt.Click("a.go")
	if acted || state.Selected() != -1 {
		t.Fatal("disabled list acted")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		var state ChangesListState
		ChangesList(&state, []ChangedFile{{Status: GitAdded}}, ChangesListOptions{})
	})
}

func TestChangesListSnapshot(t *testing.T) {
	files := changesSample()
	snapshot(t, "changes_list", 520, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ChangesList(&ChangesListState{}, files, ChangesListOptions{}).Style(s.Height(260))
		})
	})
}
