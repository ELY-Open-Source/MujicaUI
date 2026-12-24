package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/git"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var gitDemoTime = time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC)

const gitDemoOld = "package court\n\nimport \"fmt\"\n\n// Greet welcomes a guest.\nfunc Greet(name string) {\n\tfmt.Println(\"Welcome,\", name)\n}\n\nfunc Leave() {}\n\nfunc Dance() {}\n\nfunc Bow() {}\n"
const gitDemoNew = "package court\n\nimport \"fmt\"\n\n// Greet welcomes a guest by title.\nfunc Greet(title, name string) {\n\tfmt.Println(\"Welcome,\", title, name)\n}\n\nfunc Leave() {}\n\nfunc Dance() {}\n\nfunc Bow() {}\n\nfunc Curtsy() {}\n"

func gitDemoCommits(n int) []git.Commit {
	out := make([]git.Commit, n)
	authors := []string{"Sakiko", "Mutsumi", "Uika", "Umiri", "Nyamu"}
	for i := range out {
		out[i] = git.Commit{Hash: fmt.Sprintf("%016x%024x", uint64(n-i)*0x9E3779B97F4A7C15, n-i), Author: authors[i%5],
			When: gitDemoTime.Add(-time.Duration(i) * 37 * time.Minute), Subject: fmt.Sprintf("Chapter %d of the chronicle", n-i)}
		if i+1 < n {
			out[i].Parents = []string{fmt.Sprintf("%016x%024x", uint64(n-i-1)*0x9E3779B97F4A7C15, n-i-1)}
		}
	}
	if n > 0 {
		out[0].Refs = []string{"main", "origin/main"}
	}
	return out
}

func gitDemoGraph() []git.Commit {
	cs := []git.Commit{
		{Hash: "e7", Parents: []string{"e5", "f3"}, Subject: "Merge branch 'feature/lanes'", Refs: []string{"main"}},
		{Hash: "f3", Parents: []string{"f2"}, Subject: "Color lanes by branch"},
		{Hash: "e5", Parents: []string{"e4", "h1"}, Subject: "Merge hotfix"},
		{Hash: "h1", Parents: []string{"e3"}, Subject: "Fix the overture timing", Refs: []string{"hotfix"}},
		{Hash: "f2", Parents: []string{"f1"}, Subject: "Draw merge lines"},
		{Hash: "e4", Parents: []string{"e3"}, Subject: "Tune the ballroom palette"},
		{Hash: "f1", Parents: []string{"e3"}, Subject: "Start lane layout"},
		{Hash: "e3", Parents: []string{"e2"}, Subject: "Add the commit list"},
		{Hash: "e2", Parents: []string{"e1"}, Subject: "Add the blame view"},
		{Hash: "e1", Subject: "Initial commit", Refs: []string{"v1.0.0"}},
	}
	for i := range cs {
		cs[i].Author = []string{"Sakiko", "Mutsumi", "Uika"}[i%3]
		cs[i].When = gitDemoTime.Add(-time.Duration(i) * 2 * time.Hour)
	}
	return cs
}

func gitDemoBranches() []git.Branch {
	return []git.Branch{
		{Name: "main", Current: true, Upstream: "origin/main", Ahead: 2, Behind: 1},
		{Name: "feature/lanes", Upstream: "origin/feature/lanes", Ahead: 5},
		{Name: "fix/blame"},
		{Name: "origin/main", Remote: true},
		{Name: "origin/feature/lanes", Remote: true},
		{Name: "origin/release/1.1", Remote: true},
	}
}

func gitDiffViewerDemo(log func(string)) {
	split, plain, context := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(2.0)
	navigationDemo(func() {
		navigationCheck(split, "Side by side", log)
		navigationCheck(plain, "Plain text", log)
		navigationSlider(context, "Context", 1, 6, log)
	}, func() {
		type look struct {
			plain   bool
			context int
		}
		ui.DynamicOn(func() look { return look{plain.Get(), int(context.Get())} }, func(l look) {
			lang := "go"
			if l.plain {
				lang = ""
			}
			git.DiffViewer(gitDemoOld, gitDemoNew, git.DiffViewerOptions{SideBySide: split.Get, Context: l.context, Language: lang}).Style(s.Height(380))
		})
	})
}

func gitInlineDiffDemo(log func(string)) {
	from := ui.NewSignal("The court meets at noon in the east hall.")
	to := ui.NewSignal("The council meets at dusk in the east hall.")
	mono := ui.NewSignal(false)
	navigationDemo(func() {
		navigationCheck(mono, "Monospace", log)
	}, func() {
		old, _ := input.TextInput(from, input.TextInputOptions{Label: "Old line"})
		old.OnChange(func() { log("Old: " + from.Peek()) })
		now, _ := input.TextInput(to, input.TextInputOptions{Label: "New line"})
		now.OnChange(func() { log("New: " + to.Peek()) })
		ui.DynamicOn(mono.Get, func(on bool) {
			git.InlineDiff(from, to, git.InlineDiffOptions{Mono: on})
		})
	})
}

func gitThreeWayMergeDemo(log func(string)) {
	merge, disabled := &git.ThreeWayMergeState{}, ui.NewSignal(false)
	base := "title: Overture\ntempo: 96\nkey: D minor\nlength: 4:10\nhall: east"
	ours := "title: Overture\ntempo: 104\nkey: D minor\nlength: 4:10\nhall: east\nencore: yes"
	theirs := "title: Overture\ntempo: 92\nkey: D minor\nlength: 4:30\nhall: east"
	navigationDemo(func() {
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.ThreeWayMerge(merge, base, ours, theirs).Style(s.Height(360)).Disabled(disabled).OnChange(func() {
			done, total := merge.Resolved()
			log(fmt.Sprintf("Changed: %d of %d resolved", done, total))
		})
		ui.Text(merge.Result).Style(s.Font("monospace"), s.TextColor(core.Tokens().TextMuted))
	})
}

func gitConflictResolverDemo(log func(string)) {
	res, disabled := &git.ConflictResolverState{}, ui.NewSignal(false)
	text := "# Program\n<<<<<<< HEAD\nOpening: Overture in D minor\n=======\nOpening: Prelude in G major\n>>>>>>> feature/program\nInterval: 15 minutes\n<<<<<<< HEAD\nFinale: Masquerade\n=======\nFinale: Ave Mujica\n>>>>>>> feature/program"
	navigationDemo(func() {
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.ConflictResolver(res, text).Disabled(disabled).OnChange(func() {
			done, total := res.Resolved()
			log(fmt.Sprintf("Changed: %d of %d resolved", done, total))
		})
	})
}

func gitChangesListDemo(log func(string)) {
	list, disabled := &git.ChangesListState{}, ui.NewSignal(false)
	files := ui.NewSignalFunc([]git.ChangedFile{
		{Path: "commit_graph.go", Status: git.GitAdded, Staged: true},
		{Path: "internal/git.go", Status: git.GitModified},
		{Path: "docs/old.md", Status: git.GitDeleted},
		{Path: "notes.txt", Status: git.GitUntracked},
		{Path: "icons/svg/tag.svg", Status: git.GitRenamed},
	}, nil)
	navigationDemo(func() {
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.ChangesList(list, files, git.ChangesListOptions{OnAction: func(a, path string) {
			log("Action: " + a + " " + path)
			files.Set(gitStage(files.Peek(), a, path))
		}}).Style(s.Height(320)).Disabled(disabled).OnChange(func() {
			if i := list.Selected(); i >= 0 {
				log("Selected: " + files.Peek()[i].Path)
			}
		})
	})
}

// gitStage applies a stage action to a copy of files.
func gitStage(files []git.ChangedFile, action, path string) []git.ChangedFile {
	out := append([]git.ChangedFile(nil), files...)
	for i := range out {
		switch {
		case action == "stage_all":
			out[i].Staged = true
		case action == "unstage_all":
			out[i].Staged = false
		case out[i].Path == path:
			out[i].Staged = action == "stage"
		}
	}
	return out
}

func gitCommitInputDemo(log func(string)) {
	msg := ui.NewSignal(git.CommitMessage{})
	busy, disabled := ui.NewSignal(false), ui.NewSignal(false)
	c := ui.Current()
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	submit := func(amend bool) {
		log(fmt.Sprintf("Submit: amend=%v title=%q", amend, msg.Peek().Title))
		busy.Set(true)
		cancel = c.After(1200*time.Millisecond, func() {
			busy.Set(false)
			msg.Set(git.CommitMessage{})
			log("Committed")
		})
	}
	navigationDemo(func() {
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		git.CommitInput(msg, func() { submit(false) }, git.CommitInputOptions{Busy: busy.Get, OnAmend: func() { submit(true) }}).Disabled(disabled)
	})
}

func gitCommitGraphDemo(log func(string)) {
	selected, big := ui.NewSignal(""), ui.NewSignal(false)
	small, large := gitDemoGraph(), gitDemoCommits(100000)
	chosen := func(open bool) {
		if hash := selected.Peek(); hash != "" {
			log(fmt.Sprintf("Selected %s, open=%v", hash[:min(7, len(hash))], open))
		}
	}
	navigationDemo(func() {
		navigationCheck(big, "100,000 commits", log)
	}, func() {
		ui.DynamicOn(big.Get, func(all bool) {
			commits := small
			if all {
				commits = large
			}
			git.CommitGraph(selected, commits, git.CommitGraphOptions{OnSubmit: func(git.Commit) { chosen(true) }}).
				Style(s.Height(380)).OnChange(func() { chosen(false) })
		})
	})
}

func gitCommitListDemo(log func(string)) {
	selected, loading := ui.NewSignal(""), ui.NewSignal(false)
	commits := gitDemoCommits(40)
	chosen := func(open bool) {
		if hash := selected.Peek(); hash != "" {
			log(fmt.Sprintf("Selected %s, open=%v", hash[:7], open))
		}
	}
	navigationDemo(func() {
		navigationCheck(loading, "Loading more", log)
	}, func() {
		status := func() data.DataStatus {
			if loading.Get() {
				return data.DataLoadingMore
			}
			return data.DataReady
		}
		git.CommitList(selected, commits, git.CommitListOptions{Status: status, OnSubmit: func(git.Commit) { chosen(true) }}).
			Style(s.Height(360)).OnChange(func() { chosen(false) })
	})
}

func gitBranchSelectorDemo(log func(string)) {
	branch := ui.NewSignal("main")
	create, disabled := ui.NewSignal(true), ui.NewSignal(false)
	branches := ui.NewSignalFunc(gitDemoBranches(), nil)
	navigationDemo(func() {
		navigationCheck(create, "Allow create", log)
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		ui.DynamicOn(create.Get, func(allow bool) {
			git.BranchSelector(branch, branches, git.BranchSelectorOptions{AllowCreate: allow, OnCreate: func(name string) {
				log("Create: " + name)
				branches.Set(append(slices.Clone(branches.Peek()), git.Branch{Name: name}))
				branch.Set(name)
			}}).Disabled(disabled).OnChange(func() { log("Changed: " + branch.Peek()) })
		})
	})
}

func gitBranchListDemo(log func(string)) {
	selected := ui.NewSignal("")
	actions := []git.GitAction{{ID: "checkout", Label: "Check out", Icon: "git-branch"}, {ID: "delete", Label: "Delete", Icon: "trash-2"}}
	git.BranchList(selected, gitDemoBranches(), git.BranchListOptions{Actions: actions, OnAction: func(a, name string) {
		log("Action: " + a + " " + name)
	}}).Style(s.Height(300)).OnChange(func() {
		if key := selected.Peek(); key != "" {
			log("Selected: " + key)
		}
	})
}

func gitTagListDemo(log func(string)) {
	selected := ui.NewSignal("")
	tags := []git.GitTag{
		{Name: "v1.1.0", Target: "9e3779b97f4a7c15", Annotation: "Five hundred components"},
		{Name: "v1.0.0", Target: "3c6ef372fe94f82a", Annotation: "The first hundred"},
		{Name: "nightly", Target: "daa66d2c7ddf743f"},
	}
	git.TagList(selected, tags, git.TagListOptions{OnAction: func(_, hash string) { log("Jump to " + hash[:7]) }}).
		Style(s.Height(220)).OnChange(func() {
		if key := selected.Peek(); key != "" {
			log("Selected: " + key)
		}
	})
}

func gitStashListDemo(log func(string)) {
	selected := ui.NewSignal("")
	stashes := ui.NewSignalFunc([]git.Stash{
		{Ref: "stash@{0}", Message: "WIP on main: lane colors", Branch: "main"},
		{Ref: "stash@{1}", Message: "Try serif headings", Branch: "feature/type"},
		{Ref: "stash@{2}", Message: "Blame hover experiment", Branch: "fix/blame"},
	}, nil)
	git.StashList(selected, stashes, git.StashListOptions{OnAction: func(a, ref string) {
		log("Action: " + a + " " + ref)
		if a != "apply" {
			stashes.Set(slices.DeleteFunc(slices.Clone(stashes.Peek()), func(st git.Stash) bool { return st.Ref == ref }))
		}
	}}).Style(s.Height(240))
}

func gitBlameViewDemo(log func(string)) {
	var lines []git.BlameLine
	for i, l := range strings.Split(strings.TrimSuffix(gitDemoNew, "\n"), "\n") {
		who := []git.BlameLine{
			{Hash: "9e3779b97f4a7c15", Author: "Sakiko", When: gitDemoTime, Summary: "Create the court package"},
			{Hash: "3c6ef372fe94f82a", Author: "Uika", When: gitDemoTime.Add(-48 * time.Hour), Summary: "Greet guests by title"},
		}[min(i/4%2, 1)]
		who.Text = l
		lines = append(lines, who)
	}
	git.BlameView(lines, git.BlameViewOptions{Language: "go"}).Style(s.Height(380))
	ui.Text("Hover the left column for commit details.").Style(s.TextColor(core.Tokens().TextMuted))
}

func gitFileHistoryDemo(log func(string)) {
	selected := ui.NewSignal("")
	git.FileHistory(selected, "court/greet.go", gitDemoCommits(12), git.FileHistoryOptions{OnAction: func(_, hash string) {
		log("Diff at " + hash[:7])
	}}).Style(s.Height(360)).OnChange(func() {
		if key := selected.Peek(); key != "" {
			log("Selected: " + key[:7])
		}
	})
}
