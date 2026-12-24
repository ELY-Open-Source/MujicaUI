package finance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PriceChangeBadgeOptions configure a PriceChangeBadge.
type PriceChangeBadgeOptions struct {
	// Decimals of the amount, zero meaning 2; percents show 2.
	Decimals int
	// HidePercent shows only the amount.
	HidePercent bool
}

// PriceChangeBadge shows a signed change and percent with an arrow.
func PriceChangeBadge[V, W ui.FloatValue](change V, percent W, opts PriceChangeBadgeOptions) ui.Element {
	dec := core.PriceDecimals("PriceChangeBadge", opts.Decimals)
	if core.IsNil(change) {
		panic("mujica: PriceChangeBadge requires non-nil change")
	}
	if core.IsNil(percent) {
		panic("mujica: PriceChangeBadge requires non-nil percent")
	}
	amount, share := core.Num(change), core.Num(percent)
	sign := func() int {
		if n := core.TrendSign(amount()); n != 0 {
			return n
		}
		return core.TrendSign(share())
	}
	up, flat, down := core.TrendColor(1), core.TrendColor(0), core.TrendColor(-1)
	col := func() s.Color {
		switch n := sign(); {
		case n > 0:
			return up
		case n < 0:
			return down
		}
		return flat
	}
	text := func() string {
		t := data.StatisticSigned(amount(), dec)
		if !opts.HidePercent {
			t += " (" + data.StatisticSigned(share(), 2) + "%)"
		}
		return t
	}
	words := [3]string{core.TrendWord(-1), core.TrendWord(0), core.TrendWord(1)}
	u := core.Density().Unit()
	return ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Padding(u/2, u*2), s.Radius(theme.ControlRadius), s.NoShrink(true),
		s.Background(func() s.Color { return col().Alpha(0.12) }), s.TextColor(col)).
		Role(ui.RoleText).Label(func() string { return words[sign()+1] + " " + text() }).Children(func() {
		ui.Icon(func() *ui.SVG { return core.TrendIcon(sign()) }).Style(s.Size(s.Length(14), s.Length(14)))
		ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
	})
}
