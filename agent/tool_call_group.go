package agent

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToolCallGroupOptions configure a ToolCallGroup.
type ToolCallGroupOptions struct {
	// Title replaces the built-in "N tool calls".
	Title string
	Still bool
}

// ToolCallGroup folds tool calls under a count, time, failures summary.
func ToolCallGroup[V ui.ListValue[ToolCall]](open *ui.Signal[bool], calls V, opts ToolCallGroupOptions) ui.Element {
	if open == nil {
		panic("mujica: ToolCallGroup needs open")
	}
	read := core.List[ToolCall](calls)
	if read == nil {
		panic("mujica: ToolCallGroup requires non-nil calls")
	}
	checked := ui.NewMemoFunc(func() []ToolCall {
		v := read()
		seen := make(map[string]bool, len(v))
		for _, call := range v {
			if call.ID == "" || seen[call.ID] {
				panic(fmt.Sprintf("mujica: ToolCallGroup call IDs must be unique and set, got %q", call.ID))
			}
			seen[call.ID] = true
		}
		return v
	}, nil)
	ids, at := agentByID(checked.Get, func(call ToolCall) string { return call.ID })
	k := core.Tokens()
	u := core.Density().Unit()
	countFormat, failedFormat := core.Msg("tool_call_group.count"), core.Msg("tool_call_group.failed")
	title := func() string {
		if opts.Title != "" {
			return opts.Title
		}
		return fmt.Sprintf(countFormat, len(checked.Get()))
	}
	type totals struct {
		time    time.Duration
		failed  int
		running bool
	}
	sum := ui.NewMemo(func() totals {
		var t totals
		for _, call := range checked.Get() {
			t.time += call.Duration
			t.failed += agentB2I(call.State == AgentFailed)
			t.running = t.running || call.State == AgentRunning
		}
		return t
	})
	state := func() AgentState {
		switch {
		case sum.Get().running:
			return AgentRunning
		case sum.Get().failed > 0:
			return AgentFailed
		}
		return AgentDone
	}
	summary := func() string {
		text := title() + " · " + AgentDuration(sum.Get().time)
		if n := sum.Get().failed; n > 0 {
			text += " · " + fmt.Sprintf(failedFormat, n)
		}
		return text
	}
	return data.Collapsible(open, data.CollapsibleOptions{Title: summary, Trigger: func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			agentMark(state, 16, opts.Still)
			ui.Text(title).Style(s.FontWeight(600), s.SingleLine(true))
			AgentCaption(func() string { return AgentDuration(sum.Get().time) })
			ui.Show(func() bool { return sum.Get().failed > 0 }, func() {
				ui.Text(func() string { return fmt.Sprintf(failedFormat, sum.Get().failed) }).
					Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true))
			})
		})
	}}, func() {
		ui.For(ids, agentSame, func(id string) { ToolCallCard(at(id), ToolCallCardOptions{Still: opts.Still}) })
	})
}

func agentB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}
