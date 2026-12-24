package project

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type taskListProbe struct {
	tasks          *ui.Signal[[]Task]
	filter         *ui.Signal[TaskFilter]
	opts           TaskListOptions
	disabled       bool
	changed, opens []string
}

func (p *taskListProbe) tester() *ui.Tester {
	p.opts.Members, p.opts.Statuses, p.opts.Today = projMembers, projStatuses, calendarToday
	p.opts.OnEdit = func(id string) { p.changed = append(p.changed, id) }
	p.opts.OnOpen = func(id string) { p.opens = append(p.opens, id) }
	if p.filter == nil {
		p.filter = ui.NewSignal(TaskShowAll)
	}
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Height(560), s.Padding(8)).Children(func() {
				TaskList(p.tasks, p.filter, p.opts).Disabled(p.disabled)
			})
		})
	}, 640, 580)
}

func groupBy(g TaskGrouping) func() TaskGrouping { return func() TaskGrouping { return g } }

func textIndex(texts []string, s string) int {
	for i, x := range texts {
		if x == s {
			return i
		}
	}
	return -1
}

func TestTaskListGroupsAndFilter(t *testing.T) {
	p := &taskListProbe{tasks: sig(projTasks()), opts: TaskListOptions{GroupBy: groupBy(TaskGroupStatus)}}
	tt := p.tester()
	tx := tt.Texts()
	// The sticky header is listed last, so groups are ordered by where they stand.
	top := func(name string) int {
		if r, ok := tt.Find(name); ok {
			return int(r.Y)
		}
		return -1
	}
	todo, doing, review, done := top("Todo"), top("In Progress"), top("In Review"), top("Done")
	if !(todo >= 0 && todo < doing && doing < review && review < done) || textIndex(tx, "Backlog") >= 0 {
		t.Fatalf("groups %d %d %d %d in %v", todo, doing, review, done, tx)
	}
	_ = tt.Click("Open 4")
	if p.filter.Peek() != TaskShowOpen || tt.HasText("Book the hall") || !tt.HasText("Tune the organ") {
		t.Fatalf("open filter %v", tt.Texts())
	}
	_ = tt.Click("Done 1")
	if tt.HasText("Tune the organ") || !tt.HasText("Book the hall") {
		t.Fatal("done filter")
	}
	// The check box has the title as its name too.
	title, _ := tt.AccessByRole(ui.RoleButton, "Book the hall")
	tt.ClickAt(title.Bounds.Center())
	if len(p.opens) != 1 || p.opens[0] != "AVE-5" {
		t.Fatalf("opened %v", p.opens)
	}
}

func TestTaskListPriorityGroupsAndEdit(t *testing.T) {
	p := &taskListProbe{tasks: sig(projTasks()), opts: TaskListOptions{GroupBy: groupBy(TaskGroupPriority)}}
	tt := p.tester()
	tx := tt.Texts()
	if u, h := textIndex(tx, "Urgent"), textIndex(tx, "High"); u < 0 || u > h {
		t.Fatalf("priority order %v", tx)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if len(p.changed) != 1 || !p.tasks.Peek()[1].Done {
		t.Fatalf("keyboard check %v %+v", p.changed, p.tasks.Peek()[1])
	}
}

func TestTaskListDisabledEmptyInvalid(t *testing.T) {
	p := &taskListProbe{tasks: sig(projTasks()), disabled: true}
	tt := p.tester()
	_ = tt.Click("Done 1")
	_ = tt.Click("Write the overture")
	if p.filter.Peek() != TaskShowAll || len(p.opens) != 0 {
		t.Fatal("disabled list reacted")
	}
	q := &taskListProbe{tasks: sig([]Task{})}
	if tt := q.tester(); !tt.HasText("No tasks here.") {
		t.Fatal("no empty state")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	bad := &taskListProbe{tasks: sig([]Task{}), filter: ui.NewSignal(TaskFilter(7))}
	bad.tester()
}

func TestTaskListLargeData(t *testing.T) {
	var many []Task
	for i := range 100000 {
		many = append(many, Task{ID: fmt.Sprintf("BIG-%d", i+1), Title: "Task", Status: "todo", Priority: Priority(i % 5)})
	}
	p := &taskListProbe{tasks: sig(many), opts: TaskListOptions{GroupBy: groupBy(TaskGroupPriority)}}
	tt := p.tester()
	if n := len(tt.Texts()); n > 200 {
		t.Fatalf("built %d labels", n)
	}
}

func TestTaskListSnapshot(t *testing.T) {
	tasks, filter := sig(projTasks()), ui.NewSignal(TaskShowAll)
	snapshot(t, "task_list", 600, 420, func() {
		ui.Column().Style(s.Height(420), s.Padding(8)).Children(func() {
			TaskList(tasks, filter, TaskListOptions{GroupBy: groupBy(TaskGroupStatus), Statuses: projStatuses, Members: projMembers, Today: calendarToday})
		})
	})
}

func TestTaskListCompletionRefreshesCounts(t *testing.T) {
	p := &taskListProbe{tasks: sig(projTasks())}
	tt := p.tester()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !tt.HasText("Open 3") || !tt.HasText("Done 2") {
		t.Fatal("completion left cached filter counts")
	}
}

func TestTaskListFilterHitAreas(t *testing.T) {
	for _, density := range []theme.Density{theme.Compact, theme.Default, theme.Comfortable} {
		tasks, filter := sig(projTasks()), ui.NewSignal(TaskShowAll)
		tt := ui.NewTester(func() {
			core.Use(func() core.Settings { return core.Settings{Density: density} }, func() {
				ui.Box().Style(s.Height(300)).Children(func() { TaskList(tasks, filter, TaskListOptions{Members: projMembers}) })
			})
		}, 600, 320)
		for _, label := range []string{"All 5", "Open 4", "Done 1"} {
			r, ok := tt.Find(label)
			if !ok || r.W < 28 || r.H < 28 {
				t.Fatalf("density %v, %s: bounds %v", density, label, r)
			}
		}
	}
}
