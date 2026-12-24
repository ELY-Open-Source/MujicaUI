package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Suggestion is one suggested prompt.
type Suggestion struct {
	// ID identifies the suggestion; required, unique.
	ID, Text string
}

// SuggestionChipsOptions configure SuggestionChips.
type SuggestionChipsOptions struct {
	// Send makes a click send instead of filling the input.
	Send bool
	// OnSend sends the chosen text; required with Send.
	OnSend func(text string)
	// Label names the group, such as "Follow-up questions".
	Label string
}

// SuggestionChips offers prompts that fill input or ask to send.
func SuggestionChips[V ui.ListValue[Suggestion]](input *ui.Signal[string], suggestions V, opts SuggestionChipsOptions) ui.Element {
	if input == nil {
		panic("mujica: SuggestionChips needs an input")
	}
	if core.IsNil(suggestions) {
		panic("mujica: SuggestionChips requires non-nil suggestions")
	}
	if opts.Send && opts.OnSend == nil {
		panic(fmt.Sprintf("mujica: SuggestionChips %q requires non-nil OnSend", opts.Label))
	}
	read := core.List[Suggestion](suggestions)
	key := func(sg Suggestion) string { return sg.ID }
	items := ui.NewMemoFunc(func() []Suggestion {
		list := read()
		for _, sg := range list {
			if sg.Text == "" {
				panic("mujica: SuggestionChips with an empty suggestion")
			}
		}
		core.Unique(list, key, "mujica: SuggestionChips")
		return list
	}, func(_, _ []Suggestion) bool { return false })
	k := core.Tokens()
	d := core.Density()
	row := ui.Row().Style(s.Wrap(true), s.Gap(d.Unit()*2)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(opts.Label)
	icon := icons.Must("chevron-right")
	if opts.Send {
		icon = icons.Must("arrow-up")
	}
	return row.Children(func() {
		ui.For(items, key, func(sg Suggestion) {
			b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.MinHeight(max(theme.MinHitSize, d.ControlHeight()-4)),
				s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
				s.BorderColor(k.ControlBorder), s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)), core.ColorFade).Label(sg.Text)
			b.OnClick(func() {
				slog.Debug("mujica: suggestion_chips choose", "send", opts.Send)
				switch {
				case opts.Send:
					opts.OnSend(sg.Text)
				case input.Peek() != sg.Text:
					input.Set(sg.Text)
					row.SetChanged()
				}
			})
			b.Children(func() {
				ui.Text(sg.Text).Style(s.SingleLine(true))
				ui.Icon(icon).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
			})
		})
	})
}
