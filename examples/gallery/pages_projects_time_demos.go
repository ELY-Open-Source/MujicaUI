package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/project"
)

func projectsDemoMilestoneProgress(log func(string)) {
	done := ui.NewSignal(3.0)
	field, _ := input.NumberInput(done, input.NumberInputOptions{Min: 0, Max: 8, Step: 1, Label: "Completed tasks"})
	field.OnChange(func() { log(fmt.Sprintf("completed = %g", done.Peek())) })
	project.MilestoneProgress(func() project.Milestone {
		return project.Milestone{Title: "Release", Due: core.Date{Year: 2026, Month: 10, Day: 14}, Done: int(done.Get()), Total: 8}
	}, project.MilestoneProgressOptions{})
}

func projectsDemoWorkloadView(log func(string)) {
	assigned := ui.NewSignal(46.0)
	loads := ui.NewSignalFunc([]project.Workload{{Member: projectsMembers[0], Assigned: 32, Capacity: 40}, {Member: projectsMembers[1], Assigned: 46, Capacity: 40}, {Member: projectsMembers[2], Assigned: 12, Capacity: 20}}, nil)
	field, _ := input.NumberInput(assigned, input.NumberInputOptions{Min: 0, Max: 80, Step: 1, Label: "Ben assigned hours"})
	field.OnChange(func() {
		next := slices.Clone(loads.Peek())
		next[1].Assigned = assigned.Peek()
		loads.Set(next)
		log(fmt.Sprintf("assigned = %g", assigned.Peek()))
	})
	ui.Box().Style(s.Height(240), s.Width(s.Fill)).Children(func() { project.WorkloadView(loads, project.WorkloadViewOptions{}) })
}

func projectsDemoTimeTracker(log func(string)) {
	timer := ui.NewSignalFunc(project.TimeTrackerState{}, nil)
	disabled := ui.NewSignal(false)
	c := ui.Current()
	projectsCheck(log, disabled, "Disabled")
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(120), s.Width(s.Fill)).Children(func() {
		project.TimeTracker(timer, project.TimeTrackerOptions{}).Disabled(disabled).
			OnChange(func() { log("tracked " + timer.Peek().Total(c.Now()).String()) })
	})
}

func projectsDemoPomodoroTimer(log func(string)) {
	timer := ui.NewSignalFunc(project.PomodoroState{}, nil)
	disabled, hidden := ui.NewSignal(false), ui.NewSignal(false)
	seconds := ui.NewSignal(10.0)
	projectsCheck(log, disabled, "Disabled")
	projectsCheck(log, hidden, "Hidden")
	field, _ := input.NumberInput(seconds, input.NumberInputOptions{Min: 1, Max: 1500, Step: 1, Label: "Focus seconds"})
	field.Disabled(func() bool { return timer.Get().Running() }).
		OnChange(func() { log(fmt.Sprintf("focus = %g seconds", seconds.Peek())) })
	ui.Show(func() bool { return !hidden.Get() }, func() {
		ui.DynamicOn(seconds.Get, func(focus float64) {
			project.PomodoroTimer(timer, project.PomodoroTimerOptions{Focus: time.Duration(focus) * time.Second, Break: 5 * time.Second, LongBreak: 10 * time.Second, LongEvery: 2,
				OnFinish: func(phase project.PomodoroPhase) { log(fmt.Sprintf("finished phase %d", phase)) }}).
				Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("timer phase = %d, running = %v", timer.Peek().Phase(), timer.Peek().Running()))
			})
		})
	})
}
