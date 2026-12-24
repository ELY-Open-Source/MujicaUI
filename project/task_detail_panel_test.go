package project

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type detailProbe struct {
	task             *ui.Signal[Task]
	disabled         bool
	changes, closes  int
	activityRendered bool
}

func (p *detailProbe) tester() *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Box().Style(s.Width(420)).Children(func() {
					TaskDetailPanel(p.task, TaskDetailPanelOptions{Statuses: projStatuses, Members: projMembers, Labels: projLabels,
						Today: calendarToday, OnClose: func() { p.closes++ }, Activity: func() {
							p.activityRendered = true
							ui.Text("Sakiko opened this task")
						}}).Disabled(p.disabled).OnChange(func() { p.changes++ })
				})
			})
		})
	}, 640, 1200)
}

func TestTaskDetailPanelEditsFields(t *testing.T) {
	p := &detailProbe{task: sig(projTasks()[0])}
	tt := p.tester()
	if !tt.HasText("Sakiko opened this task") || !tt.HasText("Activity") {
		t.Fatal("activity slot missing")
	}
	_ = tt.Click("Todo")
	_ = tt.Click("In Review")
	_ = tt.Click("Tomorrow")
	_ = tt.Click("Add a subtask")
	tt.Type("Copy parts")
	tt.Key(0, ui.KeyEnter)
	if p.task.Peek().Status != "review" || p.task.Peek().Due != oct(6) || len(p.task.Peek().Subtasks) != 1 || p.changes != 3 {
		t.Fatalf("edited %+v (%d changes)", p.task.Peek(), p.changes)
	}
	_ = tt.Click("Title")
	tt.Command("selectAll")
	tt.Type("Write the requiem")
	if p.task.Peek().Title != "Write the requiem" {
		t.Fatalf("title %q", p.task.Peek().Title)
	}
	_ = tt.Click("Close details")
	if p.closes != 1 {
		t.Fatal("close not reported")
	}
}

func TestTaskDetailPanelDisabled(t *testing.T) {
	p := &detailProbe{task: sig(projTasks()[0]), disabled: true}
	tt := p.tester()
	_ = tt.Click("Tomorrow")
	_ = tt.Click("Title")
	tt.Type("x")
	_ = tt.Click("Close details")
	if p.changes != 0 || p.closes != 0 || p.task.Peek().Title != "Write the overture" {
		t.Fatalf("disabled panel changed %+v", p.task.Peek())
	}
}

func TestTaskDetailPanelSnapshot(t *testing.T) {
	one := projTasks()[1]
	one.Subtasks = []Subtask{{ID: "s1", Title: "Replace the pipes", Done: true}, {ID: "s2", Title: "Tune by ear"}}
	task := sig(one)
	snapshot(t, "task_detail_panel", 460, 900, func() {
		ui.Box().Style(s.Width(420), s.Margin(16)).Children(func() {
			TaskDetailPanel(task, TaskDetailPanelOptions{Statuses: projStatuses, Members: projMembers, Labels: projLabels,
				Today: calendarToday, Activity: func() { ui.Text("Mutsumi moved this to In Progress") }})
		})
	})
}

func TestTaskDetailPanelAncestorDisableClosesLabels(t *testing.T) {
	task, disabled := sig(projTasks()[0]), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Disabled(disabled.Get).Children(func() {
				TaskDetailPanel(task, TaskDetailPanelOptions{Statuses: projStatuses, Members: projMembers, Labels: projLabels})
			})
		})
	}, 600, 1000)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Select all") {
		t.Fatal("labels popup did not open")
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Select all") {
		t.Fatal("disabled panel retained its labels popup")
	}
	if taskSnapshot(task.Peek()) != taskSnapshot(projTasks()[0]) {
		t.Fatal("disabled panel changed task fields")
	}
}

func TestTaskDetailPanelEscapeClosesPopupFirst(t *testing.T) {
	p := &detailProbe{task: sig(projTasks()[0])}
	tt := p.tester()
	if err := tt.Click("Todo"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("In Review") {
		t.Fatal("status popup did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if p.closes != 0 || tt.HasText("In Review") {
		t.Fatalf("popup escape closes = %d, popup visible = %v", p.closes, tt.HasText("In Review"))
	}
	tt.Key(0, ui.KeyEscape)
	if p.closes != 1 {
		t.Fatalf("panel escape closes = %d", p.closes)
	}
}

// taskSnapshot compares editable task fields.
func taskSnapshot(t Task) string {
	return fmt.Sprintf("%q|%q|%d|%v|%q|%q|%v", t.Title, t.Status, t.Priority, t.Due, t.Assignees, t.Labels, t.Subtasks)
}

func TestTaskDetailPanelVersionUpdatesSubtasks(t *testing.T) {
	one := projTasks()[0]
	one.Subtasks = []Subtask{{ID: "one", Title: "One"}}
	p := &detailProbe{task: sig(one)}
	tt := p.tester()
	one.Subtasks = []Subtask{{ID: "one", Title: "One", Done: true}}
	p.task.Set(one)
	tt.Frame()
	if !tt.HasText("1 of 1 done") || p.changes != 0 {
		t.Fatalf("external update: changes %d, labels %v", p.changes, tt.Texts())
	}
}
