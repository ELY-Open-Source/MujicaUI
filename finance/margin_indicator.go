package finance

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MarginIndicatorOptions configure a MarginIndicator. Zero lines mean 80% and 100%.
type MarginIndicatorOptions struct {
	// Warning and Liquidation are margin ratios, Warning below Liquidation.
	Warning, Liquidation float64
	// Label names the indicator; empty uses the built-in "Margin ratio".
	Label string
}

// MarginIndicator shows maintenance over equity against its two lines.
func MarginIndicator[V ui.FloatValue](ratio V, opts MarginIndicatorOptions) ui.Element {
	label := opts.Label
	if label == "" {
		label = core.Msg("margin_indicator.label")
	}
	if core.IsNil(ratio) {
		panic(fmt.Sprintf("mujica: MarginIndicator %q requires non-nil ratio", label))
	}
	warn, liq := opts.Warning, opts.Liquidation
	if warn == 0 && liq == 0 {
		warn, liq = 0.8, 1
	}
	read := core.Num(ratio)
	now := ui.NewMemo(func() float64 {
		v := read()
		if !(warn > 0 && warn < liq) || v < 0 || math.IsNaN(v) {
			panic(fmt.Sprintf("mujica: MarginIndicator ratio %v, lines %v and %v: need 0 < Warning < Liquidation", v, warn, liq))
		}
		return v
	})
	ui.Effect(func() { now.Get() })
	k := core.Tokens()
	u := core.Density().Unit()
	words := [3]string{core.Msg("margin_indicator.safe"), core.Msg("margin_indicator.warning"), core.Msg("margin_indicator.liquidation")}
	cols := [3]s.Color{k.Success, k.Warning, k.Danger}
	marks := [3]string{"circle-check", "triangle-alert", "circle-x"}
	level := func(v float64) int {
		switch {
		case v >= liq:
			return 2
		case v >= warn:
			return 1
		}
		return 0
	}
	status := func() string { return words[level(now.Get())] }
	col := func() s.Color { return cols[level(now.Get())] }
	pct := func(v float64) string { return data.StatisticFormat(v*100, 1) + "%" }
	spoken := core.Msg("margin_indicator.spoken")
	root := ui.Column().Style(s.Gap(u*2), s.MinWidth(220)).Role(ui.RoleMeter).Label(label).
		Description(func() string { return fmt.Sprintf(spoken, pct(now.Get()), status(), pct(warn), pct(liq)) })
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return pct(now.Get()) }).
				Style(s.FontSize(core.FontSize(theme.H3Size)), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
			ui.Row().Style(s.Gap(u/2), s.Align(s.Center), s.TextColor(col)).Children(func() {
				ui.Icon(func() *ui.SVG { return icons.Must(marks[level(now.Get())]) }).Style(s.Size(14, 14))
				ui.Text(status).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.SingleLine(true))
			})
		})
		bar := ui.Box().Style(s.Height(14), s.Width(s.Fill))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			v := now.Peek()
			top := math.Max(liq*1.25, v)
			track := ui.Rect{X: r.X, Y: r.Y + 3, W: r.W, H: 8}
			p.Fill(track, k.SurfaceHover, theme.ControlRadius)
			p.Fill(ui.Rect{X: track.X, Y: track.Y, W: track.W * float32(v/top), H: track.H}, cols[level(v)], theme.ControlRadius)
			// The liquidation line is drawn heavier than the warning line.
			for i, line := range []float64{warn, liq} {
				x := track.X + track.W*float32(line/top)
				p.Line(x, r.Y, x, r.Y+r.H, 1.5+float32(i)*1.5, k.Text)
			}
		})
		ui.Effect(func() {
			now.Get()
			bar.Repaint()
		})
		ui.Row().Style(s.Gap(u*4), s.Wrap(true)).Children(func() {
			for _, t := range []string{core.Msg("margin_indicator.warning_line") + " " + pct(warn), core.Msg("margin_indicator.liquidation_line") + " " + pct(liq)} {
				ui.Text(t).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
	})
}
