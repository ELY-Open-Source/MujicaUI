package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFileHistoryDiffAction(t *testing.T) {
	selected := ui.NewSignal("")
	changed := 0
	commits := gitHistory(3)
	diff := ""
	tt := show(t, 700, 280, func() {
		FileHistory(selected, "commit_graph.go", commits, FileHistoryOptions{OnAction: func(a, item string) {
			if a == "diff" {
				diff = item
			}
		}}).Style(s.Height(240)).OnChange(func() { changed++ })
	})
	if !tt.HasText("commit_graph.go") || !tt.HasText("History") {
		t.Fatalf("header: %q", tt.Texts())
	}
	r, _ := tt.Find("Commit number 2")
	tt.ClickAt(ui.Point{X: 700 - 30, Y: r.Y + r.H/2})
	if diff != commits[1].Hash {
		t.Fatalf("diff %q", diff)
	}
	_ = tt.Click("Commit number 1")
	tt.Key(0, ui.KeyUp)
	if key := selected.Peek(); key != commits[1].Hash || changed == 0 {
		t.Fatalf("selected %q changed %d", key, changed)
	}
}

func TestFileHistoryEmptyAndInvalid(t *testing.T) {
	tt := show(t, 400, 240, func() {
		FileHistory(ui.NewSignal(""), "a.go", []Commit(nil), FileHistoryOptions{}).Style(s.Height(200))
	})
	if !tt.HasText("No history for this file") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		FileHistory(ui.NewSignal(""), "", []Commit(nil), FileHistoryOptions{})
	})
}

func TestFileHistorySnapshot(t *testing.T) {
	commits := gitHistory(3)
	snapshot(t, "file_history", 640, 200, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			FileHistory(ui.NewSignal(""), "internal/git.go", commits, FileHistoryOptions{}).Style(s.Height(170))
		})
	})
}
