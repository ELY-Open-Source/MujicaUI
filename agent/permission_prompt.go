package agent

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// The ids OnAction of a PermissionPrompt gets.
const (
	PermissionAllowOnce   = "allow_once"
	PermissionAllowAlways = "allow_always"
	PermissionDeny        = "deny"
)

// PermissionPromptOptions configure a PermissionPrompt. Title and Scope are required.
type PermissionPromptOptions struct {
	Title       string
	Description string
	// Scope says what "always" covers, as "Write access to ~/court".
	Scope string
	// OnAction runs with the choice made; Escape is PermissionDeny.
	OnAction func(id string)
	// OnClose runs as the user closes the prompt by Escape.
	OnClose func()
}

// PermissionPrompt asks allow once, always, or deny; Deny has focus.
func PermissionPrompt(open *ui.Signal[bool], opts PermissionPromptOptions) {
	if opts.Title == "" || opts.Scope == "" {
		panic("mujica: PermissionPrompt needs a Title and a Scope")
	}
	if open == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "PermissionPrompt", opts.Title, "open"))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	report := func(id string) {
		slog.Debug("mujica: permission_prompt choose", "choice", id)
		open.Set(false)
		if opts.OnAction != nil {
			opts.OnAction(id)
		}
	}
	button := func(key, id string, v input.ButtonVariant) ui.Element {
		return input.Button(core.Msg(key), func() { report(id) }, input.ButtonOptions{Variant: agentVariant(v)})
	}
	overlay.Dialog(open, overlay.DialogOptions{
		Title: func() string { return opts.Title }, Description: func() string { return opts.Description },
		KeepOnBackdrop: func() bool { return true }, HideClose: func() bool { return true },
		Actions: func() {
			button("permission_prompt.deny", PermissionDeny, input.Secondary).AutoFocus()
			button("permission_prompt.always", PermissionAllowAlways, input.Outline)
			button("permission_prompt.once", PermissionAllowOnce, input.Primary)
		},
		OnClose: func() {
			report(PermissionDeny) // Escape
			if opts.OnClose != nil {
				opts.OnClose()
			}
		},
	}, func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Start), s.Padding(u*2, u*3), s.Background(k.Background), s.Radius(theme.ControlRadius),
			s.BorderWidth(1), s.BorderColor(k.Border)).Children(func() {
			ui.Icon(icons.Must("lock")).Style(s.Size(16, 16), s.TextColor(k.Info), s.NoShrink(true), s.Margin(2, 0, 0, 0))
			ui.Column().Style(s.Gap(u/2), s.Shrink(1)).Children(func() {
				AgentCaption(core.Msg("permission_prompt.scope"))
				ui.Text(opts.Scope)
			})
		})
	})
}
