package git

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestListsFollowSelection sets each list's selection from outside.
func TestListsFollowSelection(t *testing.T) {
	ran := 0
	for name, tc := range map[string]struct {
		key  string
		view func(selected *ui.Signal[string])
	}{
		"commits": {"m1", func(sel *ui.Signal[string]) { CommitList(sel, commitGraphSample(), CommitListOptions{}) }},
		"graph":   {"m1", func(sel *ui.Signal[string]) { CommitGraph(sel, commitGraphSample(), CommitGraphOptions{}) }},
		"tags":    {"v1.0.0", func(sel *ui.Signal[string]) { TagList(sel, tagSample(), TagListOptions{}) }},
		"stashes": {"stash@{1}", func(sel *ui.Signal[string]) { StashList(sel, stashSample(), StashListOptions{}) }},
		"history": {"m1", func(sel *ui.Signal[string]) { FileHistory(sel, "a.go", commitGraphSample(), FileHistoryOptions{}) }},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			selected := ui.NewSignal("")
			tt := show(t, 700, 400, func() { tc.view(selected) })
			before := slices.Clone(tt.Image().Pix)
			selected.Set(tc.key)
			tt.Frame()
			if slices.Equal(before, tt.Image().Pix) {
				t.Fatal("look did not follow the selection")
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestCommandBlockFollowsOpen(t *testing.T) {
	open := ui.NewSignal(false)
	tt := show(t, 600, 300, func() { CommandBlock(commandBlockSample, open, CommandBlockOptions{}) })
	open.Set(true)
	tt.Frame()
	if !tt.HasText("ok  mujicaui  3.2s") {
		t.Fatalf("texts %q", tt.Texts())
	}
}
