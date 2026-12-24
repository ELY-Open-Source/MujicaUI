package finance

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MarketBreadth counts the issues that rose, fell and stayed flat.
type MarketBreadth struct{ Advancing, Declining, Unchanged int }

// MarketOverviewOptions configure a MarketOverview.
type MarketOverviewOptions struct {
	Breadth  func() MarketBreadth
	AsOf     func() time.Time
	Decimals int
	// OnChoose runs with the ID of the index clicked.
	OnChoose func(id string)
}

// MarketOverview shows index cards over the market's breadth.
func MarketOverview[V ui.ListValue[IndexQuote]](indices V, opts MarketOverviewOptions) ui.Element {
	if core.IsNil(indices) {
		panic("mujica: MarketOverview requires non-nil indices")
	}
	read := core.List[IndexQuote](indices)
	id := func(q IndexQuote) string { return q.ID }
	list := ui.NewMemoFunc(func() []IndexQuote {
		all := read()
		core.Unique(all, id, "mujica: MarketOverview")
		return all
	}, nil)
	breadth := ui.NewMemo(func() MarketBreadth {
		var b MarketBreadth
		if opts.Breadth != nil {
			b = opts.Breadth()
		}
		if b.Advancing < 0 || b.Declining < 0 || b.Unchanged < 0 {
			panic("mujica: MarketOverview breadth counts must not be negative")
		}
		return b
	})
	ui.Effect(func() { list.Get(); breadth.Get() })
	asOf := func() time.Time {
		if opts.AsOf == nil {
			return time.Time{}
		}
		return opts.AsOf()
	}
	k := core.Tokens()
	u := core.Density().Unit()
	stamp := core.Msg("market_overview.as_of")
	return ui.Column().Style(s.Gap(u * 3)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(u*3)).Children(func() {
			ui.For(list, id, func(q IndexQuote) {
				key := q.ID
				ui.Column().Children(func() {
					now := func() IndexQuote {
						for _, it := range list.Get() {
							if it.ID == key {
								return it
							}
						}
						return q
					}
					IndexCard(now, IndexCardOptions{Decimals: opts.Decimals, OnClick: func() {
						slog.Debug("mujica: market_overview choose", "index", now().Name)
						if opts.OnChoose != nil {
							opts.OnChoose(key)
						}
					}})
				})
			})
		})
		ui.Show(func() bool { b := breadth.Get(); return b.Advancing+b.Declining+b.Unchanged > 0 }, func() {
			marketBreadthBar(breadth)
		})
		ui.Show(func() bool { return !asOf().IsZero() }, func() {
			ui.Text(func() string { return fmt.Sprintf(stamp, asOf().Format("2006-01-02 15:04")) }).
				Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		})
	})
}

func marketBreadthBar(breadth *ui.Memo[MarketBreadth]) {
	k := core.Tokens()
	u := core.Density().Unit()
	up, down := core.TrendColor(1), core.TrendColor(-1)
	format := core.Msg("market_overview.breadth")
	label := func() string {
		b := breadth.Get()
		return fmt.Sprintf(format, b.Advancing, b.Declining, b.Unchanged)
	}
	ui.Column().Style(s.Gap(u), s.MaxWidth(640), s.Width(s.Fill)).Role(ui.RoleMeter).Label(label).Children(func() {
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(10))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			b := breadth.Peek()
			total := b.Advancing + b.Declining + b.Unchanged
			if total == 0 {
				return
			}
			x := r.X
			for _, part := range []struct {
				n   int
				col s.Color
			}{{b.Advancing, up}, {b.Unchanged, k.Border}, {b.Declining, down}} {
				w := r.W * float32(part.n) / float32(total)
				p.Fill(ui.Rect{X: x, Y: r.Y, W: max(w-1, 0), H: r.H}, part.col, 1)
				x += w
			}
		})
		ui.Effect(func() {
			breadth.Get()
			bar.Repaint()
		})
		ui.Row().Style(s.Gap(u * 4)).Children(func() {
			for _, part := range []struct {
				n    func(MarketBreadth) int
				sign int
				key  string
			}{{func(b MarketBreadth) int { return b.Advancing }, 1, "market_overview.up"},
				{func(b MarketBreadth) int { return b.Unchanged }, 0, "market_overview.flat"},
				{func(b MarketBreadth) int { return b.Declining }, -1, "market_overview.down"}} {
				word := core.Msg(part.key)
				ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(core.TrendColor(part.sign))).Children(func() {
					ui.Icon(core.TrendIcon(part.sign)).Style(s.Size(12, 12))
					ui.Text(func() string { return fmt.Sprintf(word, part.n(breadth.Get())) }).
						Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"))
				})
			}
		})
	})
}
