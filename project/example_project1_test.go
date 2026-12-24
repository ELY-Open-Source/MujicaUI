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
	tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
	view := func() {
		core.Use(nil, func() {
			project.KanbanBoard(tasks, project.KanbanBoardOptions{
				Columns: func() []project.KanbanColumn {
					return []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}
				}, Statuses: statuses,
				OnMove: func(move project.KanbanMove) { log.Println("move", move.ID, move.To, move.Index) },
				OnOpen: func(id string) { log.Println("open", id) },
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleSprintBoard() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
	sprint := project.Sprint{Name: "Release sprint", Goal: "Ship", Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}}
	view := func() {
		core.Use(nil, func() {
			project.SprintBoard(sprint, tasks, project.SprintBoardOptions{Board: project.KanbanBoardOptions{
				Columns: func() []project.KanbanColumn {
					return []project.KanbanColumn{{Status: "todo"}, {Status: "done", WIP: 2}}
				}, Statuses: statuses,
				OnMove: func(move project.KanbanMove) { log.Println("move", move.ID, move.To) },
				OnOpen: func(id string) { log.Println("open", id) },
			}})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleBurndownChart() {
	remaining := []float64{40, 32, 25, 18}
	opts := project.BurndownChartOptions{Frame: chart.ChartFrame{
		Label:    "Release burndown",
		OnPoint:  func(i int) { log.Println("point", i) },
		OnToggle: func(name string) { log.Println("series", name) },
		OnRetry:  func() { log.Println("retry") },
	}, Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}, Total: 40}
	view := func() {
		core.Use(nil, func() {
			project.BurndownChart(remaining, opts)
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExamplePriorityIndicator() {
	priority := ui.NewSignal(project.PriorityHigh)
	view := func() {
		core.Use(nil, func() {
			project.PriorityIndicator(priority.Get, project.PriorityIndicatorOptions{})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleStatusSelect() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	value := ui.NewSignal("todo")
	view := func() {
		core.Use(nil, func() {
			project.StatusSelect(value, statuses, project.StatusSelectOptions{}).OnChange(func() {
				log.Println("status", value.Peek())
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleLabelManager() {
	labels := ui.NewSignalFunc([]project.TaskLabel{{ID: "ui", Name: "UI", Color: datetime.EventInfo}}, nil)
	selected := ui.NewSignalFunc([]string{}, nil)
	view := func() {
		core.Use(nil, func() {
			project.LabelManager(labels, selected, project.LabelManagerOptions{}).OnChange(func() {
				log.Println("labels changed", len(labels.Peek()), selected.Peek())
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleIssueCard() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
	view := func() {
		core.Use(nil, func() {
			project.IssueCard(task.Get, project.IssueCardOptions{
				Statuses: statuses,
				OnOpen:   func() { log.Println("open", task.Peek().ID) },
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleTimeTracker() {
	state := ui.NewSignalFunc(project.TimeTrackerState{}, nil)
	view := func() {
		core.Use(nil, func() {
			c := ui.Current()
			project.TimeTracker(state, project.TimeTrackerOptions{}).OnChange(func() {
				log.Println("tracked", state.Peek().Total(c.Now()))
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}
