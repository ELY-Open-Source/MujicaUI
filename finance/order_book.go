package finance

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OrderSide is the buy or sell side.
type OrderSide int

const (
	SideBuy OrderSide = iota + 1
	SideSell
)

// sign is +1 for buying and -1 for selling.
func (s OrderSide) sign() int {
	switch s {
	case SideBuy:
		return 1
	case SideSell:
		return -1
	}
	panic(fmt.Sprintf("mujica: unknown OrderSide %d", s))
}

// BookLevel is a price and the size resting there.
type BookLevel struct {
	Price, Size float64
}

// OrderBookData is the book; bump Version on in-place changes.
type OrderBookData struct {
	Bids, Asks []BookLevel
	Version    int
}

// OrderBookOptions configure an OrderBook.
type OrderBookOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Depth is the levels shown each side; zero means 8.
	Depth int
	// Groups are the offered aggregation steps; nil shows raw levels.
	Groups []float64
	// OnClick runs with the clicked level's price and side.
	OnClick func(price float64, side OrderSide)
}

// orderBookLevel is one shown row: a level, the size up to it and the side's largest sum.
type orderBookLevel struct {
	BookLevel
	cum, total float64
}

type orderBookView struct {
	asks, bids []string
	rows       map[string]orderBookLevel
	bid, ask   float64
}

// OrderBook shows clickable asks over bids with depth bars; group is the aggregation step, zero taking Groups[0].
func OrderBook(group *ui.Signal[float64], book func() OrderBookData, opts OrderBookOptions) ui.Element {
	dec := core.PriceDecimals("OrderBook", opts.Decimals)
	if opts.SizeDecimals < 0 || opts.Depth < 0 {
		panic("mujica: OrderBook SizeDecimals and Depth cannot be negative")
	}
	if group == nil {
		panic("mujica: OrderBook requires non-nil group")
	}
	if book == nil {
		panic("mujica: OrderBook requires non-nil book")
	}
	depth := opts.Depth
	if depth == 0 {
		depth = 8
	}
	groups := slices.Clone(opts.Groups)
	ui.Watch(group.Get, func(step, _ float64) {
		if step == 0 && len(groups) > 0 {
			group.Set(groups[0])
		}
	})
	view := ui.NewMemoFunc(func() orderBookView {
		step := group.Get()
		if step == 0 && len(groups) > 0 {
			step = groups[0]
		}
		if step != 0 && !slices.Contains(groups, step) {
			panic(fmt.Sprintf("mujica: OrderBook Group %v is not one of Groups", step))
		}
		b := book()
		asks, bids := orderBookGroup(b.Asks, step, dec, true), orderBookGroup(b.Bids, step, dec, false)
		asks, bids = asks[:min(depth, len(asks))], bids[:min(depth, len(bids))]
		v := orderBookView{rows: map[string]orderBookLevel{}}
		total := max(orderBookSum(asks), orderBookSum(bids))
		add := func(side OrderSide, l BookLevel, cum float64) string {
			key := fmt.Sprint(side, data.StatisticFormat(l.Price, dec))
			v.rows[key] = orderBookLevel{l, cum, total}
			return key
		}
		cum := orderBookSum(asks)
		for i := len(asks) - 1; i >= 0; i-- {
			v.asks = append(v.asks, add(SideSell, asks[i], cum))
			cum -= asks[i].Size
		}
		cum = 0
		for _, l := range bids {
			cum += l.Size
			v.bids = append(v.bids, add(SideBuy, l, cum))
		}
		if len(asks) > 0 && len(bids) > 0 {
			v.bid, v.ask = bids[0].Price, asks[0].Price
		}
		return v
	}, nil)
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	root := ui.Column().Style(s.Gap(u), s.MinWidth(240)).Role(ui.RoleTable).Label(core.Msg("order_book.label"))
	rows := func(side OrderSide, keys func() []string) {
		col := core.TrendColor(side.sign())
		word := core.Msg(fmt.Sprintf("order_book.side%d", side))
		level := core.Msg("order_book.level")
		ui.For(keys, func(key string) string { return key }, func(key string) {
			orderBookRow(func() orderBookLevel { return view.Get().rows[key] }, col, word, level, side, dec, opts)
		})
	}
	return root.Children(func() {
		if len(groups) > 0 {
			var choices []input.SelectOption[float64]
			for _, g := range groups {
				choices = append(choices, input.SelectOption[float64]{Value: g, Label: data.StatisticFormat(g, dec)})
			}
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				ui.Text(core.Msg("order_book.group")).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
				input.Select(group, choices, input.SelectOptions{Label: core.Msg("order_book.group")}).OnChange(func() {
					slog.Debug("mujica: order_book group", "step", group.Peek())
					root.SetChanged()
				})
			})
		}
		orderBookHeader()
		ui.Column().FocusGroup(ui.Vertical).Children(func() {
			rows(SideSell, func() []string { return view.Get().asks })
			ui.Show(func() bool { v := view.Get(); return len(v.asks) > 0 && len(v.bids) > 0 }, func() {
				ui.Row().Style(s.Padding(u, u*2), s.BorderWidth(theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
					SpreadIndicator(func() float64 { return view.Get().bid }, func() float64 { return view.Get().ask }, SpreadIndicatorOptions{Decimals: dec})
				})
			})
			rows(SideBuy, func() []string { return view.Get().bids })
		})
	})
}

func orderBookSum(ls []BookLevel) float64 {
	var t float64
	for _, l := range ls {
		t += l.Size
	}
	return t
}

// orderBookHeader names the columns.
func orderBookHeader() {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.Row().Style(s.Padding(0, u*2)).Children(func() {
		for i, key := range []string{"order_book.price", "order_book.size", "order_book.total"} {
			t := ui.Text(core.Msg(key)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Grow(1), s.Basis(s.Length(0)))
			if i > 0 {
				t.Style(s.TextAlign(s.End))
			}
		}
	})
}

// orderBookRow is one clickable level with its depth bar.
func orderBookRow(row func() orderBookLevel, col s.Color, word, level string, side OrderSide, dec int, opts OrderBookOptions) {
	k := core.Tokens()
	d := core.Density()
	price := func() string { return data.StatisticFormat(row().Price, dec) }
	size := func() string { return data.StatisticFormat(row().Size, opts.SizeDecimals) }
	b := ui.ButtonBase().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Radius(theme.ControlRadius),
		s.Hover(s.Background(k.SurfaceHover))).
		Label(func() string { return fmt.Sprintf(level, word, price(), size()) }).
		OnClick(func() {
			slog.Debug("mujica: order_book clicked", "side", side)
			if opts.OnClick != nil {
				opts.OnClick(row().Price, side)
			}
		})
	ui.Effect(func() {
		row()
		b.Repaint()
	})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		l := ui.Untrack(row)
		if l.total <= 0 {
			return
		}
		w := r.W * float32(l.cum/l.total)
		p.Fill(ui.Rect{X: r.X + r.W - w, Y: r.Y + 2, W: w, H: r.H - 4}, col.Alpha(0.14), 0)
	})
	b.Children(func() {
		cell := s.Of(s.FontFeatures("tnum"), s.Grow(1), s.Basis(s.Length(0)), s.SingleLine(true))
		ui.Text(price).Style(cell, s.TextColor(col), s.FontWeight(600))
		ui.Text(size).Style(cell, s.TextAlign(s.End))
		ui.Text(func() string { return data.StatisticFormat(row().cum, opts.SizeDecimals) }).Style(cell, s.TextColor(k.TextMuted), s.TextAlign(s.End))
	})
}

// orderBookGroup merges levels into group steps, best first.
func orderBookGroup(ls []BookLevel, group float64, dec int, up bool) []BookLevel {
	scale := math.Pow(10, float64(dec))
	step := int64(1)
	if group != 0 {
		step = int64(math.Round(group * scale))
		if step < 1 || math.Abs(group*scale-float64(step)) > 1e-6 {
			panic(fmt.Sprintf("mujica: OrderBook group %v is not a whole number of %d-decimal ticks", group, dec))
		}
	}
	sizes := map[int64]float64{}
	for _, l := range ls {
		if l.Price < 0 || l.Size < 0 {
			panic("mujica: OrderBook levels need prices and sizes of zero or more")
		}
		t := int64(math.Round(l.Price * scale))
		// Bids round down, asks up: groups never beat real prices.
		b := t / step * step
		if up && b < t {
			b += step
		}
		sizes[b] += l.Size
	}
	out := make([]BookLevel, 0, len(sizes))
	for t, sz := range sizes {
		out = append(out, BookLevel{Price: float64(t) / scale, Size: sz})
	}
	slices.SortFunc(out, func(a, b BookLevel) int {
		if up {
			return cmp.Compare(a.Price, b.Price)
		}
		return cmp.Compare(b.Price, a.Price)
	})
	return out
}
