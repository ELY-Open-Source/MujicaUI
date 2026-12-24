package chart

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TrendIndicatorOptions configure a TrendIndicator.
type TrendIndicatorOptions struct {
	// Precision is the decimals shown, 0 or more.
	Precision int
	// Unit follows the number, as "%".
	Unit string
	// Note explains the change, as "vs last week".
	Note string
	// Invert marks falls as good, as for costs or errors.
	Invert bool
	// Format replaces the built-in signed number.
	Format func(v float64) string
}

// TrendIndicator shows a followed signed change, its direction, and semantic color.
func TrendIndicator[V ui.FloatValue](change V, opts TrendIndicatorOptions) ui.Element {
	const bad = "mujica: TrendIndicator needs a number and Precision ≥ 0"
	if opts.Precision < 0 || core.IsNil(change) {
		panic(bad)
	}
	num := core.Num(change)
	value := func() float64 {
		v := num()
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(bad)
		}
		return v
	}
	k := core.Tokens()
	u := core.Density().Unit()
	words := map[int]string{-1: core.Msg("trend_indicator.down"), 0: core.Msg("trend_indicator.flat"), 1: core.Msg("trend_indicator.up")}
	text := func() string { return trendText(value(), opts) }
	col := func() s.Color {
		switch v := value(); {
		case v == 0:
			return k.TextMuted
		case (v > 0) != opts.Invert:
			return k.Success
		}
		return k.Danger
	}
	sign := func() int {
		switch v := value(); {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	e := ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Wrap(true)).Role(ui.RoleText).Label(func() string { return words[sign()] + " " + text() })
	return e.Children(func() {
		ui.Row().Style(s.Gap(u/2), s.Align(s.Center), s.TextColor(col)).Children(func() {
			marks := map[int]*ui.SVG{-1: icons.Must("arrow-down"), 0: icons.Must("minus"), 1: icons.Must("arrow-up")}
			ui.Icon(func() *ui.SVG { return marks[sign()] }).Style(s.Size(14, 14))
			ui.Text(text).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
		})
		if opts.Note != "" {
			ui.Text(opts.Note).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		}
	})
}

// trendText formats the signed change.
func trendText(change float64, opts TrendIndicatorOptions) string {
	if opts.Format != nil {
		return opts.Format(change)
	}
	return data.StatisticSigned(change, opts.Precision) + opts.Unit
}
