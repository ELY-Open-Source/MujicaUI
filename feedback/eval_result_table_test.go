package feedback

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func evalSample() []EvalCase {
	return []EvalCase{
		{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true},
		{ID: "c2", Name: "Refuses forgery", Score: 0.41},
		{ID: "c3", Name: "Summarizes letter", Score: 0.87, Passed: true},
	}
}

func TestEvalResultTableSummaryAndDiff(t *testing.T) {
	sort := ui.NewSignal(ui.SortOrder{})
	diff := ""
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(400)).Children(func() {
			EvalResultTable(ui.NewSignal(""), evalSample(), EvalResultTableOptions{Sort: sort, OnDiff: func(id string) { diff = id }}).Style(s.Grow(1))
		})
	}, 700, 420)
	for _, want := range []string{"2 of 3 passed", "0.41", "Fail", "Pass"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q: %q", want, tt.Texts())
		}
	}
	click(t, tt, "View differences for Refuses forgery")
	if diff != "c2" {
		t.Fatalf("diff %q", diff)
	}
	click(t, tt, "Score")
	if sort.Peek().Column != "score" {
		t.Fatalf("sort %+v", sort.Peek())
	}
}

func TestEvalResultTableSelection(t *testing.T) {
	selected, changes := ui.NewSignal(""), 0
	tt := motionFrames(t, func() {
		EvalResultTable(selected, evalSample(), EvalResultTableOptions{}).Style(s.Height(300)).OnChange(func() { changes++ })
	}, 700, 400)
	click(t, tt, "Refuses forgery")
	if selected.Peek() != "c2" || changes != 1 {
		t.Fatalf("selected %q changes %d", selected.Peek(), changes)
	}
	a := encode(t, tt.Image())
	selected.Set("c3")
	tt.Frame()
	if slices.Equal(a, encode(t, tt.Image())) || changes != 1 {
		t.Fatalf("app's set not shown, changes %d", changes)
	}
}

func TestEvalResultTableInvalid(t *testing.T) {
	for _, cases := range [][]EvalCase{{{Name: "x"}}, {{ID: "a", Score: nanValue()}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", cases)
				}
			}()
			ui.Render(used(func() { EvalResultTable(ui.NewSignal(""), cases, EvalResultTableOptions{}) }), 300, 200, 1)
		}()
	}
}

func TestEvalResultTableSnapshot(t *testing.T) {
	cases, selected := evalSample(), ui.NewSignal("")
	snapshot(t, "eval_result_table", 640, 300, func() {
		ui.Column().Style(s.Padding(16), s.Height(300)).Children(func() {
			EvalResultTable(selected, cases, EvalResultTableOptions{}).Style(s.Grow(1))
		})
	})
}

func TestEvalResultTableDuplicateIDs(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate case IDs accepted")
		}
	}()
	ui.Render(used(func() { EvalResultTable(ui.NewSignal(""), []EvalCase{{ID: "a"}, {ID: "a"}}, EvalResultTableOptions{}) }), 500, 300, 1)
}

func TestEvalResultTableDisabledKeyboardDiff(t *testing.T) {
	disabled := ui.NewSignal(false)
	diffs := 0
	tt := motionFrames(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			EvalResultTable(ui.NewSignal(""), evalSample(), EvalResultTableOptions{OnDiff: func(string) { diffs++ }}).Style(s.Height(300))
		})
	}, 700, 400)
	tabTo(t, tt, "View differences for Greets by title")
	for i := 0; i < 8 && diffs == 0; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
	}
	if diffs != 1 {
		t.Fatalf("keyboard diffs %d", diffs)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("View differences for Greets by title")
	if diffs != 1 {
		t.Fatalf("disabled diffs %d", diffs)
	}
}

func TestEvalResultTableLargeDataAndVersion(t *testing.T) {
	cases := make([]EvalCase, 100000)
	for i := range cases {
		cases[i] = EvalCase{ID: strconv.Itoa(i), Name: "Case " + strconv.Itoa(i), Score: 1, Passed: true}
	}
	version := ui.NewSignal(0)
	tt := motionFrames(t, func() {
		EvalResultTable(ui.NewSignal(""), cases, EvalResultTableOptions{Version: version.Get}).Style(s.Height(300))
	}, 700, 400)
	built := 0
	for _, x := range tt.Texts() {
		if x == "1.00" {
			built++
		}
	}
	if built == 0 || built > 30 || !tt.HasText("100000 of 100000 passed") {
		t.Fatalf("rows %d summary missing", built)
	}
	cases[0].Passed = false
	version.Set(1)
	tt.Frame()
	if !tt.HasText("99999 of 100000 passed") {
		t.Fatal("stale summary")
	}
}
