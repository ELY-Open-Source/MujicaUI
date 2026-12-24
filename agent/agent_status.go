package agent

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AgentStatusOptions configure an AgentStatus.
type AgentStatusOptions struct {
	// Label replaces the built-in word, as "Writing the report".
	Label string
	// Still stops the running animation.
	Still bool
}

// AgentStatus shows a state by icon shape and word.
func AgentStatus(state func() AgentState, opts AgentStatusOptions) ui.Element {
	if state == nil {
		panic("mujica: AgentStatus requires non-nil state")
	}
	v := ui.NewMemo(state)
	k := core.Tokens()
	u := core.Density().Unit()
	label := func() string {
		word := agentWord(v.Get()) // panics on an unknown state
		if opts.Label != "" {
			return opts.Label
		}
		return word
	}
	tone := func() s.Color {
		c, _ := agentTone(k, v.Get())
		return c
	}
	pill := ui.Row().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(u*1.5), s.Padding(u, u*2.5),
		s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(tone), s.Background(k.Surface)).
		Role(ui.RoleStatus).Label(label)
	return pill.Children(func() {
		agentMark(v.Get, 14, opts.Still)
		ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize+1)), s.TextColor(k.Text), s.SingleLine(true))
	})
}
