//go:build mujica_old

package git_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/git"
)

func ExampleInlineDiff() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.InlineDiff(c, "The court meets at noon", "The court meets at dusk", git.InlineDiffOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThreeWayMerge() {
	var state git.ThreeWayMergeState
	base, local, remote := "a\nb\nc", "a\nB1\nc", "a\nB2\nc"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.ThreeWayMerge(c, &state, base, local, remote, git.ThreeWayMergeOptions{})
		r.Element.Height(280)
		if done, total := state.Resolved(); r.Changed() && done == total {
			_ = state.Result() // write the merged file
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConflictResolver() {
	var state git.ConflictResolverState
	text := "a\n<<<<<<< HEAD\nmine\n=======\ntheirs\n>>>>>>> feature\nb"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if git.ConflictResolver(c, &state, text, git.ConflictResolverOptions{}).Changed() {
			_ = state.Result() // save the file once every block is resolved
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChangesList() {
	var state git.ChangesListState
	files := []git.ChangedFile{
		{Path: "main.go", Status: git.GitModified, Staged: true},
		{Path: "notes.txt", Status: git.GitUntracked},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.ChangesList(c, &state, files, git.ChangesListOptions{})
		r.Element.Height(240)
		if action, path, ok := r.Action(); ok {
			_, _ = action, path // run git add or git restore --staged
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitGraph() {
	var state git.CommitGraphState
	commits := []git.Commit{
		{Hash: "c3", Parents: []string{"c2", "b1"}, Subject: "Merge branch", Refs: []string{"main"}},
		{Hash: "b1", Parents: []string{"c1"}, Subject: "Feature"},
		{Hash: "c2", Parents: []string{"c1"}, Subject: "Fix"},
		{Hash: "c1", Subject: "Initial commit"},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.CommitGraph(c, &state, commits, git.CommitGraphOptions{}).Element.Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBranchSelector() {
	branch := "main"
	branches := []git.Branch{{Name: "main", Current: true}, {Name: "origin/main", Remote: true}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.BranchSelector(c, &branch, branches, git.BranchSelectorOptions{AllowCreate: true})
		if name, ok := r.Created(); ok {
			_ = name // run git switch -c name
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBlameView() {
	var state git.BlameViewState
	lines := []git.BlameLine{
		{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Summary: "Add main", Text: "package main"},
		{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Summary: "Add main", Text: "func main() {}"},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.BlameView(c, &state, lines, git.BlameViewOptions{Language: "go"}).Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFileHistory() {
	var state data.ListState[string]
	commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Edit main.go"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.FileHistory(c, &state, "main.go", commits, git.FileHistoryOptions{})
		r.Element.Height(240)
		if _, hash, ok := r.Action(); ok {
			_ = hash // open the diff of main.go at hash
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleGitStatusBadge() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.GitStatusBadge(c, git.GitModified, git.GitStatusBadgeOptions{ShowLabel: true})
	}
	ui.Render(view, 400, 300, 1)
}
