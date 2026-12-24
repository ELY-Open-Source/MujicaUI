package git_test

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/git"
)

func ExampleInlineDiff() {
	view := func() {
		core.Use(nil, func() {
			git.InlineDiff("The court meets at noon", "The court meets at dusk", git.InlineDiffOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThreeWayMerge() {
	var state git.ThreeWayMergeState
	base, local, remote := "a\nb\nc", "a\nB1\nc", "a\nB2\nc"
	view := func() {
		core.Use(nil, func() {
			merge := git.ThreeWayMerge(&state, base, local, remote).Style(s.Height(280))
			merge.OnChange(func() {
				if done, total := state.Resolved(); done == total {
					_ = state.Result() // write the merged file
				}
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConflictResolver() {
	var state git.ConflictResolverState
	text := "a\n<<<<<<< HEAD\nmine\n=======\ntheirs\n>>>>>>> feature\nb"
	view := func() {
		core.Use(nil, func() {
			git.ConflictResolver(&state, text).OnChange(func() {
				_ = state.Result() // save the file once every block is resolved
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChangesList() {
	var state git.ChangesListState
	files := []git.ChangedFile{
		{Path: "main.go", Status: git.GitModified, Staged: true},
		{Path: "notes.txt", Status: git.GitUntracked},
	}
	view := func() {
		core.Use(nil, func() {
			git.ChangesList(&state, files, git.ChangesListOptions{OnAction: func(action, path string) {
				_, _ = action, path // run git add or git restore --staged
			}}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitGraph() {
	selected := ui.NewSignal("")
	commits := []git.Commit{
		{Hash: "c3", Parents: []string{"c2", "b1"}, Subject: "Merge branch", Refs: []string{"main"}},
		{Hash: "b1", Parents: []string{"c1"}, Subject: "Feature"},
		{Hash: "c2", Parents: []string{"c1"}, Subject: "Fix"},
		{Hash: "c1", Subject: "Initial commit"},
	}
	view := func() {
		core.Use(nil, func() {
			git.CommitGraph(selected, commits, git.CommitGraphOptions{}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBranchSelector() {
	branch := ui.NewSignal("main")
	branches := []git.Branch{{Name: "main", Current: true}, {Name: "origin/main", Remote: true}}
	view := func() {
		core.Use(nil, func() {
			git.BranchSelector(branch, branches, git.BranchSelectorOptions{AllowCreate: true, OnCreate: func(name string) {
				_ = name // run git switch -c name
			}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBlameView() {
	lines := []git.BlameLine{
		{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Summary: "Add main", Text: "package main"},
		{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Summary: "Add main", Text: "func main() {}"},
	}
	view := func() {
		core.Use(nil, func() {
			git.BlameView(lines, git.BlameViewOptions{Language: "go"}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFileHistory() {
	selected := ui.NewSignal("")
	commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Edit main.go"}}
	view := func() {
		core.Use(nil, func() {
			git.FileHistory(selected, "main.go", commits, git.FileHistoryOptions{OnAction: func(_, hash string) {
				_ = hash // open the diff of main.go at hash
			}}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleGitStatusBadge() {
	view := func() {
		core.Use(nil, func() {
			git.GitStatusBadge(git.GitModified, git.GitStatusBadgeOptions{ShowLabel: true})
		})
	}
	ui.Render(view, 400, 300, 1)
}
