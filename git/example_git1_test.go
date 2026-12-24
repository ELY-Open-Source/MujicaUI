//go:build mujica_old

package git_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/git"
)

func ExampleDiffViewer() {
	var state git.DiffViewerState
	from := "func main() {\n\tprintln(\"hi\")\n}\n"
	to := "func main() {\n\tprintln(\"hello\")\n}\n"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.DiffViewer(c, &state, from, to, git.DiffViewerOptions{Language: "go", SideBySide: true}).Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitInput() {
	msg := git.CommitMessage{}
	busy := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.CommitInput(c, &msg, git.CommitInputOptions{Busy: busy})
		if r.Committed() || r.Amended() {
			busy = true // run git commit, then clear busy
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitList() {
	var state data.ListState[string]
	commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Add the commit list"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.CommitList(c, &state, commits, git.CommitListOptions{})
		r.Element.Height(240)
		if hash, ok := state.Selected(); ok && r.Submitted() {
			_ = hash // show the commit
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBranchList() {
	var state data.ListState[string]
	branches := []git.Branch{{Name: "main", Current: true, Upstream: "origin/main", Ahead: 2}}
	actions := []git.GitAction{{ID: "delete", Label: "Delete", Icon: "trash-2"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.BranchList(c, &state, branches, git.BranchListOptions{Actions: actions})
		r.Element.Height(200)
		if action, name, ok := r.Action(); ok {
			_, _ = action, name // run the action on the branch
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTagList() {
	var state data.ListState[string]
	tags := []git.GitTag{{Name: "v1.1.0", Target: "a1b2c3d4", Annotation: "Release"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.TagList(c, &state, tags, git.TagListOptions{})
		r.Element.Height(200)
		if _, hash, ok := r.Action(); ok {
			_ = hash // show the tagged commit
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStashList() {
	var state data.ListState[string]
	stashes := []git.Stash{{Ref: "stash@{0}", Message: "WIP on main", Branch: "main"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.StashList(c, &state, stashes, git.StashListOptions{})
		r.Element.Height(200)
		if action, ref, ok := r.Action(); ok {
			_, _ = action, ref // run git stash apply, pop or drop
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePullRequestCard() {
	pr := git.PullRequest{Number: 42, Title: "Add git components", Author: "Sakiko", Head: "feature", Base: "main",
		ChecksPassed: 3, Reviewers: []git.Reviewer{{Name: "Uika", State: git.ReviewApproved}}, Added: 120, Deleted: 8, Files: 6}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if git.PullRequestCard(c, pr, git.PullRequestCardOptions{}).Changed() {
			// open the pull request
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleReviewComment() {
	thread := git.ReviewThread{File: "main.go", Line: 12, Messages: []git.ReviewMessage{
		{Author: "Uika", When: time.Now(), Body: "Can this return early?"},
	}}
	draft := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.ReviewComment(c, thread, &draft, git.ReviewCommentOptions{})
		if text, ok := r.Replied(); ok {
			thread.Messages = append(thread.Messages, git.ReviewMessage{Author: "Sakiko", When: time.Now(), Body: text})
		}
		if r.Resolved() || r.Reopened() {
			thread.Resolved = !thread.Resolved
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDiffStat() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.DiffStat(c, 120, 8, git.DiffStatOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommandBlock() {
	open := true
	run := agent.CommandRun{Command: "go test ./...", Output: "\x1b[32mok\x1b[0m  example  0.4s", Duration: 400 * time.Millisecond}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := git.CommandBlock(c, run, &open, git.CommandBlockOptions{})
		if what, ok := r.Copied(); ok {
			_ = what // "command" or "output" is on the clipboard
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAnsiText() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		git.AnsiText(c, "\x1b[1;32mPASS\x1b[0m 12 tests\n\x1b[31mFAIL\x1b[0m 1 test", git.AnsiTextOptions{})
	}
	ui.Render(view, 400, 300, 1)
}
