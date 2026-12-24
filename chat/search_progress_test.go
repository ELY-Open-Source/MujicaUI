package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func searchStages(done int) []SearchStage {
	labels := []string{"Planning queries", "Searching the web", "Reading sources", "Writing the answer"}
	out := make([]SearchStage, len(labels))
	for i, l := range labels {
		out[i] = SearchStage{ID: l, Label: l, Done: i < done}
	}
	return out
}

// searchRun is the caller's state behind a SearchProgress.
type searchRun struct {
	query       string
	read, total int
	stages      []SearchStage
	done        bool
}

func searchOptions(run *ui.Signal[*searchRun]) SearchProgressOptions {
	return SearchProgressOptions{
		Query:  func() string { return run.Get().query },
		Read:   func() int { return run.Get().read },
		Total:  func() int { return run.Get().total },
		Stages: func() []SearchStage { return run.Get().stages },
		Done:   func() bool { return run.Get().done },
	}
}

func TestSearchProgressFoldsWhenDone(t *testing.T) {
	run := ui.NewSignal(&searchRun{query: "Versailles 1682", read: 3, total: 8, stages: searchStages(2)})
	changes := 0
	tt := chatTester(500, 300, func() { SearchProgress(searchOptions(run)).OnChange(func() { changes++ }) })
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	for _, text := range []string{"Searching for “Versailles 1682”", "Read 3 of 8 sources", "Reading sources"} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %q", text, tt.Texts())
		}
	}
	run.Set(&searchRun{query: "Versailles 1682", read: 8, total: 8, stages: searchStages(4), done: true})
	tt.Frame()
	if !tt.HasText("Searched “Versailles 1682”, read 8 sources") || tt.HasText("Reading sources") || changes != 0 {
		t.Fatalf("done: changes %d, %q", changes, tt.Texts())
	}
	_ = tt.Click("Searched “Versailles 1682”, read 8 sources")
	if !tt.HasText("Reading sources") || changes != 1 {
		t.Fatalf("finished search does not open again (changes %d)", changes)
	}
}

func TestSearchProgressBadCounts(t *testing.T) {
	mustPanic(t, "mujica: SearchProgress needs a Query and 0 <= Read <= Total", func() {
		render(func() {
			SearchProgress(SearchProgressOptions{Query: func() string { return "q" }, Read: func() int { return 3 }, Total: func() int { return 1 }})
		})
	})
	mustPanic(t, "mujica: SearchProgress", func() { render(func() { SearchProgress(SearchProgressOptions{}) }) })
}

func TestSearchProgressReopensForNextSearch(t *testing.T) {
	run := ui.NewSignal(&searchRun{query: "first", read: 1, total: 2, stages: []SearchStage{{ID: "a", Label: "First stage"}}})
	tt := chatTester(400, 300, func() { SearchProgress(searchOptions(run)) })
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	run.Set(&searchRun{query: "first", read: 1, total: 2, done: true})
	tt.Frame()
	run.Set(&searchRun{query: "second", total: 3, stages: []SearchStage{{ID: "b", Label: "Next stage"}}})
	tt.Frame()
	if !tt.HasText("Next stage") || !tt.HasText("Read 0 of 3 sources") {
		t.Fatalf("next search remains folded: %q", tt.Texts())
	}
}

func TestSearchProgressSnapshot(t *testing.T) {
	snapshot(t, "search_progress", 440, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			SearchProgress(searchOptions(ui.NewSignal(&searchRun{query: "Versailles 1682", read: 3, total: 8, stages: searchStages(2)})))
			SearchProgress(searchOptions(ui.NewSignal(&searchRun{query: "Hall of Mirrors", read: 5, total: 5, stages: searchStages(4), done: true})))
		})
	})
}
