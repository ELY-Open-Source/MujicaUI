package project

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

var kanbanColumns3 = []KanbanColumn{{Status: "todo"}, {Status: "doing", WIP: 3}, {Status: "review"}, {Status: "done"}}

type kanbanProbe struct {
	tasks    *ui.Signal[[]Task]
	cols     *ui.Signal[[]KanbanColumn]
	disabled bool
	moves    []KanbanMove
	opened   []string
}

func (p *kanbanProbe) tester() *ui.Tester {
	if p.cols == nil {
		p.cols = sig(kanbanColumns3)
	}
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Height(560), s.Padding(8)).Children(func() {
				KanbanBoard(p.tasks, KanbanBoardOptions{Columns: p.cols.Get, Statuses: projStatuses, Members: projMembers, Labels: projLabels,
					OnMove: func(m KanbanMove) { p.moves = append(p.moves, m) },
					OnOpen: func(id string) { p.opened = append(p.opened, id) }}).Disabled(p.disabled)
			})
		})
	}, 1240, 600)
}

// kanbanOrder lists IDs per status in slice order.
func kanbanOrder(tasks []Task, status string) string {
	var out []string
	for _, t := range tasks {
		if t.Status == status {
			out = append(out, t.ID)
		}
	}
	return strings.Join(out, ",")
}

func TestKanbanBoardDragAcrossAndWithin(t *testing.T) {
	p := &kanbanProbe{tasks: sig(projTasks())}
	tt := p.tester()
	src, _ := tt.Find("AVE-1 Write the overture")
	dst, _ := tt.Find("AVE-4 Rehearse act two")
	calDrag(tt, src.X+20, src.Y+20, dst.X+20, dst.Y+10)
	if kanbanOrder(p.tasks.Peek(), "review") != "AVE-1,AVE-4" || kanbanOrder(p.tasks.Peek(), "todo") != "" || len(p.moves) != 1 ||
		p.moves[0] != (KanbanMove{ID: "AVE-1", From: "todo", To: "review", Index: 0}) {
		t.Fatalf("drag onto a card: %v %+v", kanbanOrder(p.tasks.Peek(), "review"), p.moves)
	}
	src, _ = tt.Find("AVE-2 Tune the organ")
	col, _ := tt.Find("In Progress")
	calDrag(tt, src.X+20, src.Y+20, col.X+20, col.Y+400)
	if kanbanOrder(p.tasks.Peek(), "doing") != "AVE-3,AVE-2" {
		t.Fatalf("drag to the column end: %v", kanbanOrder(p.tasks.Peek(), "doing"))
	}
}

func TestKanbanBoardKeyboardMoves(t *testing.T) {
	p := &kanbanProbe{tasks: sig(projTasks())}
	tt := p.tester()
	_ = tt.Click("AVE-2 Tune the organ")
	tt.Key(ui.Alt, ui.KeyDown)
	if kanbanOrder(p.tasks.Peek(), "doing") != "AVE-3,AVE-2" || !tt.Focused("AVE-2 Tune the organ") {
		t.Fatalf("Alt+Down %v", kanbanOrder(p.tasks.Peek(), "doing"))
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if kanbanOrder(p.tasks.Peek(), "review") != "AVE-4,AVE-2" || !tt.Focused("AVE-2 Tune the organ") {
		t.Fatalf("Alt+Right %v", kanbanOrder(p.tasks.Peek(), "review"))
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if kanbanOrder(p.tasks.Peek(), "review") != "AVE-2,AVE-4" {
		t.Fatalf("Alt+Up %v", kanbanOrder(p.tasks.Peek(), "review"))
	}
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 2 || p.opened[1] != "AVE-2" {
		t.Fatalf("opened %v", p.opened)
	}
}

func TestKanbanBoardWIPLimit(t *testing.T) {
	p := &kanbanProbe{tasks: sig(projTasks()), cols: sig([]KanbanColumn{{Status: "todo"}, {Status: "doing", WIP: 2}, {Status: "review"}, {Status: "done"}})}
	tt := p.tester()
	if !tt.HasText("2 of 2 cards") {
		t.Fatalf("WIP count %v", tt.Texts())
	}
	_ = tt.Click("AVE-1 Write the overture")
	tt.Key(ui.Alt, ui.KeyRight)
	if kanbanOrder(p.tasks.Peek(), "todo") != "AVE-1" || !tt.HasText("In Progress is at its limit of 2 cards.") {
		t.Fatalf("WIP not enforced: %v", tt.Texts())
	}
	p.cols.Set([]KanbanColumn{{Status: "todo"}, {Status: "doing", WIP: 1}, {Status: "review"}, {Status: "done"}})
	tt.Frame()
	if !tt.HasText("1 over the limit") {
		t.Fatal("over-limit warning missing")
	}
}

func TestKanbanBoardDisabledAndInvalid(t *testing.T) {
	p := &kanbanProbe{tasks: sig(projTasks()), disabled: true}
	tt := p.tester()
	src, _ := tt.Find("AVE-1 Write the overture")
	dst, _ := tt.Find("AVE-4 Rehearse act two")
	calDrag(tt, src.X+20, src.Y+20, dst.X+20, dst.Y+10)
	_ = tt.Click("AVE-1 Write the overture")
	tt.Key(ui.Alt, ui.KeyRight)
	if len(p.moves) != 0 || len(p.opened) != 0 || kanbanOrder(p.tasks.Peek(), "todo") != "AVE-1" {
		t.Fatal("disabled board changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for a repeated column")
		}
	}()
	q := &kanbanProbe{tasks: sig(projTasks()), cols: sig([]KanbanColumn{{Status: "todo"}, {Status: "todo"}})}
	q.tester()
}

func TestKanbanBoardLargeData(t *testing.T) {
	var many []Task
	for i := range 100000 {
		many = append(many, Task{ID: fmt.Sprintf("BIG-%d", i+1), Title: "Card", Status: kanbanColumns3[i%4].Status})
	}
	p := &kanbanProbe{tasks: sig(many), cols: sig([]KanbanColumn{{Status: "todo"}, {Status: "doing"}, {Status: "review"}, {Status: "done"}})}
	tt := p.tester()
	if n := len(tt.Texts()); n > 600 {
		t.Fatalf("built %d labels", n)
	}
}

func TestKanbanBoardSnapshot(t *testing.T) {
	tasks := projTasks()
	snapshot(t, "kanban_board", 1240, 460, func() {
		ui.Column().Style(s.Height(460), s.Padding(16)).Children(func() {
			KanbanBoard(sig(tasks), KanbanBoardOptions{Columns: sig(kanbanColumns3).Get, Statuses: projStatuses, Members: projMembers, Labels: projLabels})
		})
	})
}

func TestKanbanBoardColumnChanges(t *testing.T) {
	p := &kanbanProbe{tasks: sig(projTasks()), cols: sig([]KanbanColumn{{Status: "todo"}, {Status: "doing"}})}
	tt := p.tester()
	p.cols.Set([]KanbanColumn{{Status: "done"}, {Status: "review"}, {Status: "doing"}})
	tt.Frame()
	_, hall := tt.Find("AVE-5 Book the hall")
	_, act := tt.Find("AVE-4 Rehearse act two")
	if !hall || !act {
		t.Fatalf("columns retain old indexes %v", tt.Texts())
	}
}

func TestKanbanBoardForeignDrop(t *testing.T) {
	left := sig([]Task{{ID: "A-1", Title: "First", Status: "todo"}})
	right := sig([]Task{{ID: "B-1", Title: "Second", Status: "todo"}})
	cols := []KanbanColumn{{Status: "todo"}}
	opts := KanbanBoardOptions{Columns: func() []KanbanColumn { return cols }, Statuses: projStatuses}
	tt := ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Row().Style(s.Height(400)).Children(func() {
				ui.Box().Style(s.Width(300), s.Height(400)).Children(func() { KanbanBoard(left, opts) })
				ui.Box().Style(s.Width(300), s.Height(400)).Children(func() { KanbanBoard(right, opts) })
			})
		})
	}, 640, 420)
	src, _ := tt.Find("A-1 First")
	dst, _ := tt.Find("B-1 Second")
	calDrag(tt, src.X+20, src.Y+20, dst.X+20, dst.Y+10)
	if l, r := left.Peek(), right.Peek(); len(l) != 1 || l[0].ID != "A-1" || len(r) != 1 || r[0].ID != "B-1" {
		t.Fatal("foreign drop changed another board")
	}
}
