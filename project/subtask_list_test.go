package project

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func subtaskSample() []Subtask {
	return []Subtask{{ID: "a", Title: "Sketch", Done: true}, {ID: "b", Title: "Score"}, {ID: "c", Title: "Rehearse"}}
}

func subtaskTester(subs *ui.Signal[[]Subtask], n *int, disabled ...bool) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				SubtaskList(subs, SubtaskListOptions{}).Disabled(len(disabled) > 0).OnChange(func() { *n++ })
			})
		})
	}, 480, 480)
}

func subtaskTitles(s []Subtask) string {
	out := ""
	for _, x := range s {
		out += x.ID
	}
	return out
}

func TestSubtaskListProgressCheckAdd(t *testing.T) {
	subs, n := sig(subtaskSample()), 0
	tt := subtaskTester(subs, &n)
	if !tt.HasText("1 of 3 done") {
		t.Fatalf("progress %v", tt.Texts())
	}
	_ = tt.Click("Score")
	if !subs.Peek()[1].Done || !tt.HasText("2 of 3 done") {
		t.Fatal("check")
	}
	_ = tt.Click("Add a subtask")
	tt.Type("Bow")
	tt.Key(0, ui.KeyEnter)
	if len(subs.Peek()) != 4 || subs.Peek()[3].Title != "Bow" || subs.Peek()[3].ID != "sub-4" || !tt.HasText("2 of 4 done") {
		t.Fatalf("add %+v", subs.Peek())
	}
	_ = tt.Click("Remove Sketch")
	if subtaskTitles(subs.Peek()) != "bcsub-4" || n != 3 {
		t.Fatalf("remove %v (%d)", subtaskTitles(subs.Peek()), n)
	}
}

func TestSubtaskListReorder(t *testing.T) {
	subs, n := sig(subtaskSample()), 0
	tt := subtaskTester(subs, &n)
	_ = tt.Click("Rehearse")
	tt.Key(ui.Alt, ui.KeyUp)
	if subtaskTitles(subs.Peek()) != "acb" {
		t.Fatalf("Alt+Up %v", subtaskTitles(subs.Peek()))
	}
	g, _ := tt.Find("Drag Sketch")
	target, _ := tt.Find("Drag Score")
	calDrag(tt, g.X+g.W/2, g.Y+g.H/2, target.X+40, target.Y+target.H/2)
	if subtaskTitles(subs.Peek()) != "cba" {
		t.Fatalf("drag %v", subtaskTitles(subs.Peek()))
	}
}

func TestSubtaskListDisabledAndInvalid(t *testing.T) {
	subs, n := sig(subtaskSample()), 0
	tt := subtaskTester(subs, &n, true)
	_ = tt.Click("Score")
	_ = tt.Click("Remove Sketch")
	g, _ := tt.Find("Drag Sketch")
	calDrag(tt, g.X+g.W/2, g.Y+g.H/2, g.X+g.W/2, g.Y+120)
	if n != 0 || subtaskTitles(subs.Peek()) != "abc" || subs.Peek()[1].Done {
		t.Fatal("disabled list changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for repeated IDs")
		}
	}()
	bad := sig([]Subtask{{ID: "x"}, {ID: "x"}})
	subtaskTester(bad, &n)
}

func TestSubtaskListSnapshot(t *testing.T) {
	subs := sig(subtaskSample())
	snapshot(t, "subtask_list", 440, 240, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { SubtaskList(subs, SubtaskListOptions{}) })
	})
}

func TestSubtaskListLargeData(t *testing.T) {
	subs := make([]Subtask, 100000)
	for i := range subs {
		subs[i] = Subtask{ID: fmt.Sprint(i), Title: "Step"}
	}
	n := 0
	tt := subtaskTester(sig(subs), &n)
	if built := len(tt.Texts()); built > 200 {
		t.Fatalf("built %d labels", built)
	}
}
