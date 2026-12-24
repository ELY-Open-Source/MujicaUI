package finance

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SpreadIndicatorOptions configure a SpreadIndicator.
type SpreadIndicatorOptions struct {
	// Decimals of the spread; zero means 2.
	Decimals int
	// WarnPercent flags spreads this wide, in percent; zero never.
	WarnPercent float64
}

type spreadNote struct {
	text, note, icon string
}

// SpreadIndicator shows ask minus bid and its percent.
func SpreadIndicator[B, A ui.FloatValue](bid B, ask A, opts SpreadIndicatorOptions) ui.Element {
	if core.IsNil(bid) {
		panic("mujica: SpreadIndicator requires non-nil bid")
	}
	if core.IsNil(ask) {
		panic("mujica: SpreadIndicator requires non-nil ask")
	}
	if opts.WarnPercent < 0 {
		panic("mujica: SpreadIndicator with negative WarnPercent")
	}
	dec := core.PriceDecimals("SpreadIndicator", opts.Decimals)
	low, high := core.Num(bid), core.Num(ask)
	k, u := core.Tokens(), core.Density().Unit()
	form, crossed, wide := core.Msg("spread_indicator.value"), core.Msg("spread_indicator.crossed"), core.Msg("spread_indicator.wide")
	now := ui.NewMemo(func() spreadNote {
		b, a := low(), high()
		spread, pct := a-b, 0.0
		if mid := (a + b) / 2; mid > 0 {
			pct = spread / mid * 100
		}
		n := spreadNote{text: fmt.Sprintf(form, data.StatisticFormat(spread, dec), data.StatisticFormat(pct, 3))}
		switch {
		case spread < 0:
			n.note, n.icon = crossed, "circle-alert"
		case opts.WarnPercent > 0 && pct >= opts.WarnPercent:
			n.note, n.icon = wide, "triangle-alert"
		}
		return n
	})
	root := ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleStatus).
		Label(func() string { return now.Get().text + " " + now.Get().note })
	return root.Children(func() {
		ui.Text(core.Msg("spread_indicator.title")).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
		ui.Text(func() string { return now.Get().text }).Style(s.FontFeatures("tnum"), s.FontWeight(500), s.SingleLine(true))
		ui.DynamicOn(func() string { return now.Get().icon }, func(icon string) {
			if icon == "" {
				return
			}
			col := k.Warning
			if icon == "circle-alert" {
				col = k.Danger
			}
			ui.Row().Style(s.Gap(u/2), s.Align(s.Center), s.TextColor(col)).Children(func() {
				ui.Icon(icons.Must(icon)).Style(s.Size(14, 14))
				ui.Text(func() string { return now.Get().note }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.SingleLine(true))
			})
		})
	})
}
