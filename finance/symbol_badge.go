package finance

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MarketSymbol is a tradable instrument as the caller lists it.
type MarketSymbol struct {
	// ID identifies the instrument in a list; unique.
	ID         string
	Code, Name string
	// Market is the venue, such as NASDAQ or SSE.
	Market string
	Type   string
}

// SymbolBadgeOptions configure a SymbolBadge.
type SymbolBadgeOptions struct {
	// OnClick makes the badge a button; nil shows it as text.
	OnClick func()
}

// SymbolBadge shows a code with its market and type tags.
func SymbolBadge(sym MarketSymbol, opts SymbolBadgeOptions) ui.Element {
	if sym.Code == "" {
		panic("mujica: SymbolBadge needs a Code")
	}
	k, u := core.Tokens(), core.Density().Unit()
	var e ui.Element
	if opts.OnClick != nil {
		e = ui.ButtonBase().Style(s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).OnClick(func() {
			slog.Debug("mujica: symbol_badge click", "code", sym.Code)
			opts.OnClick()
		})
	} else {
		e = ui.Row().Role(ui.RoleText)
	}
	e.Style(s.MinHeight(theme.MinHitSize), s.Gap(u), s.Align(s.Center), s.Padding(0, u), s.Radius(theme.ControlRadius),
		s.NoShrink(true), s.Width(s.MaxContent)).Label(symbolBadgeName(sym))
	return e.Children(func() {
		ui.Text(sym.Code).Style(s.Font(theme.MonoFont), s.FontWeight(700), s.TextColor(k.Text), s.SingleLine(true))
		for _, tag := range []string{sym.Market, sym.Type} {
			if tag != "" {
				ui.Row().Style(s.Padding(1, u), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
					s.Background(k.Background)).Children(func() {
					ui.Text(tag).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
				})
			}
		}
	})
}

// symbolBadgeName reads code, name, market and type.
func symbolBadgeName(sym MarketSymbol) string {
	var parts []string
	for _, p := range []string{sym.Code, sym.Name, sym.Market, sym.Type} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}
