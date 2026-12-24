package git_test

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/git"
)

func ExampleDiffViewer() {
	from := "func main() {\n\tprintln(\"hi\")\n}\n"
	to := "func main() {\n\tprintln(\"hello\")\n}\n"
	split := ui.NewSignal(true)
	view := func() {
		core.Use(nil, func() {
			git.DiffViewer(from, to, git.DiffViewerOptions{Language: "go", SideBySide: split.Get}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitInput() {
	msg := ui.NewSignal(git.CommitMessage{})
	busy := ui.NewSignal(false)
	run := func() { busy.Set(true) } // run git commit, then clear busy
	view := func() {
		core.Use(nil, func() {
			git.CommitInput(msg, run, git.CommitInputOptions{Busy: busy.Get, OnAmend: run})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommitList() {
	selected := ui.NewSignal("")
	commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Add the commit list"}}
	view := func() {
		core.Use(nil, func() {
			git.CommitList(selected, commits, git.CommitListOptions{OnSubmit: func(c git.Commit) {
				_ = c.Hash // show the commit
			}}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBranchList() {
	selected := ui.NewSignal("")
	branches := []git.Branch{{Name: "main", Current: true, Upstream: "origin/main", Ahead: 2}}
	actions := []git.GitAction{{ID: "delete", Label: "Delete", Icon: "trash-2"}}
	view := func() {
		core.Use(nil, func() {
			git.BranchList(selected, branches, git.BranchListOptions{Actions: actions, OnAction: func(action, name string) {
				_, _ = action, name // run the action on the branch
			}}).Style(s.Height(200))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTagList() {
	selected := ui.NewSignal("")
	tags := []git.GitTag{{Name: "v1.1.0", Target: "a1b2c3d4", Annotation: "Release"}}
	view := func() {
		core.Use(nil, func() {
			git.TagList(selected, tags, git.TagListOptions{OnAction: func(_, hash string) {
				_ = hash // show the tagged commit
			}}).Style(s.Height(200))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStashList() {
	selected := ui.NewSignal("")
	stashes := []git.Stash{{Ref: "stash@{0}", Message: "WIP on main", Branch: "main"}}
	view := func() {
		core.Use(nil, func() {
			git.StashList(selected, stashes, git.StashListOptions{OnAction: func(action, ref string) {
				_, _ = action, ref // run git stash apply, pop or drop
			}}).Style(s.Height(200))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePullRequestCard() {
	pr := ui.NewSignalFunc(git.PullRequest{Number: 42, Title: "Add git components", Author: "Sakiko", Head: "feature", Base: "main",
		ChecksPassed: 3, Reviewers: []git.Reviewer{{Name: "Uika", State: git.ReviewApproved}}, Added: 120, Deleted: 8, Files: 6}, nil)
	view := func() {
		core.Use(nil, func() {
			git.PullRequestCard(pr.Get, git.PullRequestCardOptions{OnOpen: func() {
				// open the pull request
			}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleReviewComment() {
	thread := ui.NewSignalFunc(git.ReviewThread{File: "main.go", Line: 12, Messages: []git.ReviewMessage{
		{Author: "Uika", When: time.Now(), Body: "Can this return early?"},
	}}, nil)
	draft := ui.NewSignal("")
	toggle := func() {
		t := thread.Peek()
		t.Resolved = !t.Resolved
		thread.Set(t)
	}
	view := func() {
		core.Use(nil, func() {
			git.ReviewComment(thread.Get, draft, git.ReviewCommentOptions{OnResolve: toggle, OnReopen: toggle, OnReply: func(text string) {
				t := thread.Peek()
				t.Messages = append(slices.Clone(t.Messages), git.ReviewMessage{Author: "Sakiko", When: time.Now(), Body: text})
				thread.Set(t)
			}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDiffStat() {
	view := func() {
		core.Use(nil, func() {
			git.DiffStat(func() int { return 120 }, func() int { return 8 }, git.DiffStatOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommandBlock() {
	open := ui.NewSignal(true)
	run := ui.NewSignal(agent.CommandRun{Command: "go test ./...", Output: "\x1b[32mok\x1b[0m  example  0.4s", Duration: 400 * time.Millisecond})
	view := func() {
		core.Use(nil, func() {
			git.CommandBlock(run.Get, open, git.CommandBlockOptions{OnCopy: func(what string) {
				_ = what // "command" or "output" is on the clipboard
			}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAnsiText() {
	view := func() {
		core.Use(nil, func() {
			git.AnsiText("\x1b[1;32mPASS\x1b[0m 12 tests\n\x1b[31mFAIL\x1b[0m 1 test", git.AnsiTextOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}
