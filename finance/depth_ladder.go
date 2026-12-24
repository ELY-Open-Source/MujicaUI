package finance

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DepthLadderOptions configure a DepthLadder. TickSize is required.
type DepthLadderOptions struct {
	TickSize float64
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Rows shown; zero means 15.
	Rows int
	// OnOrder runs with the clicked cell's price and side.
	OnOrder func(price float64, side OrderSide)
}

type depthIndex struct{ bids, asks map[int64]float64 }

// DepthLadder is a price ladder around last; offset is its scroll from last, in ticks.
func DepthLadder[L ui.FloatValue](offset *ui.Signal[int], last L, book func() OrderBookData, opts DepthLadderOptions) ui.Element {
	switch {
	case offset == nil:
		panic("mujica: DepthLadder requires non-nil offset")
	case core.IsNil(last):
		panic("mujica: DepthLadder requires non-nil last")
	case book == nil:
		panic("mujica: DepthLadder requires non-nil book")
	}
	dec := core.PriceDecimals("DepthLadder", opts.Decimals)
	if opts.SizeDecimals < 0 || opts.Rows < 0 {
		panic("mujica: DepthLadder SizeDecimals and Rows cannot be negative")
	}
	scale := math.Pow(10, float64(dec))
	tick := int64(math.Round(opts.TickSize * scale))
	if tick < 1 || math.Abs(opts.TickSize*scale-float64(tick)) > 1e-6 {
		panic(fmt.Sprintf("mujica: DepthLadder TickSize %v is not a whole number of %d-decimal units", opts.TickSize, dec))
	}
	rows := opts.Rows
	if rows == 0 {
		rows = 15
	}
	// The index is rebuilt only as the book changes.
	index := ui.NewMemoFunc(func() depthIndex {
		b := book()
		by := func(ls []BookLevel) map[int64]float64 {
			m := make(map[int64]float64, len(ls))
			for _, l := range ls {
				m[int64(math.Round(l.Price*scale/float64(tick)))*tick] += l.Size
			}
			return m
		}
		return depthIndex{by(b.Bids), by(b.Asks)}
	}, nil)
	price := core.Num(last)
	center := ui.NewMemo(func() int64 { return int64(math.Round(price()*scale/float64(tick))) * tick })
	ticks := ui.NewMemoFunc(func() []int64 {
		top := center.Get() + int64(offset.Get()+rows/2)*tick
		out := make([]int64, rows)
		for i := range out {
			out[i] = top - int64(i)*tick
		}
		return out
	}, slices.Equal[[]int64])
	k := core.Tokens()
	d := core.Density()
	root := ui.Column().Style(s.Gap(d.Unit())).Role(ui.RoleTable).Label(core.Msg("depth_ladder.label"))
	move := func(by int) {
		if by != 0 {
			offset.Set(offset.Peek() + by)
			root.SetChanged()
			slog.Debug("mujica: depth_ladder scrolled", "offset", offset.Peek())
		}
	}
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyPageUp:
			move(rows / 2)
		case ui.KeyPageDown:
			move(-rows / 2)
		default:
			return false
		}
		return true
	})
	return root.Children(func() {
		caption := s.Of(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.Grow(1), s.Basis(0))
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(core.Msg("depth_ladder.bid")).Style(caption, s.TextAlign(s.End))
			ui.Text(core.Msg("depth_ladder.price")).Style(caption, s.TextAlign(s.Center))
			ui.Text(core.Msg("depth_ladder.ask")).Style(caption)
		})
		grid := ui.Column().FocusGroup(ui.Vertical | ui.Horizontal)
		grid.OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.DY == 0 {
				return false
			}
			move(int(math.Copysign(1, float64(-ev.DY))))
			return true
		})
		grid.Children(func() {
			ui.For(ticks, func(t int64) int64 { return t }, func(t int64) {
				depthLadderRow(t, func() bool { return t == center.Get() }, index, scale, dec, opts)
			})
		})
		ui.Show(func() bool { return offset.Get() != 0 }, func() {
			input.Button(core.Msg("depth_ladder.recenter"), func() {
				offset.Set(0)
				root.SetChanged()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost },
				Icon: func() *ui.SVG { return icons.Must("refresh-cw") }})
		})
	})
}

// depthLadderRow is a buy cell, the price, a sell cell.
func depthLadderRow(t int64, current func() bool, index *ui.Memo[depthIndex], scale float64, dec int, opts DepthLadderOptions) {
	k := core.Tokens()
	d := core.Density()
	price := float64(t) / scale
	text := data.StatisticFormat(price, dec)
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Stretch), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
		cell := func(side OrderSide, size func() float64) {
			label := fmt.Sprintf(core.Msg(fmt.Sprintf("depth_ladder.order%d", side)), text)
			justify := s.Start
			if side == SideBuy {
				justify = s.End
			}
			col := core.TrendColor(side.sign())
			b := ui.ButtonBase().Style(s.Grow(1), s.Basis(0), s.Padding(0, d.Unit()*2), s.Justify(justify),
				s.Hover(s.Background(col.Alpha(0.14)))).Label(label).OnClick(func() {
				slog.Debug("mujica: depth_ladder order", "side", side)
				if opts.OnOrder != nil {
					opts.OnOrder(price, side)
				}
			})
			b.Children(func() {
				ui.Show(func() bool { return size() > 0 }, func() {
					ui.Text(func() string { return data.StatisticFormat(size(), opts.SizeDecimals) }).
						Style(s.TextColor(col), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
				})
			})
		}
		cell(SideBuy, func() float64 { return index.Get().bids[t] })
		mid := ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(d.Unit()),
			s.Background(func() s.Color {
				if current() {
					return k.Selection
				}
				return k.Background
			}))
		mid.Label(func() string {
			if current() {
				return core.Msg("depth_ladder.last") + " " + text
			}
			return ""
		})
		mid.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if ui.Untrack(current) {
				internal.Frame(p, r, 2, 4, k.AccentText)
			}
		})
		ui.Effect(func() {
			current()
			mid.Repaint()
		})
		mid.Children(func() {
			ui.Show(current, func() {
				ui.Box().Style(s.Size(8, 8)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.AccentText)
				})
			})
			ui.Text(text).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.FontWeight(func() s.Weight {
				if current() {
					return 700
				}
				return 400
			}))
		})
		cell(SideSell, func() float64 { return index.Get().asks[t] })
	})
}
