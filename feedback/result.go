package feedback

import (
	"cmp"
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ResultKind is the outcome a Result page reports. The zero value is ResultSuccess.
type ResultKind int

const (
	ResultSuccess ResultKind = iota
	ResultFailure
	ResultForbidden
)

// ResultAction is a next step a Result offers.
type ResultAction struct {
	// ID is required and unique within the list.
	ID    string
	Label string
}

// ResultOptions configure a Result.
type ResultOptions struct {
	Kind ResultKind
	// Title uses the kind's built-in copy when empty.
	Title       string
	Description string
	// Actions are the next steps; the first is the primary button.
	Actions []ResultAction
	// OnAction runs with the ID of the clicked action.
	OnAction func(id string)
}

// Result shows a task outcome and reports the chosen next step; the caller navigates.
func Result(opts ResultOptions) ui.Element {
	k := core.Tokens()
	u := core.Density().Unit()
	var tone s.Color
	var icon *ui.SVG
	var key string
	switch opts.Kind {
	case ResultSuccess:
		tone, icon, key = k.Success, icons.Must("circle-check"), "result.success.title"
	case ResultFailure:
		tone, icon, key = k.Danger, icons.Must("circle-x"), "result.failure.title"
	case ResultForbidden:
		tone, icon, key = k.Warning, icons.Must("shield-off"), "result.forbidden.title"
	default:
		panic(fmt.Sprintf("mujica: unknown ResultKind %d", int(opts.Kind)))
	}
	title := cmp.Or(opts.Title, core.Msg(key))
	id := func(a ResultAction) string { return a.ID }
	core.Unique(opts.Actions, id, fmt.Sprintf("mujica: Result %q", title))
	root := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(u*3), s.Padding(u*10, u*6)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		ui.Icon(icon).Style(s.Size(48, 48), s.TextColor(tone))
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.TextColor(k.Text), s.TextAlign(s.Center))
		if opts.Description != "" {
			ui.Text(opts.Description).Style(s.TextColor(k.TextMuted), s.TextAlign(s.Center), s.MaxWidth(420), s.LineHeight(theme.LineHeight))
		}
		resultOrnament()
		if len(opts.Actions) == 0 {
			return
		}
		ui.Row().Style(s.Gap(u*3), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			for i, a := range opts.Actions {
				v := input.Secondary
				if i == 0 {
					v = input.Primary
				}
				input.Button(a.Label, func() {
					slog.Debug("mujica: result action", "kind", opts.Kind, "id", a.ID)
					if opts.OnAction != nil {
						opts.OnAction(a.ID)
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return v }})
			}
		})
	})
}

// resultOrnament draws two hairlines meeting a diamond, in ornament gold.
func resultOrnament() {
	k := core.Tokens()
	ui.Box().Style(s.Size(160, 12)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
		internal.RuleDiamond(p, r, 9, 8, k.Ornament)
	})
}
