//go:build mujica_old

package project_test

import (
	"log"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/project"
)

func ExampleKanbanBoard() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	tasks := []project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := project.KanbanBoard(c, &tasks, project.KanbanBoardOptions{Columns: []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}, Statuses: statuses})
		if move, ok := r.Moved(); ok {
			log.Println("move", move.ID, move.To, move.Index)
		}
		if id, ok := r.Opened(); ok {
			log.Println("open", id)
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleSprintBoard() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	tasks := []project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}
	sprint := project.Sprint{Name: "Release sprint", Goal: "Ship", Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := project.SprintBoard(c, sprint, &tasks, project.SprintBoardOptions{Board: project.KanbanBoardOptions{Columns: []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}, Statuses: statuses}})
		if move, ok := r.Moved(); ok {
			log.Println("move", move.ID, move.To)
		}
		if id, ok := r.Opened(); ok {
			log.Println("open", id)
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleBurndownChart() {
	remaining := []float64{40, 32, 25, 18}
	opts := project.BurndownChartOptions{Frame: chart.ChartFrame{Label: "Release burndown"}, Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}, Total: 40}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := project.BurndownChart(c, remaining, opts)
		if r.Changed() {
			log.Println("point", r.Point)
		}
		if name, ok := r.Toggled(); ok {
			log.Println("series", name)
		}
		if r.Retried() {
			log.Println("retry")
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExamplePriorityIndicator() {
	priority := project.PriorityHigh
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		project.PriorityIndicator(c, priority, project.PriorityIndicatorOptions{})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleStatusSelect() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	value := "todo"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if project.StatusSelect(c, &value, statuses, project.StatusSelectOptions{}).Changed() {
			log.Println("status", value)
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleLabelManager() {
	labels := []project.TaskLabel{{ID: "ui", Name: "UI", Color: datetime.EventInfo}}
	selected := []string{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if project.LabelManager(c, &labels, &selected, project.LabelManagerOptions{}).Changed() {
			log.Println("labels changed", len(labels), selected)
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleIssueCard() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	task := project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if project.IssueCard(c, task, project.IssueCardOptions{Statuses: statuses}).Clicked() {
			log.Println("open", task.ID)
		}
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleTimeTracker() {
	var state project.TimeTrackerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if project.TimeTracker(c, &state, project.TimeTrackerOptions{}).Changed() {
			log.Println("tracked", state.Total(c.Now()))
		}
	}
	ui.Render(view, 1000, 700, 1)
}
