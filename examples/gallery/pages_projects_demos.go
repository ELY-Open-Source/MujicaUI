package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/project"
)

var projectsStatuses = []project.WorkflowStatus{
	{ID: "todo", Name: "To do", Group: project.StatusUnstarted},
	{ID: "doing", Name: "In progress", Group: project.StatusStarted},
	{ID: "done", Name: "Done", Group: project.StatusCompleted},
}
var projectsMembers = []project.ProjectMember{{ID: "ann", Name: "Ann"}, {ID: "ben", Name: "Ben"}, {ID: "cy", Name: "Cy"}}
var projectsLabels = []project.TaskLabel{{ID: "ui", Name: "UI", Color: datetime.EventInfo}, {ID: "release", Name: "Release", Color: datetime.EventSuccess}}

func projectsCheck(log func(string), value *ui.Signal[bool], label string) {
	input.Checkbox(value, label, input.CheckboxOptions{}).OnChange(func() { log(fmt.Sprintf("%s = %v", label, value.Peek())) })
}

func projectsChoice[T comparable](log func(string), value *ui.Signal[T], options []input.SelectOption[T], label string) ui.Element {
	el := input.Select(value, options, input.SelectOptions{Label: label})
	el.OnChange(func() { log(fmt.Sprintf("%s = %v", label, value.Peek())) })
	return el
}

type projectsTaskState struct {
	tasks    *ui.Signal[[]project.Task]
	disabled *ui.Signal[bool]
	wip      *ui.Signal[float64]
}

func projectsSampleTasks() []project.Task {
	return []project.Task{
		{ID: "ENG-1", Title: "Plan the release", Status: "todo", Priority: project.PriorityHigh, Due: core.Date{Year: 2026, Month: 10, Day: 3}, Assignees: []string{"ann"}, Labels: []string{"ui"}, Subtasks: []project.Subtask{{ID: "one", Title: "Review", Done: true}, {ID: "two", Title: "Ship"}}},
		{ID: "ENG-2", Title: "Check keyboard paths", Status: "doing", Priority: project.PriorityUrgent, Assignees: []string{"ben"}, Labels: []string{"release"}},
		{ID: "ENG-3", Title: "Publish docs", Status: "done", Done: true, Priority: project.PriorityLow},
	}
}

func projectsTasks() projectsTaskState {
	return projectsTaskState{tasks: ui.NewSignalFunc(projectsSampleTasks(), nil), disabled: ui.NewSignal(false), wip: ui.NewSignal(2.0)}
}

func projectsBoardOptions(st projectsTaskState, log func(string)) project.KanbanBoardOptions {
	return project.KanbanBoardOptions{Columns: func() []project.KanbanColumn {
		return []project.KanbanColumn{{Status: "todo"}, {Status: "doing", WIP: int(st.wip.Get())}, {Status: "done"}}
	}, Statuses: projectsStatuses, Members: projectsMembers, Labels: projectsLabels,
		OnMove: func(move project.KanbanMove) {
			log(fmt.Sprintf("move %s: %s -> %s at %d", move.ID, move.From, move.To, move.Index))
		},
		OnOpen: func(id string) { log("open " + id) }}
}

func projectsDemoKanbanBoard(log func(string)) {
	st := projectsTasks()
	projectsCheck(log, st.disabled, "Disabled")
	wip, _ := input.NumberInput(st.wip, input.NumberInputOptions{Min: 0, Max: 10, Step: 1, Label: "WIP limit"})
	wip.OnChange(func() { log(fmt.Sprintf("WIP = %g", st.wip.Peek())) })
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(420), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(880), s.Height(420)).Children(func() {
			project.KanbanBoard(st.tasks, projectsBoardOptions(st, log)).Disabled(st.disabled)
		})
	})
}

func projectsDemoTaskList(log func(string)) {
	st := projectsTasks()
	group, filter := ui.NewSignal(project.TaskGroupNone), ui.NewSignal(project.TaskShowAll)
	projectsCheck(log, st.disabled, "Disabled")
	projectsChoice(log, group, []input.SelectOption[project.TaskGrouping]{{Value: project.TaskGroupNone, Label: "Ungrouped"}, {Value: project.TaskGroupStatus, Label: "By status"}, {Value: project.TaskGroupPriority, Label: "By priority"}}, "Grouping")
	last := filter.Peek()
	ui.Watch(filter.Get, func(v, _ project.TaskFilter) {
		if v != last {
			last = v
			log(fmt.Sprintf("filter = %d", v))
		}
	})
	ui.Box().Style(s.Height(360), s.Width(s.Fill)).Children(func() {
		project.TaskList(st.tasks, filter, project.TaskListOptions{Statuses: projectsStatuses, Members: projectsMembers, GroupBy: group.Get,
			OnEdit: func(id string) { log("edit " + id) },
			OnOpen: func(id string) { log("open " + id) }}).Disabled(st.disabled)
	})
}

func projectsDemoTaskItem(log func(string)) {
	task := ui.NewSignalFunc(projectsSampleTasks()[0], nil)
	disabled, priority := ui.NewSignal(false), ui.NewSignal(task.Peek().Priority)
	projectsCheck(log, disabled, "Disabled")
	choice := projectsChoice(log, priority, []input.SelectOption[project.Priority]{{Value: project.PriorityLow, Label: "Low"}, {Value: project.PriorityHigh, Label: "High"}, {Value: project.PriorityUrgent, Label: "Urgent"}}, "Priority")
	choice.OnChange(func() {
		t := task.Peek()
		t.Priority = priority.Peek()
		task.Set(t)
	})
	project.TaskItem(task, project.TaskItemOptions{Members: projectsMembers, OnOpen: func() { log("open " + task.Peek().ID) }}).
		Disabled(disabled).OnChange(func() { log("edit " + task.Peek().ID) })
}

func projectsDemoTaskDetailPanel(log func(string)) {
	task := ui.NewSignalFunc(projectsSampleTasks()[0], nil)
	disabled, closed := ui.NewSignal(false), ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	ui.Show(closed.Get, func() {
		input.Button("Open details", func() {
			closed.Set(false)
			log("open details")
		}, input.ButtonOptions{})
	}, func() {
		ui.ScrollView().Style(s.Height(620), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.MaxWidth(500), s.Width(s.Fill)).Children(func() {
				project.TaskDetailPanel(task, project.TaskDetailPanelOptions{Statuses: projectsStatuses, Members: projectsMembers, Labels: projectsLabels,
					Activity: func() { ui.Text("Ann created this task") },
					OnClose: func() {
						closed.Set(true)
						log("close details")
					}}).Disabled(disabled).OnChange(func() { log("task fields changed") })
			})
		})
	})
}

func projectsDemoSubtaskList(log func(string)) {
	subs := ui.NewSignalFunc(projectsSampleTasks()[0].Subtasks, nil)
	disabled := ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	input.Button("Clear subtasks", func() {
		subs.Set(nil)
		log("clear subtasks")
	}, input.ButtonOptions{}).Disabled(disabled)
	project.SubtaskList(subs, project.SubtaskListOptions{}).Disabled(disabled).OnChange(func() { log("subtasks changed") })
}

func projectsDemoSprintBoard(log func(string)) {
	st := projectsTasks()
	projectsCheck(log, st.disabled, "Disabled")
	sprint := project.Sprint{Name: "Release sprint", Goal: "Ship the first release", Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}}
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(540), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(880), s.Height(540)).Children(func() {
			project.SprintBoard(sprint, st.tasks, project.SprintBoardOptions{Board: projectsBoardOptions(st, log)}).Disabled(st.disabled)
		})
	})
}

func projectsDemoLabelManager(log func(string)) {
	labels := ui.NewSignalFunc(slices.Clone(projectsLabels), nil)
	selected := ui.NewSignalFunc([]string(nil), nil)
	disabled := ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	project.LabelManager(labels, selected, project.LabelManagerOptions{}).Disabled(disabled).
		OnChange(func() { log(fmt.Sprintf("labels changed: %d, selected %v", len(labels.Peek()), selected.Peek())) })
}
