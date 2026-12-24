package finance

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BidAskBarOptions configure a BidAskBar.
type BidAskBarOptions struct {
	// Decimals of the volumes shown; zero shows whole numbers.
	Decimals int
	// Label names the bar; empty uses the built-in name.
	Label string
}

type bidAsk struct {
	share, bid, ask float64
}

// BidAskBar compares buy and sell volume in a split bar.
func BidAskBar[B, A ui.FloatValue](bid B, ask A, opts BidAskBarOptions) ui.Element {
	label := opts.Label
	if label == "" {
		label = core.Msg("bid_ask_bar.label")
	}
	if core.IsNil(bid) {
		panic(fmt.Sprintf("mujica: BidAskBar %q requires non-nil bid", label))
	}
	if core.IsNil(ask) {
		panic(fmt.Sprintf("mujica: BidAskBar %q requires non-nil ask", label))
	}
	if opts.Decimals < 0 {
		panic("mujica: BidAskBar with negative Decimals")
	}
	readBid, readAsk := core.Num(bid), core.Num(ask)
	now := ui.NewMemo(func() bidAsk {
		b, a := readBid(), readAsk()
		if b < 0 || a < 0 || math.IsNaN(b+a) {
			panic("mujica: BidAskBar volumes must be zero or more")
		}
		share := 0.5
		if b+a > 0 {
			share = b / (b + a)
		}
		return bidAsk{share, b, a}
	})
	k := core.Tokens()
	u := core.Density().Unit()
	buyWord, sellWord := core.Msg("bid_ask_bar.buy"), core.Msg("bid_ask_bar.sell")
	buy := func() string {
		v := now.Get()
		return fmt.Sprintf(buyWord, data.StatisticFormat(v.share*100, 1), data.StatisticFormat(v.bid, opts.Decimals))
	}
	sell := func() string {
		v := now.Get()
		return fmt.Sprintf(sellWord, data.StatisticFormat(v.ask, opts.Decimals), data.StatisticFormat((1-v.share)*100, 1))
	}
	up, down := core.TrendColor(1), core.TrendColor(-1)
	empty := func() bool { v := now.Get(); return v.bid+v.ask == 0 }
	ink := func(c s.Color) func() s.Color {
		return func() s.Color {
			if empty() {
				return k.TextMuted
			}
			return c
		}
	}
	root := ui.Column().Style(s.Gap(u), s.MinWidth(160)).Role(ui.RoleMeter).Label(label).
		Description(func() string { return buy() + ", " + sell() })
	return root.Children(func() {
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Gap(u*2)).Children(func() {
			side := func(text func() string, c s.Color) {
				ui.Text(text).Style(s.TextColor(ink(c)), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
			}
			side(buy, up)
			side(sell, down)
		})
		bar := ui.Box().Style(s.Height(8), s.Width(s.Fill))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			v := now.Peek()
			left, right := up, down
			if v.bid+v.ask == 0 {
				left, right = k.Border, k.Border
			}
			split := r.X + r.W*float32(v.share)
			const gap = 2
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(0, split-r.X-gap/2), H: r.H}, left, theme.ControlRadius)
			p.Fill(ui.Rect{X: split + gap/2, Y: r.Y, W: max(0, r.X+r.W-split-gap/2), H: r.H}, right, theme.ControlRadius)
		})
		ui.Effect(func() {
			now.Get()
			bar.Repaint()
		})
	})
}
