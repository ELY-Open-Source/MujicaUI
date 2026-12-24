package finance

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TickerItem is one symbol on a TickerTape.
type TickerItem struct {
	// ID identifies the symbol on the tape; unique.
	ID            string
	Symbol        string
	Price         float64
	ChangePercent float64
}

// TickerTapeOptions configure a TickerTape.
type TickerTapeOptions struct {
	// Decimals of the prices; zero means 2.
	Decimals int
	// Speed is in DIPs a second; zero means 40.
	Speed float32
	// PerPage is items per reduced-motion page; zero means 4.
	PerPage int
	// Label names the tape; empty uses the built-in "Market ticker".
	Label string
}

func tickerTapeID(it TickerItem) string { return it.ID }

// TickerTape loops quotes, pausing on hover or focus.
func TickerTape[V ui.ListValue[TickerItem]](items V, opts TickerTapeOptions) ui.Element {
	if opts.Speed < 0 || opts.PerPage < 0 {
		panic("mujica: TickerTape Speed and PerPage cannot be negative")
	}
	dec := core.PriceDecimals("TickerTape", opts.Decimals)
	speed, per := opts.Speed, opts.PerPage
	if speed == 0 {
		speed = 40
	}
	if per == 0 {
		per = 4
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("ticker_tape.label")
	}
	if core.IsNil(items) {
		panic(fmt.Sprintf("mujica: TickerTape %q requires non-nil items", label))
	}
	read := core.List[TickerItem](items)
	all := ui.NewMemoFunc(func() []TickerItem {
		list := read()
		core.Unique(list, tickerTapeID, fmt.Sprintf("mujica: TickerTape %q", label))
		return list
	}, nil)
	all.Peek()
	k, d, c := core.Tokens(), core.Density(), ui.Current()
	root := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth, 0), s.BorderColor(k.Border)).Focusable().Role(ui.RoleGroup).Label(label)
	root.FocusRing(false)
	hovered, page := ui.NewSignal(false), ui.NewSignal(0)
	root.OnHover(func(in bool) { hovered.Set(in) })
	still := func() bool { return c.Preferences().ReduceMotion || len(all.Get()) == 0 }
	pages := func() int { return max(1, (len(all.Get())+per-1)/per) }
	at := func() int { return min(page.Get(), pages()-1) }
	turn := func(by int) {
		if !ui.Untrack(still) {
			return
		}
		n := ui.Untrack(pages)
		page.Set((ui.Untrack(at) + by + n) % n)
		slog.Debug("mujica: ticker_tape page", "page", page.Peek())
	}
	root.OnShortcut(0, ui.KeyRight, func() { turn(1) })
	root.OnShortcut(0, ui.KeyLeft, func() { turn(-1) })
	return root.Children(func() {
		ui.DynamicOn(still, func(paged bool) {
			if paged {
				tickerTapePages(all, per, dec, pages, at, turn)
				return
			}
			tickerTapeLoop(root, all, hovered, speed, dec)
		})
	})
}

// tickerTapeLoop scrolls two copies of the items.
func tickerTapeLoop(root ui.Element, all *ui.Memo[[]TickerItem], hovered *ui.Signal[bool], speed float32, dec int) {
	hint := core.Msg("ticker_tape.pause_hint")
	root.Description(hint)
	ui.OnCleanup(func() { root.Description("") })
	var strip ui.Element
	var run float64
	offset := ui.NewSignal[float32](0)
	loop := ui.OnFrame(func(f ui.Frame) bool {
		run += f.Delta.Seconds() * float64(speed)
		if w := float64(strip.Bounds().W / 2); w > 0 {
			run = math.Mod(run, w)
		}
		// Quarter steps keep the moving text on the renderer's grid.
		offset.Set(-float32(math.Round(run*4)) / 4)
		return true
	})
	ui.Watch(func() bool { return hovered.Get() || root.FocusWithin() }, func(paused, was bool) {
		if paused {
			loop.Stop()
		} else {
			loop.Start()
		}
		if paused != was {
			slog.Debug("mujica: ticker_tape paused", "paused", paused)
		}
	})
	ui.Box().Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Overflow(s.Clip)).Children(func() {
		strip = ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Left(offset))
		strip.Children(func() {
			// The second copy fills in as the first scrolls out.
			for n := range 2 {
				r := ui.Row().Style(s.Align(s.Center), s.NoShrink(true))
				if n == 1 {
					r.Role(ui.RoleNone)
				}
				r.Children(func() {
					ui.For(all, tickerTapeID, func(it TickerItem) { tickerTapeItem(it, dec) })
				})
			}
		})
	})
}

// tickerTapePages shows one page of items, for reduced motion.
func tickerTapePages(all *ui.Memo[[]TickerItem], per, dec int, pages, at func() int, turn func(by int)) {
	k := core.Tokens()
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip), s.Align(s.Center)).Children(func() {
		ui.For(func() []TickerItem {
			list, p := all.Get(), at()
			return list[min(len(list), p*per):min(len(list), (p+1)*per)]
		}, tickerTapeID, func(it TickerItem) { tickerTapeItem(it, dec) })
	})
	ui.Show(func() bool { return pages() > 1 }, func() {
		core.IconAction(icons.Must("chevron-left"), core.Msg("ticker_tape.previous"), func() { turn(-1) })
		ui.Text(func() string { return fmt.Sprintf("%d / %d", at()+1, pages()) }).Style(s.TextColor(k.TextMuted),
			s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"))
		core.IconAction(icons.Must("chevron-right"), core.Msg("ticker_tape.next"), func() { turn(1) })
	})
}

// tickerTapeItem is one symbol, price and change.
func tickerTapeItem(it TickerItem, dec int) {
	u := core.Density().Unit()
	sign := core.TrendSign(it.ChangePercent)
	ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center), s.Padding(0, u*4), s.NoShrink(true)).Children(func() {
		ui.Text(it.Symbol).Style(s.FontWeight(600), s.SingleLine(true))
		ui.Text(data.StatisticFormat(it.Price, dec)).Style(s.FontFeatures("tnum"), s.SingleLine(true))
		ui.Row().Style(s.Gap(u/2), s.Align(s.Center), s.TextColor(core.TrendColor(sign))).
			Label(core.TrendWord(sign) + " " + data.StatisticSigned(it.ChangePercent, 2) + "%").Children(func() {
			ui.Icon(core.TrendIcon(sign)).Style(s.Size(12, 12))
			ui.Text(data.StatisticSigned(it.ChangePercent, 2)+"%").Style(s.FontFeatures("tnum"), s.SingleLine(true))
		})
	})
}
