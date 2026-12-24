package agent

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
)

// AgentProgressOptions configure an AgentProgress.
type AgentProgressOptions struct {
	// Label names the work; empty uses "Progress".
	Label string
	// Action follows and is what the agent does now.
	Action func() string
	// Indeterminate follows and shows work of unknown length; the value is ignored.
	Indeterminate func() bool
	Still         bool
}

// AgentProgress shows progress 0 to 1 and the current action.
func AgentProgress[V ui.FloatValue](value V, opts AgentProgressOptions) ui.Element {
	if core.IsNil(value) {
		panic("mujica: AgentProgress requires non-nil value")
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("agent_progress.label")
	}
	action := func() string {
		if opts.Action == nil {
			return ""
		}
		return opts.Action()
	}
	u := core.Density().Unit()
	col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(u*1.5))
	return col.Children(func() {
		feedback.Progress(value, feedback.ProgressOptions{Label: label, ShowValue: true, Indeterminate: opts.Indeterminate})
		ui.Show(func() bool { return action() != "" }, func() {
			ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center)).Role(ui.RoleStatus).Label(action).Children(func() {
				agentFixed(AgentRunning, 14, opts.Still)
				AgentCaption(action)
			})
		})
	})
}
