package finance

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IndexQuote is an index's level; ID keys it in a list.
type IndexQuote struct {
	ID            string
	Name          string
	Price         float64
	Change        float64
	ChangePercent float64
	// Series is recent levels; empty hides the chart.
	Series []float64
}

// IndexCardOptions configure an IndexCard.
type IndexCardOptions struct {
	// Decimals of the level and change; zero means 2.
	Decimals int
	// OnClick makes the card a button.
	OnClick func()
}

// IndexCard shows an index's level, move and recent series.
func IndexCard(q func() IndexQuote, opts IndexCardOptions) ui.Element {
	if q == nil {
		panic("mujica: IndexCard requires non-nil q")
	}
	checked := func() IndexQuote {
		v := q()
		if v.Name == "" {
			panic("mujica: IndexCard needs a Name")
		}
		return v
	}
	name := func() string { return checked().Name }
	dec := core.PriceDecimals("IndexCard", opts.Decimals)
	k := core.Tokens()
	u := core.Density().Unit()
	var e ui.Element
	if opts.OnClick != nil {
		e = ui.ButtonBase().Style(s.Justify(s.Start)).
			OnClick(func() {
				slog.Debug("mujica: index_card click", "name", ui.Untrack(name))
				opts.OnClick()
			})
	} else {
		e = ui.Row().Role(ui.RoleGroup)
	}
	base := []s.Attr{s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(u), s.Padding(u * 3), s.Width(200), s.NoShrink(true),
		s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)}
	if opts.OnClick != nil {
		base = append(base, s.Hover(s.BorderColor(k.ControlBorder), s.Background(k.SurfaceHover)))
	}
	return e.Style(base...).Label(name).Children(func() {
		ui.Text(name).Style(s.Font(theme.SerifFont), s.TextColor(k.TextMuted), s.SingleLine(true))
		PriceText(func() float64 { return q().Price }, PriceTextOptions{Decimals: dec, Size: theme.H3Size})
		ui.Row().Children(func() {
			PriceChangeBadge(func() float64 { return q().Change }, func() float64 { return q().ChangePercent }, PriceChangeBadgeOptions{Decimals: dec})
		})
		ui.Show(func() bool { return len(q().Series) > 0 }, func() {
			chart.Sparkline(func() []float64 { return q().Series }, chart.SparklineOptions{Frame: chart.ChartFrame{Label: ui.Untrack(name)}, Width: 120})
		})
	})
}
