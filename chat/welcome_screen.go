package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// WelcomeScreenOptions configure a WelcomeScreen. Greeting is required.
type WelcomeScreenOptions struct {
	Greeting string
	Subtitle string
	Cards    []CapabilityCard
	// Prompts is the slot for starter prompts, such as SuggestionChips.
	Prompts func()
	// OnExample hears the card example clicked.
	OnExample func(text string)
}

// WelcomeScreen greets a new conversation with cards and prompts.
func WelcomeScreen(opts WelcomeScreenOptions) ui.Element {
	if opts.Greeting == "" {
		panic("mujica: WelcomeScreen needs a Greeting")
	}
	k := core.Tokens()
	d := core.Density()
	col := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(880), s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(d.Unit()*4), s.Padding(d.Unit()*8, d.Unit()*4))
	return col.Children(func() {
		ui.Text(opts.Greeting).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H1Size)), s.TextColor(k.Text), s.TextAlign(s.Center)).Role(ui.RoleText)
		ui.Box().Style(s.Width(220), s.Height(9)).Draw(func(p *ui.Painter, r ui.Rect) {
			internal.RuleDiamond(p, r, 8, 6, k.Ornament)
		})
		if opts.Subtitle != "" {
			ui.Text(opts.Subtitle).Style(s.TextColor(k.TextMuted), s.TextAlign(s.Center))
		}
		if len(opts.Cards) > 0 {
			choose := func(text string) {
				if opts.OnExample != nil {
					opts.OnExample(text)
				}
			}
			CapabilityCards(opts.Cards, choose, CapabilityCardsOptions{Columns: min(3, len(opts.Cards))}).Style(s.Width(s.Fill))
		}
		if opts.Prompts != nil {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(opts.Prompts)
		}
	})
}
