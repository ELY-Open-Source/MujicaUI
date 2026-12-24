package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/project"
)

func projectsDemoBurndownChart(log func(string)) {
	disabled, status := ui.NewSignal(false), ui.NewSignal(data.DataReady)
	total := ui.NewSignal(40.0)
	values := []float64{40, 38, 32, 34, 26, math.NaN(), 20, 18}
	projectsCheck(log, disabled, "Disabled")
	projectsChoice(log, status, []input.SelectOption[data.DataStatus]{{Value: data.DataReady, Label: "Ready"}, {Value: data.DataLoading, Label: "Loading"}, {Value: data.DataFailed, Label: "Error"}}, "Data state")
	field, _ := input.NumberInput(total, input.NumberInputOptions{Min: 1, Max: 100, Step: 1, Label: "Total work"})
	field.OnChange(func() { log(fmt.Sprintf("total = %g", total.Peek())) })
	ui.Box().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
		ui.DynamicOn(total.Get, func(work float64) {
			project.BurndownChart(values, project.BurndownChartOptions{Frame: chart.ChartFrame{Label: "Release burndown", Status: status.Get,
				Error:    func() string { return "Data unavailable" },
				OnPoint:  func(i int) { log(fmt.Sprintf("point = %d", i)) },
				OnToggle: func(name string) { log("toggle " + name) },
				OnRetry: func() {
					status.Set(data.DataReady)
					log("retry")
				}}, Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}, Total: work})
		})
	})
}

func projectsDemoPriorityIndicator(log func(string)) {
	priority, iconOnly := ui.NewSignal(project.PriorityHigh), ui.NewSignal(false)
	projectsCheck(log, iconOnly, "Icon only")
	projectsChoice(log, priority, []input.SelectOption[project.Priority]{{Value: project.PriorityNone, Label: "None"}, {Value: project.PriorityLow, Label: "Low"}, {Value: project.PriorityMedium, Label: "Medium"}, {Value: project.PriorityHigh, Label: "High"}, {Value: project.PriorityUrgent, Label: "Urgent"}}, "Priority")
	ui.DynamicOn(iconOnly.Get, func(icon bool) {
		project.PriorityIndicator(priority.Get, project.PriorityIndicatorOptions{IconOnly: icon})
	})
}

func projectsDemoStatusSelect(log func(string)) {
	value, disabled := ui.NewSignal("todo"), ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	project.StatusSelect(value, projectsStatuses, project.StatusSelectOptions{}).Disabled(disabled).
		OnChange(func() { log("status " + value.Peek()) })
}

func projectsDemoAssigneePicker(log func(string)) {
	ids := ui.NewSignalFunc([]string{"ann"}, nil)
	disabled, limit := ui.NewSignal(false), ui.NewSignal(2.0)
	projectsCheck(log, disabled, "Disabled")
	field, _ := input.NumberInput(limit, input.NumberInputOptions{Min: 0, Max: 3, Step: 1, Label: "Selection limit"})
	field.OnChange(func() { log(fmt.Sprintf("limit = %g", limit.Peek())) })
	ui.DynamicOn(limit.Get, func(most float64) {
		project.AssigneePicker(ids, projectsMembers, project.AssigneePickerOptions{Max: int(most)}).Disabled(disabled).
			OnChange(func() { log(fmt.Sprintf("assignees %v", ids.Peek())) })
	})
}

func projectsDemoDueDatePicker(log func(string)) {
	due := ui.NewSignal(core.Date{Year: 2026, Month: 10, Day: 3})
	disabled, done := ui.NewSignal(false), ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	projectsCheck(log, done, "Completed")
	picker, _ := project.DueDatePicker(due, project.DueDatePickerOptions{Done: done.Get})
	picker.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("due %v", due.Peek())) })
}

func projectsDemoIssueCard(log func(string)) {
	task := projectsSampleTasks()[0]
	disabled, selected := ui.NewSignal(false), ui.NewSignal(false)
	projectsCheck(log, disabled, "Disabled")
	projectsCheck(log, selected, "Selected")
	ui.Box().Style(s.Width(300)).Children(func() {
		project.IssueCard(func() project.Task { return task }, project.IssueCardOptions{Statuses: projectsStatuses, Members: projectsMembers, Labels: projectsLabels, Selected: selected.Get,
			OnOpen: func() {
				selected.Set(!selected.Peek())
				log("open " + task.ID)
			}}).Disabled(disabled)
	})
}

type projectsBadge struct {
	id       string
	copyable bool
}

func projectsDemoIssueIdBadge(log func(string)) {
	disabled, copyable := ui.NewSignal(false), ui.NewSignal(true)
	id := ui.NewSignal("ENG-123")
	projectsCheck(log, disabled, "Disabled")
	projectsCheck(log, copyable, "Copyable")
	projectsChoice(log, id, []input.SelectOption[string]{{Value: "ENG-123", Label: "ENG-123"}, {Value: "OPS-7", Label: "OPS-7"}}, "Issue key")
	ui.DynamicOn(func() projectsBadge { return projectsBadge{id.Get(), copyable.Get()} }, func(b projectsBadge) {
		project.IssueIdBadge(b.id, project.IssueIdBadgeOptions{Copyable: b.copyable, OnCopy: func() { log("copied " + b.id) }}).Disabled(disabled)
	})
}
