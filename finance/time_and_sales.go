package finance

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TradePrint is one executed trade on the tape.
type TradePrint struct {
	// ID identifies the trade; required and unique.
	ID    string
	Time  time.Time
	Price float64
	Size  float64
	Side  OrderSide
}

// TimeAndSalesOptions configure a TimeAndSales.
type TimeAndSalesOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// LargeSize marks trades at or above it; zero marks none.
	LargeSize float64
	// Height of the list in DIPs; zero means 320.
	Height float32
	Status func() data.DataStatus
	Error  func() string
}

// TimeAndSales lists trades newest on top; paused holds the view.
func TimeAndSales[V ui.ListValue[TradePrint]](paused *ui.Signal[bool], trades V, opts TimeAndSalesOptions) ui.Element {
	if paused == nil {
		panic("mujica: TimeAndSales requires non-nil paused")
	}
	dec := core.PriceDecimals("TimeAndSales", opts.Decimals)
	if opts.SizeDecimals < 0 || opts.LargeSize < 0 || opts.Height < 0 {
		panic("mujica: TimeAndSales SizeDecimals, LargeSize and Height cannot be negative")
	}
	height := opts.Height
	if height == 0 {
		height = 320
	}
	if core.IsNil(trades) {
		panic("mujica: TimeAndSales requires non-nil trades")
	}
	read := core.List[TradePrint](trades)
	frozen := 0
	view := ui.NewMemoFunc(func() []TradePrint {
		all := read()
		if !paused.Get() {
			frozen = len(all)
		}
		frozen = min(frozen, len(all))
		out := slices.Clone(all[:frozen])
		slices.Reverse(out)
		core.Unique(out, func(t TradePrint) string { return t.ID }, "mujica: TimeAndSales")
		return out
	}, nil)
	view.Peek()
	k, d := core.Tokens(), core.Density()
	pause, resume, resumeN := core.Msg("time_and_sales.pause"), core.Msg("time_and_sales.resume"), core.Msg("time_and_sales.resume_count")
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.Height(height))
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(core.Msg("time_and_sales.title")).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.Grow(1))
			label := func() string {
				shown := len(view.Get())
				switch waiting := len(read()) - shown; {
				case !paused.Get():
					return pause
				case waiting > 0:
					return fmt.Sprintf(resumeN, waiting)
				}
				return resume
			}
			input.Button(label, func() {
				view.Peek()
				paused.Set(!paused.Peek())
				slog.Debug("mujica: time_and_sales follow", "paused", paused.Peek())
				root.SetChanged()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		})
		ui.Row().Style(s.Padding(0, d.Unit()*4), s.Gap(d.Unit()*2)).Children(func() {
			for i, key := range []string{"time_and_sales.time", "time_and_sales.price", "time_and_sales.size"} {
				t := ui.Text(core.Msg(key)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Grow(1), s.Basis(0))
				if i > 0 {
					t.Style(s.TextAlign(s.End))
				}
			}
			ui.Box().Style(s.Width(16))
		})
		empty := core.Msg("time_and_sales.empty")
		sides := map[OrderSide]string{SideBuy: core.Msg("order_book.side1"), SideSell: core.Msg("order_book.side2")}
		large := core.Msg("time_and_sales.large")
		label := func(t TradePrint) string {
			text := fmt.Sprintf("%s %s %s %s", t.Time.Format("15:04:05"), sides[t.Side],
				data.StatisticFormat(t.Price, dec), data.StatisticFormat(t.Size, opts.SizeDecimals))
			if timeAndSalesLarge(t, opts) {
				text += ", " + large
			}
			return text
		}
		ui.Column().Style(s.MinHeight(0), s.Grow(1)).Children(func() {
			ui.Show(func() bool { return len(view.Get()) == 0 }, func() {
				data.DataPlaceholder(opts.Status, opts.Error, func() string { return empty }, "", nil)
			}, func() {
				timeAndSalesList(paused, view, label, func(t TradePrint) { timeAndSalesRow(t, dec, opts) })
				timeAndSalesFooter(opts)
			})
		})
	})
}

// timeAndSalesList is the trades' list, brought to the top as the shown count changes unless paused.
func timeAndSalesList(paused *ui.Signal[bool], view *ui.Memo[[]TradePrint], label func(TradePrint) string, row func(TradePrint)) {
	k, d := core.Tokens(), core.Density()
	selected := ui.NewSignal("")
	l := ui.List(view, func(t TradePrint) string { return t.ID }, func(t TradePrint, r ui.ListRow) {
		ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit()*2)).Children(func() { row(t) })
			ui.Show(r.Selected, func() {
				ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.AccentText))
			})
		})
	}).Select(selected).RowLabel(label).SelectionColor(k.Selection)
	l.Style(s.Padding(d.Unit()), s.Grow(1), s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Radius(theme.ControlRadius))
	ui.Watch(func() int { return len(view.Get()) }, func(n, was int) {
		if n != was && !paused.Peek() {
			l.ScrollTo(0, s.Start)
		}
	})
}

// timeAndSalesFooter shows an appending or failed load below the trades.
func timeAndSalesFooter(opts TimeAndSalesOptions) {
	u := core.Density().Unit()
	status := opts.Status
	if status == nil {
		status = func() data.DataStatus { return data.DataReady }
	}
	row := s.Of(s.Padding(u*2, u*3), s.Gap(u*3), s.NoShrink(true))
	loading, retry := core.Msg("list.loadingMore"), core.Msg("list.retry")
	ui.DynamicOn(status, func(st data.DataStatus) {
		switch st {
		case data.DataLoadingMore:
			ui.Row().Style(row).Children(func() {
				core.Spinner(core.SpinnerOptions{Label: func() string { return loading }, ShowLabel: true})
			})
		case data.DataFailed:
			ui.Row().Style(row).Children(func() {
				ui.Row().Style(s.Grow(1), s.Gap(u*2), s.TextColor(core.Tokens().Danger)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16), s.NoShrink(true))
					ui.Text(func() string {
						if opts.Error == nil {
							return data.DataError("")
						}
						return data.DataError(opts.Error())
					}).Role(ui.RoleStatus)
				})
				input.Button(retry, func() {}, input.ButtonOptions{
					Variant: func() input.ButtonVariant { return input.Ghost },
					Icon:    func() *ui.SVG { return icons.Must("refresh-cw") },
				})
			})
		}
	})
}

func timeAndSalesLarge(t TradePrint, opts TimeAndSalesOptions) bool {
	return opts.LargeSize > 0 && t.Size >= opts.LargeSize
}

// timeAndSalesRow is one trade with its side and large mark.
func timeAndSalesRow(t TradePrint, dec int, opts TimeAndSalesOptions) {
	k := core.Tokens()
	large := timeAndSalesLarge(t, opts)
	sign := t.Side.sign()
	ui.Text(t.Time.Format("15:04:05")).Style(s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.Grow(1), s.Basis(0), s.SingleLine(true))
	ui.Row().Style(s.Gap(2), s.Justify(s.End), s.Align(s.Center), s.Grow(1), s.Basis(0), s.TextColor(core.TrendColor(sign))).Children(func() {
		ui.Icon(core.TrendIcon(sign)).Style(s.Size(12, 12))
		ui.Text(data.StatisticFormat(t.Price, dec)).Style(s.FontFeatures("tnum"), s.SingleLine(true))
	})
	size := ui.Text(data.StatisticFormat(t.Size, opts.SizeDecimals)).Style(s.FontFeatures("tnum"), s.TextAlign(s.End), s.Grow(1), s.Basis(0), s.SingleLine(true))
	mark := ui.Box().Style(s.Size(16, 16), s.NoShrink(true))
	if large {
		size.Style(s.FontWeight(700))
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, 10), k.AccentText)
		})
	}
}
