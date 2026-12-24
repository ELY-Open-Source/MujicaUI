package finance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Quote is an instrument's price and change since the close.
type Quote struct {
	Symbol, Name  string
	Price         float64
	Change        float64
	ChangePercent float64
}

// QuoteCardOptions configure a QuoteCard.
type QuoteCardOptions struct {
	// Decimals of the price and change; zero means 2.
	Decimals int
	// Chart builds the mini chart slot; nil leaves it out.
	Chart func()
}

// QuoteCard shows a symbol, name, price, change and mini chart.
func QuoteCard(quote func() Quote, opts QuoteCardOptions) ui.Element {
	if quote == nil {
		panic("mujica: QuoteCard requires non-nil quote")
	}
	dec := core.PriceDecimals("QuoteCard", opts.Decimals)
	q := ui.NewMemo(func() Quote {
		v := quote()
		if v.Symbol == "" {
			panic("mujica: QuoteCard needs a Symbol")
		}
		return v
	})
	q.Peek()
	k, u := core.Tokens(), core.Density().Unit()
	symbol := func() string { return q.Get().Symbol }
	root := ui.Column().Style(s.Gap(u*2), s.Padding(u*4), s.MinWidth(200), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleGroup).Label(symbol)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.End)).Children(func() {
			ui.Text(symbol).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.SingleLine(true))
			ui.Show(func() bool { return q.Get().Name != "" }, func() {
				ui.Text(func() string { return q.Get().Name }).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)),
					s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
			})
		})
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.Wrap(true)).Children(func() {
			PriceText(func() float64 { return q.Get().Price }, PriceTextOptions{Decimals: dec, Size: theme.H2Size})
			PriceChangeBadge(func() float64 { return q.Get().Change }, func() float64 { return q.Get().ChangePercent },
				PriceChangeBadgeOptions{Decimals: dec})
		})
		if opts.Chart != nil {
			ui.Box().Style(s.Height(40), s.Width(s.Fill)).Children(opts.Chart)
		}
	})
}
