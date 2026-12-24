package finance

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// L2Level is a level's price, size and order count.
type L2Level struct {
	Price, Size float64
	Orders      int
}

// Level2Data holds the bid and ask levels, best first.
type Level2Data struct {
	Bids, Asks []L2Level
}

// Level2QuotesOptions configure a Level2Quotes.
type Level2QuotesOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Levels shown each side; zero means 5.
	Levels int
}

// level2Mark is a level's last values and size move.
type level2Mark struct {
	price, size float64
	dir         int
	at          time.Time
	seen        bool
}

// see takes the level's values at now and reports a change.
func (m *level2Mark) see(l L2Level, now time.Time) bool {
	changed := m.seen && (l.Price != m.price || l.Size != m.size)
	if changed {
		// A new price is a new level, not a move.
		m.dir, m.at = 0, now
		if l.Price == m.price {
			m.dir = core.TrendSign(l.Size - m.size)
		}
	}
	m.price, m.size, m.seen = l.Price, l.Size, true
	return changed
}

// Level2Quotes lists bid and ask levels; changes flash and mark.
func Level2Quotes(levels func() Level2Data, opts Level2QuotesOptions) ui.Element {
	if levels == nil {
		panic("mujica: Level2Quotes requires non-nil levels")
	}
	dec := core.PriceDecimals("Level2Quotes", opts.Decimals)
	if opts.SizeDecimals < 0 || opts.Levels < 0 {
		panic("mujica: Level2Quotes SizeDecimals and Levels cannot be negative")
	}
	n := opts.Levels
	if n == 0 {
		n = 5
	}
	u := core.Density().Unit()
	root := ui.Row().Style(s.Gap(u*3), s.Align(s.Start)).Role(ui.RoleTable).Label(core.Msg("level2_quotes.label"))
	return root.Children(func() {
		for _, side := range []OrderSide{SideBuy, SideSell} {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				for i := range n {
					level2Row(side, i, func() (L2Level, bool) {
						all := levels().Bids
						if side == SideSell {
							all = levels().Asks
						}
						if i < len(all) {
							return all[i], true
						}
						return L2Level{}, false
					}, dec, opts.SizeDecimals)
				}
			})
		}
	})
}

// level2Row is one level with its move mark.
func level2Row(side OrderSide, i int, read func() (L2Level, bool), dec, sizeDec int) {
	c := ui.Current()
	k := core.Tokens()
	d := core.Density()
	name := fmt.Sprintf(core.Msg(fmt.Sprintf("level2_quotes.side%d", side)), i+1)
	ordersWord := core.Msg("level2_quotes.orders")
	level := ui.NewMemo(func() L2Level {
		l, _ := read()
		return l
	})
	filled := ui.NewMemo(func() bool {
		_, ok := read()
		return ok
	})
	mark := &level2Mark{}
	moved := ui.NewSignal(0)
	row := ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2),
		s.Radius(theme.ControlRadius), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Role(ui.RoleRow)
	row.Label(func() string {
		if !filled.Get() {
			return ""
		}
		l := level.Get()
		return name + " " + data.StatisticFormat(l.Price, dec) + " " + data.StatisticFormat(l.Size, sizeDec) + " " + fmt.Sprintf(ordersWord, l.Orders)
	})
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if p.ReduceMotion() || mark.at.IsZero() || !filled.Peek() {
			return
		}
		if t := p.Now().Sub(mark.at); t < priceTextFlash {
			p.Fill(r, k.Selection.Alpha(1-float32(float64(t)/float64(priceTextFlash))), theme.ControlRadius)
			p.AnimationFrame()
		}
	})
	ui.Watch(level.Get, func(l, _ L2Level) {
		if !filled.Peek() {
			return
		}
		if mark.see(l, c.Now()) {
			slog.Debug("mujica: level2_quotes level changed", "level", name)
			moved.Set(moved.Peek() + 1)
			row.Repaint()
		}
	})
	col := core.TrendColor(side.sign())
	row.Children(func() {
		ui.Text(name).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.Width(28))
		ui.Show(filled, func() {
			ui.Text(func() string { return data.StatisticFormat(level.Get().Price, dec) }).
				Style(s.TextColor(col), s.FontFeatures("tnum"), s.FontWeight(600), s.Grow(1), s.Basis(0), s.SingleLine(true))
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Justify(s.End), s.Grow(1), s.Basis(0)).Children(func() {
				dir := func() int {
					moved.Get()
					return mark.dir
				}
				ui.Show(func() bool { return dir() != 0 }, func() {
					ui.Icon(func() *ui.SVG { return core.TrendIcon(dir()) }).
						Style(s.Size(12, 12), s.TextColor(func() s.Color { return core.TrendColor(dir()) }))
				})
				ui.Text(func() string { return data.StatisticFormat(level.Get().Size, sizeDec) }).Style(s.FontFeatures("tnum"), s.SingleLine(true))
			})
			ui.Text(func() string { return fmt.Sprint(level.Get().Orders) }).
				Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.TextAlign(s.End), s.Width(36), s.SingleLine(true))
		}, func() {
			ui.Text("—").Style(s.TextColor(k.TextMuted))
		})
	})
}
