package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CardOptions configure a Card.
type CardOptions struct {
	// Title heads the card in the serif face; empty shows no header.
	Title string
	// Footer builds the bottom slot, below a divider; nil shows none.
	Footer func()
	// Decorated draws a double border and corner ornaments in Ornament.
	Decorated bool
}

// cardInset is how far the inner line of a decorated card sits inside.
const cardInset float32 = 4

// Card groups content on a surface with an outline. It adds no click behavior.
func Card(opts CardOptions, body func()) ui.Element {
	need(body, "Card", "body")
	k, u := core.Tokens(), core.Density().Unit()
	pad, border := u*4, k.Border
	if opts.Decorated {
		pad, border = pad+cardInset+2, k.Ornament
	}
	card := ui.Column().Style(s.Background(k.Surface), s.Radius(theme.CardRadius), s.Gap(u*3), s.Padding(pad),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(border)).Role(ui.RoleGroup)
	if opts.Title != "" {
		card.Label(opts.Title)
	}
	if opts.Decorated {
		card.DrawOver(func(p *ui.Painter, r ui.Rect) { internal.Frame(p, r, cardInset, 9, k.Ornament) })
	}
	return card.Children(func() {
		if opts.Title != "" {
			ui.Text(opts.Title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.LineHeight(1.3))
			if opts.Decorated {
				ui.Box().Style(s.Height(7), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { internal.RuleDiamond(p, r, 6, 7, k.Ornament) })
			}
		}
		ui.Column().Style(s.Gap(u * 2)).Children(body)
		if opts.Footer != nil {
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(k.Border))
			ui.Row().Style(s.Gap(u*2), s.Justify(s.End), s.Wrap(true)).Children(opts.Footer)
		}
	})
}
