package data

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StatisticOptions configure a Statistic. It formats values; it computes none.
type StatisticOptions struct {
	Title string
	// Precision is the number of decimals, 0 or more.
	Precision int
	// Prefix and Suffix wrap the number, as "$" or "×"; Unit follows it, smaller.
	Prefix, Suffix, Unit string
	// Format replaces the built-in grouped decimal formatting.
	Format func(v float64) string
	// Change follows, and shows the caller's change with a sign and an arrow; nil shows none.
	Change     func() float64
	ChangeUnit string
	// ChangeNote explains the change, as "vs last week".
	ChangeNote string
}

// Statistic shows a headline number, which follows value, with its title, unit and change.
func Statistic[V ui.FloatValue](value V, opts StatisticOptions) ui.Element {
	if opts.Precision < 0 {
		panic("mujica: Statistic with negative Precision")
	}
	need(value, "Statistic", "value")
	k, u, read := core.Tokens(), core.Density().Unit(), core.Num(value)
	format := opts.Format
	if format == nil {
		format = func(v float64) string { return StatisticFormat(v, opts.Precision) }
	}
	num := func() string { return opts.Prefix + format(read()) + opts.Suffix }
	change := func() string { return StatisticSigned(opts.Change(), opts.Precision) + opts.ChangeUnit }
	caption := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	up, flat, down := core.Msg("statistic.up"), core.Msg("statistic.flat"), core.Msg("statistic.down")
	return ui.Column().Style(s.Gap(u)).Role(ui.RoleGroup).Label(func() string {
		spoken := strings.TrimSpace(opts.Title + " " + num() + " " + opts.Unit)
		if opts.Change == nil {
			return spoken
		}
		return spoken + ", " + bySign(opts.Change(), up, flat, down) + " " + change()
	}).Children(func() {
		if opts.Title != "" {
			ui.Text(opts.Title).Style(caption)
		}
		ui.Row().Style(s.Gap(u), s.Align(s.End)).Children(func() {
			ui.Text(num).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H1Size)), s.FontWeight(600), s.LineHeight(1.2), s.SingleLine(true))
			if opts.Unit != "" {
				ui.Text(opts.Unit).Style(s.TextColor(k.TextMuted), s.Padding(0, 0, u, 0))
			}
		})
		if opts.Change == nil {
			return
		}
		rise, level, fall := icons.Must("arrow-up"), icons.Must("minus"), icons.Must("arrow-down")
		ui.Row().Style(s.Gap(u), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Gap(u/2), s.TextColor(func() s.Color { return bySign(opts.Change(), k.Success, k.TextMuted, k.Danger) })).Children(func() {
				ui.Icon(func() *ui.SVG { return bySign(opts.Change(), rise, level, fall) }).Style(iconSize(14))
				ui.Text(change).Style(s.FontWeight(600), s.SingleLine(true))
			})
			if opts.ChangeNote != "" {
				ui.Text(opts.ChangeNote).Style(caption)
			}
		})
	})
}

// bySign picks up for a rise, down for a fall and flat for neither.
func bySign[T any](change float64, up, flat, down T) T {
	switch {
	case change > 0:
		return up
	case change < 0:
		return down
	}
	return flat
}

// StatisticFormat writes v with p decimals and comma-grouped thousands.
func StatisticFormat(v float64, p int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', p, 64)
	whole, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	if v < 0 && strings.Trim(s, "0.") != "" {
		b.WriteString("−")
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if frac != "" {
		b.WriteString("." + frac)
	}
	return b.String()
}

// StatisticSigned writes a change with an explicit sign.
func StatisticSigned(v float64, p int) string {
	s := StatisticFormat(math.Abs(v), p)
	switch {
	case v > 0:
		return "+" + s
	case v < 0:
		return "−" + s
	}
	return s
}
