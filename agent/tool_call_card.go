package agent

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToolCall is one tool invocation; the caller owns it.
type ToolCall struct {
	ID   string
	Name string
	// Args and Result show as JSON when valid.
	Args   string
	Result string
	// Error replaces Result when the call failed.
	Error    string
	State    AgentState
	Duration time.Duration
}

// ToolCallCardOptions configure a ToolCallCard.
type ToolCallCardOptions struct {
	// OpenArgs and OpenResult start the sections expanded.
	OpenArgs, OpenResult bool
	// Still stops the running animation.
	Still bool
}

// ToolCallCard shows a tool call with foldable arguments and result.
func ToolCallCard(call func() ToolCall, opts ToolCallCardOptions) ui.Element {
	if call == nil {
		panic("mujica: ToolCallCard requires non-nil call")
	}
	now := ui.NewMemo(func() ToolCall {
		v := call()
		if v.Name == "" {
			panic("mujica: ToolCallCard needs a Name")
		}
		return v
	})
	k := core.Tokens()
	u := core.Density().Unit()
	state := func() AgentState { return now.Get().State }
	name := func() string { return now.Get().Name }
	body := func() string {
		if v := now.Get(); v.Error != "" {
			return v.Error
		}
		return now.Get().Result
	}
	failed := func() bool { return now.Get().Error != "" }
	args, result := ui.NewSignal(opts.OpenArgs), ui.NewSignal(opts.OpenResult)
	argsTitle, resultTitle, errorTitle := core.Msg("tool_call_card.args"), core.Msg("tool_call_card.result"), core.Msg("tool_call_card.error")
	root := AgentCard().Role(ui.RoleGroup).Label(func() string { return name() + ", " + agentWord(state()) })
	fold := func() {
		slog.Debug("mujica: tool_call_card toggle", "tool", now.Peek().Name, "args", args.Peek(), "result", result.Peek())
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize)).Children(func() {
			agentMark(state, 16, opts.Still)
			ui.Text(name).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Shrink(1))
			AgentCaption(func() string { return agentWord(state()) })
			ui.Show(func() bool { return state() == AgentDone || state() == AgentFailed }, func() {
				AgentCaption(func() string { return AgentDuration(now.Get().Duration) })
			})
		})
		ui.Show(func() bool { return now.Get().Args != "" }, func() {
			data.Collapsible(args, data.CollapsibleOptions{Title: func() string { return argsTitle }}, func() {
				AgentCode("json", func() string { return agentPrettyJSON(now.Get().Args) }, 240)
			}).OnChange(fold)
		})
		ui.Show(func() bool { return body() != "" }, func() {
			title := func() string {
				if failed() {
					return errorTitle
				}
				return resultTitle
			}
			data.Collapsible(result, data.CollapsibleOptions{Title: title}, func() {
				ui.Show(failed, func() {
					ui.Text(body).Style(s.TextColor(k.Danger)).Selectable()
				}, func() {
					AgentCode("json", func() string { return agentPrettyJSON(body()) }, 320)
				})
			}).OnChange(fold)
		})
	})
}
