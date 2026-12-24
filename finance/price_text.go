package finance

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// priceTextFlash is the tint's fade, three state steps long.
const priceTextFlash = 3 * theme.StateDuration

// PriceTextOptions configure a PriceText.
type PriceTextOptions struct {
	// Decimals shown; zero means 2.
	Decimals int
	// NoGrouping drops the thousands separators.
	NoGrouping bool
	// Compare marks the price's move from Reference.
	Compare   bool
	Reference float64
	// NoFlash keeps the price still when it changes.
	NoFlash bool
	// Size is the font size; zero is the body size.
	Size float32
}

// PriceText shows a price; a change tints it once.
func PriceText[V ui.FloatValue](value V, opts PriceTextOptions) ui.Element {
	dec := core.PriceDecimals("PriceText", opts.Decimals)
	if opts.Size < 0 {
		panic("mujica: PriceText with negative Size")
	}
	if core.IsNil(value) {
		panic("mujica: PriceText requires non-nil value")
	}
	size := opts.Size
	if size == 0 {
		size = theme.BodySize
	}
	read := core.Num(value)
	text := func() string {
		if opts.NoGrouping {
			return core.PriceUngrouped(read(), dec)
		}
		return data.StatisticFormat(read(), dec)
	}
	sign := func() int { return core.TrendSign(read() - opts.Reference) }
	k := core.Tokens()
	up, flat, down := core.TrendColor(1), core.TrendColor(0), core.TrendColor(-1)
	pick := func(sign int) s.Color {
		switch {
		case sign > 0:
			return up
		case sign < 0:
			return down
		}
		return flat
	}
	words := [3]string{core.TrendWord(-1), core.TrendWord(0), core.TrendWord(1)}
	col, spoken := func() s.Color { return k.Text }, text
	if opts.Compare {
		col = func() s.Color { return pick(sign()) }
		spoken = func() string { return text() + ", " + words[sign()+1] }
	}
	e := ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center), s.Padding(0, 2), s.Radius(theme.ControlRadius), s.NoShrink(true), s.TextColor(col))
	var last float64
	var at time.Time
	seen, dir := false, 0
	c := ui.Current()
	// The shown text's binding sees each new price; a price that never changes needs no watch of its own.
	shown := func() string {
		v := read()
		if seen && v != last {
			at, dir = c.Now(), core.TrendSign(v-last)
			slog.Debug("mujica: price_text changed", "dir", dir)
			e.Repaint()
		}
		last, seen = v, true
		return text()
	}
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		if opts.NoFlash || at.IsZero() || p.ReduceMotion() {
			return
		}
		if t := p.Now().Sub(at); t < priceTextFlash {
			p.Fill(r, pick(dir).Alpha(0.2*float32(1-float64(t)/float64(priceTextFlash))), theme.ControlRadius)
			p.AnimationFrame()
		}
	})
	return e.Role(ui.RoleText).Label(spoken).Children(func() {
		if opts.Compare {
			ui.Icon(func() *ui.SVG { return core.TrendIcon(sign()) }).Style(s.Size(s.Length(size*0.85), s.Length(size*0.85)))
		}
		ui.Text(shown).Style(s.FontSize(core.FontSize(size)), s.FontFeatures("tnum"), s.FontWeight(500), s.SingleLine(true))
	})
}
