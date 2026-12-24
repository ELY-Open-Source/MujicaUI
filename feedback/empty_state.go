package feedback

import (
	"cmp"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EmptyKind tells why there is nothing to show. The zero value is EmptyNoData.
type EmptyKind int

const (
	// EmptyNoData: the collection itself is empty.
	EmptyNoData EmptyKind = iota
	// EmptyNoResults: a search or filter matched nothing.
	EmptyNoResults
)

// EmptyStateOptions configure an EmptyState. Empty texts use the kind's built-in copy.
type EmptyStateOptions struct {
	Kind        EmptyKind
	Title       string
	Description string
	// Query follows; EmptyNoResults names it in the default description.
	Query func() string
	// Icon replaces the kind's icon (inbox or search); NoIcon shows none.
	Icon   *ui.SVG
	NoIcon bool
	// Action labels a button, such as "Clear search"; empty shows none.
	Action string
	// OnAction runs as the user clicks the Action button.
	OnAction func()
}

// EmptyState explains an empty view and offers a next step.
func EmptyState(opts EmptyStateOptions) ui.Element {
	if opts.NoIcon && opts.Icon != nil {
		panic("mujica: EmptyState with both Icon and NoIcon")
	}
	title, icon := opts.Title, opts.Icon
	query := option(opts.Query)
	var desc func() string
	switch opts.Kind {
	case EmptyNoData:
		title = cmp.Or(title, core.Msg("empty_state.no_data.title"))
		fixed := cmp.Or(opts.Description, core.Msg("empty_state.no_data.description"))
		desc = func() string {
			if query() != "" {
				panic("mujica: EmptyState Query needs EmptyNoResults")
			}
			return fixed
		}
		if icon == nil {
			icon = icons.Must("inbox")
		}
	case EmptyNoResults:
		title = cmp.Or(title, core.Msg("empty_state.no_results.title"))
		named, plain := core.Msg("empty_state.no_results.query"), core.Msg("empty_state.no_results.description")
		desc = func() string {
			if opts.Description == "" {
				if q := query(); q != "" {
					return fmt.Sprintf(named, q)
				}
			}
			return cmp.Or(opts.Description, plain)
		}
		if icon == nil {
			icon = icons.Must("search")
		}
	default:
		panic(fmt.Sprintf("mujica: unknown EmptyKind %d", int(opts.Kind)))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(u*2), s.Padding(u*8, u*4)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		if !opts.NoIcon {
			ui.Icon(icon).Style(s.Size(32, 32), s.TextColor(k.TextMuted), s.Margin(0, 0, u*2, 0))
		}
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.TextAlign(s.Center))
		ui.Text(desc).Style(s.TextColor(k.TextMuted), s.TextAlign(s.Center), s.MaxWidth(360), s.LineHeight(theme.LineHeight))
		if opts.Action != "" {
			ui.Box().Style(s.Margin(u*2, 0, 0, 0)).Children(func() {
				input.Button(opts.Action, func() {
					if opts.OnAction != nil {
						opts.OnAction()
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			})
		}
	})
}
