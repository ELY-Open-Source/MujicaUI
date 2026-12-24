package chat

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CapabilityCard explains one assistant capability with example prompts.
type CapabilityCard struct {
	// ID identifies the card; required, unique.
	ID                 string
	Title, Description string
	Icon               *ui.SVG
	Examples           []string
}

// CapabilityCardsOptions configure CapabilityCards.
type CapabilityCardsOptions struct {
	// Columns is the most cards per row; zero is 3.
	Columns int
}

// CapabilityCards shows capabilities; a clicked example goes to onExample.
func CapabilityCards(cards []CapabilityCard, onExample func(text string), opts CapabilityCardsOptions) ui.Element {
	if onExample == nil {
		panic("mujica: CapabilityCards requires non-nil onExample")
	}
	if opts.Columns < 0 {
		panic("mujica: CapabilityCards Columns is negative")
	}
	for _, card := range cards {
		if card.Title == "" {
			panic("mujica: CapabilityCard needs a Title")
		}
	}
	core.Unique(cards, func(card CapabilityCard) string { return card.ID }, "mujica: CapabilityCards")
	cols := opts.Columns
	if cols == 0 {
		cols = 3
	}
	k := core.Tokens()
	d := core.Density()
	g := ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Gap(d.Unit()*3))
	return g.Children(func() {
		for _, card := range cards {
			box := ui.Column().Style(s.Gap(d.Unit()*2), s.Padding(d.Unit()*4), s.Background(k.Surface),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius)).Role(ui.RoleGroup).Label(card.Title)
			box.Children(func() {
				ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
					if card.Icon != nil {
						ui.Icon(card.Icon).Style(s.Size(20, 20), s.TextColor(k.AccentText))
					}
					ui.Text(card.Title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
				})
				if card.Description != "" {
					ui.Text(card.Description).Style(s.TextColor(k.TextMuted))
				}
				ui.Column().Style(s.Gap(d.Unit())).FocusGroup(ui.Vertical).Children(func() {
					for _, ex := range card.Examples {
						capabilityExample(ex, onExample)
					}
				})
			})
		}
	})
}

// capabilityExample is a quoted example button.
func capabilityExample(text string, onExample func(string)) {
	k, d := core.Tokens(), core.Density()
	b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Padding(d.Unit(), d.Unit()*3), s.Justify(s.Start),
		s.Radius(theme.ControlRadius), s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Hover(s.Background(k.SurfaceHover), s.BorderColor(k.ControlBorder)), s.Pressed(s.Background(k.Selection)), core.ColorFade).Label(text)
	b.OnClick(func() {
		slog.Debug("mujica: capability_cards example", "len", len(text))
		onExample(text)
	})
	b.Children(func() { ui.Text("“" + text + "”").Style(s.TextColor(k.Text)) })
}
