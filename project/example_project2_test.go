package project_test

import (
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/project"
)

func ExampleTaskList() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	tasks := ui.NewSignalFunc([]project.Task{{ID: "ENG-1", Title: "Plan the release", Status: "todo"}}, nil)
	filter := ui.NewSignal(project.TaskShowAll)
	view := func() {
		core.Use(nil, func() {
			project.TaskList(tasks, filter, project.TaskListOptions{
				GroupBy:  func() project.TaskGrouping { return project.TaskGroupStatus },
				Statuses: statuses,
				OnEdit:   func(id string) { log.Println("edit", id) },
				OnOpen:   func(id string) { log.Println("open", id) },
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleTaskItem() {
	task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
	view := func() {
		core.Use(nil, func() {
			item := project.TaskItem(task, project.TaskItemOptions{
				OnOpen: func() { log.Println("open", task.Peek().ID) },
			})
			item.OnChange(func() { log.Println("edit", task.Peek().ID) })
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleTaskDetailPanel() {
	statuses := []project.WorkflowStatus{{ID: "todo", Name: "To do", Group: project.StatusUnstarted}, {ID: "done", Name: "Done", Group: project.StatusCompleted}}
	task := ui.NewSignalFunc(project.Task{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh}, nil)
	view := func() {
		core.Use(nil, func() {
			panel := project.TaskDetailPanel(task, project.TaskDetailPanelOptions{
				Statuses: statuses,
				Activity: func() { ui.Text("Release planned") },
				OnClose:  func() { log.Println("close", task.Peek().ID) },
			})
			panel.OnChange(func() { log.Println("task edited", task.Peek().ID) })
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleSubtaskList() {
	subtasks := ui.NewSignalFunc([]project.Subtask{{ID: "one", Title: "Review", Done: true}, {ID: "two", Title: "Ship"}}, nil)
	view := func() {
		core.Use(nil, func() {
			project.SubtaskList(subtasks, project.SubtaskListOptions{}).OnChange(func() {
				log.Println("subtasks changed", len(subtasks.Peek()))
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleAssigneePicker() {
	members := []project.ProjectMember{{ID: "ann", Name: "Ann"}, {ID: "ben", Name: "Ben"}}
	ids := ui.NewSignalFunc([]string{"ann"}, nil)
	view := func() {
		core.Use(nil, func() {
			project.AssigneePicker(ids, members, project.AssigneePickerOptions{Max: 2}).OnChange(func() {
				log.Println("assignees", ids.Peek())
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleDueDatePicker() {
	due := ui.NewSignal(core.Date{})
	view := func() {
		core.Use(nil, func() {
			picker, _ := project.DueDatePicker(due, project.DueDatePickerOptions{})
			picker.OnChange(func() { log.Println("due", due.Peek()) })
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleIssueIdBadge() {
	id := "ENG-123"
	view := func() {
		core.Use(nil, func() {
			project.IssueIdBadge(id, project.IssueIdBadgeOptions{
				Copyable: true,
				OnCopy:   func() { log.Println("copied", id) },
			})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleMilestoneProgress() {
	milestone := project.Milestone{Title: "Release", Due: core.Date{Year: 2026, Month: 10, Day: 14}, Done: 3, Total: 8}
	view := func() {
		core.Use(nil, func() {
			project.MilestoneProgress(func() project.Milestone { return milestone }, project.MilestoneProgressOptions{})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExampleWorkloadView() {
	loads := []project.Workload{{Member: project.ProjectMember{ID: "ann", Name: "Ann"}, Assigned: 46, Capacity: 40}}
	view := func() {
		core.Use(nil, func() {
			project.WorkloadView(loads, project.WorkloadViewOptions{})
		})
	}
	ui.Render(view, 1000, 700, 1)
}

func ExamplePomodoroTimer() {
	state := ui.NewSignalFunc(project.PomodoroState{}, nil)
	view := func() {
		core.Use(nil, func() {
			timer := project.PomodoroTimer(state, project.PomodoroTimerOptions{
				Focus:    25 * time.Minute,
				OnFinish: func(phase project.PomodoroPhase) { log.Println("finished", phase) },
			})
			timer.OnChange(func() { log.Println("timer", state.Peek().Phase(), state.Peek().Running()) })
		})
	}
	ui.Render(view, 1000, 700, 1)
}
