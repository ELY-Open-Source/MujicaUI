package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/git"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

func gitPullRequestCardDemo(log func(string)) {
	states := []navigation.Segment{{ID: "Open", Label: "Open"}, {ID: "Draft", Label: "Draft"}, {ID: "Merged", Label: "Merged"}, {ID: "Closed", Label: "Closed"}}
	st := ui.NewSignal("Open")
	failed, disabled := ui.NewSignal(false), ui.NewSignal(false)
	pr := func() git.PullRequest {
		p := git.PullRequest{Number: 318, Title: "Git components 301–320", Author: "Sakiko",
			State: git.PullRequestState(slices.IndexFunc(states, func(g navigation.Segment) bool { return g.ID == st.Get() })),
			Head:  "feature/git", Base: "main", ChecksPassed: 12, ChecksPending: 1,
			Reviewers: []git.Reviewer{{Name: "Uika", State: git.ReviewApproved}, {Name: "Mutsumi", State: git.ReviewChangesRequested}, {Name: "Umiri"}},
			Added:     2412, Deleted: 310, Files: 46}
		if failed.Get() {
			p.ChecksFailed = 1
		}
		return p
	}
	navigationDemo(func() {
		navigation.SegmentedControl(st, states, navigation.SegmentedControlOptions{Label: "State"})
		navigationCheck(failed, "Failing check", log)
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.PullRequestCard(pr, git.PullRequestCardOptions{OnOpen: func() {
			log(fmt.Sprintf("Open #%d", pr().Number))
		}}).Disabled(disabled)
	})
}

func gitReviewCommentDemo(log func(string)) {
	thread := ui.NewSignalFunc(git.ReviewThread{File: "commit_graph.go", Line: 88, Messages: []git.ReviewMessage{
		{Author: "Uika", When: gitDemoTime, Body: "Should merge lanes reuse the parent's color?"},
		{Author: "Sakiko", When: gitDemoTime.Add(time.Hour), Body: "Yes, the first parent keeps it."},
	}}, nil)
	draft, disabled := ui.NewSignal(""), ui.NewSignal(false)
	resolve := func(done bool) {
		t := thread.Peek()
		t.Resolved = done
		thread.Set(t)
	}
	navigationDemo(func() {
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.ReviewComment(thread.Get, draft, git.ReviewCommentOptions{
			OnReply: func(text string) {
				log("Reply: " + text)
				t := thread.Peek()
				t.Messages = append(slices.Clone(t.Messages), git.ReviewMessage{Author: "You", When: ui.Current().Now(), Body: text})
				thread.Set(t)
			},
			OnResolve: func() {
				log("Resolved")
				resolve(true)
			},
			OnReopen: func() {
				log("Reopened")
				resolve(false)
			},
		}).Disabled(disabled)
	})
}

func gitDiffStatDemo(log func(string)) {
	added, deleted, blocks := ui.NewSignal(120.0), ui.NewSignal(30.0), ui.NewSignal(5.0)
	navigationDemo(func() {
		navigationSlider(added, "Added", 0, 500, log)
		navigationSlider(deleted, "Deleted", 0, 500, log)
		navigationSlider(blocks, "Blocks", 1, 10, log)
	}, func() {
		ui.DynamicOn(func() int { return int(blocks.Get()) }, func(n int) {
			git.DiffStat(func() int { return int(added.Get()) }, func() int { return int(deleted.Get()) }, git.DiffStatOptions{Blocks: n})
		})
	})
}

func gitStatusBadgeDemo(log func(string)) {
	labels := ui.NewSignal(false)
	navigationDemo(func() {
		navigationCheck(labels, "Show labels", log)
	}, func() {
		ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
			ui.DynamicOn(labels.Get, func(show bool) {
				for st := git.GitModified; st <= git.GitCopied; st++ {
					git.GitStatusBadge(st, git.GitStatusBadgeOptions{ShowLabel: show})
				}
			})
		})
	})
}

func gitCommandBlockDemo(log func(string)) {
	open, failed, running := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	run := func() agent.CommandRun {
		r := agent.CommandRun{Command: "go test -run Git ./...", Duration: 3214 * time.Millisecond,
			Output: "\x1b[32mok\x1b[0m  \tmujicaui\t3.214s\n\x1b[33mwarn\x1b[0m slow test: TestCommitGraphVirtualized"}
		if failed.Get() {
			r.ExitCode = 1
			r.Output = "\x1b[31m--- FAIL\x1b[0m: TestDiffViewer (0.02s)\n\x1b[1mFAIL\x1b[0m\tmujicaui\t0.401s"
		}
		r.Running = running.Get()
		return r
	}
	navigationDemo(func() {
		navigationCheck(failed, "Failed", log)
		navigationCheck(running, "Running", log)
	}, func() {
		git.CommandBlock(run, open, git.CommandBlockOptions{OnCopy: func(what string) { log("Copied " + what) }}).OnChange(func() {
			log(fmt.Sprintf("Toggled: open=%v", open.Peek()))
		})
	})
}

func gitAnsiTextDemo(log func(string)) {
	wrap := ui.NewSignal(false)
	navigationDemo(func() {
		navigationCheck(wrap, "Wrap", log)
	}, func() {
		ui.Column().Style(s.Padding(12), s.Background(core.Tokens().Surface), s.Radius(4)).Children(func() {
			ui.DynamicOn(wrap.Get, func(on bool) {
				git.AnsiText("\x1b[1mBuilding\x1b[0m mujica \x1b[2m(v1.1)\x1b[0m\n"+
					"\x1b[32m✓\x1b[0m 300 passed  \x1b[31m✗\x1b[0m 2 failed  \x1b[33m!\x1b[0m 1 skipped\n"+
					"\x1b[30m0\x1b[31m1\x1b[32m2\x1b[33m3\x1b[34m4\x1b[35m5\x1b[36m6\x1b[37m7\x1b[90m8\x1b[91m9\x1b[92mA\x1b[93mB\x1b[94mC\x1b[95mD\x1b[96mE\x1b[97mF\x1b[0m\n"+
					"\x1b[38;5;208m256-color\x1b[0m \x1b[38;2;125;32;52mtrue color\x1b[0m \x1b[4munderline\x1b[0m \x1b[3mitalic\x1b[0m \x1b[9mstruck\x1b[0m \x1b[7m inverse \x1b[0m\n"+
					"A long line that only breaks when wrapping is on, so the terminal layout of columns stays intact as it was printed.\n"+
					"Unknown escapes stay as text: \x1b[2K(cleared line)", git.AnsiTextOptions{Wrap: on})
			})
		})
	})
}
