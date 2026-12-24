package agent

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// The ids OnAction of a ToolApprovalDialog gets.
const (
	ToolAllow = "allow"
	ToolDeny  = "deny"
)

// ToolApprovalOptions configure a ToolApprovalDialog. Tool is required.
type ToolApprovalOptions struct {
	Tool string
	// Args is the call's arguments, JSON when valid.
	Args string
	// Reason says why the agent wants to run the tool.
	Reason string
	// OnAction runs with the choice made; Escape is ToolDeny.
	OnAction func(id string)
	// OnClose runs as the user closes the dialog by Escape.
	OnClose func()
}

// ToolApprovalDialog asks to approve a tool call; Deny has focus.
func ToolApprovalDialog(open *ui.Signal[bool], opts ToolApprovalOptions) {
	if opts.Tool == "" {
		panic("mujica: ToolApprovalDialog needs a Tool")
	}
	if open == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "ToolApprovalDialog", opts.Tool, "open"))
	}
	u := core.Density().Unit()
	title := core.Msg("tool_approval_dialog.title")
	report := func(id string) {
		slog.Debug("mujica: tool_approval_dialog choose", "tool", opts.Tool, "allowed", id == ToolAllow)
		open.Set(false)
		if opts.OnAction != nil {
			opts.OnAction(id)
		}
	}
	overlay.Dialog(open, overlay.DialogOptions{
		Title: func() string { return title }, Description: func() string { return opts.Reason },
		KeepOnBackdrop: func() bool { return true }, HideClose: func() bool { return true },
		Actions: func() {
			// Deny first: a reflexive Enter never runs the tool.
			input.Button(core.Msg("tool_approval_dialog.deny"), func() { report(ToolDeny) },
				input.ButtonOptions{Variant: agentVariant(input.Secondary)}).AutoFocus()
			input.Button(core.Msg("tool_approval_dialog.allow"), func() { report(ToolAllow) }, input.ButtonOptions{})
		},
		OnClose: func() {
			report(ToolDeny) // Escape
			if opts.OnClose != nil {
				opts.OnClose()
			}
		},
	}, func() {
		ui.Column().Style(s.Gap(u * 2)).Children(func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				AgentCaption(core.Msg("tool_approval_dialog.tool"))
				ui.Text(opts.Tool).Style(s.Font(theme.MonoFont), s.FontWeight(600))
			})
			if opts.Args != "" {
				AgentCode("json", agentPrettyJSON(opts.Args), 260)
			}
		})
	})
}
