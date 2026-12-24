package finance

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// QuickTradeButtonsOptions configure QuickTradeButtons. Symbol is required.
type QuickTradeButtonsOptions struct {
	Symbol string
	// Presets are the quantities offered; nil means 1, 10, 100.
	Presets []float64
	// Decimals of the quantities shown.
	Decimals int
	// Confirm asks before sending, by the button pressed.
	Confirm bool
}

// QuickTradeButtons trade quantity at market with one press.
func QuickTradeButtons(quantity *ui.Signal[float64], onTrade func(side OrderSide, quantity float64), opts QuickTradeButtonsOptions) ui.Element {
	if opts.Symbol == "" {
		panic("mujica: QuickTradeButtons needs a Symbol")
	}
	if opts.Decimals < 0 {
		panic("mujica: QuickTradeButtons with negative Decimals")
	}
	if quantity == nil {
		panic("mujica: QuickTradeButtons requires non-nil quantity")
	}
	if onTrade == nil {
		panic("mujica: QuickTradeButtons requires non-nil onTrade")
	}
	presets := opts.Presets
	if presets == nil {
		presets = []float64{1, 10, 100}
	}
	id := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	ui.Watch(quantity.Get, func(q, _ float64) {
		if q == 0 {
			quantity.Set(presets[0])
		}
	})
	checked := ui.NewMemo(func() float64 {
		q := quantity.Get()
		if q == 0 {
			q = presets[0]
		}
		if !slices.Contains(presets, q) {
			panic(fmt.Sprintf("mujica: QuickTradeButtons quantity %v is not one of Presets", q))
		}
		return q
	})
	at := ui.NewSignal(id(checked.Peek()))
	ui.Watch(checked.Get, func(q, _ float64) { at.Set(id(q)) })
	u := core.Density().Unit()
	qty := func() string { return data.StatisticFormat(checked.Get(), opts.Decimals) }
	root := ui.Column().Style(s.Gap(u * 2)).Role(ui.RoleGroup).Label(core.Msg("quick_trade_buttons.label"))
	trade := func(side OrderSide) {
		slog.Debug("mujica: quick_trade_buttons traded", "side", side)
		onTrade(side, checked.Peek())
	}
	return root.Children(func() {
		var segs []navigation.Segment
		for _, p := range presets {
			segs = append(segs, navigation.Segment{ID: id(p), Label: data.StatisticFormat(p, opts.Decimals)})
		}
		seg := navigation.SegmentedControl(at, segs, navigation.SegmentedControlOptions{Equal: true, Label: core.Msg("quick_trade_buttons.quantity")})
		seg.OnChange(func() {
			for _, p := range presets {
				if id(p) == at.Peek() && p != quantity.Peek() {
					quantity.Set(p)
					root.SetChanged()
				}
			}
		})
		ui.Row().Style(s.Gap(u * 2)).Children(func() {
			for _, side := range []OrderSide{SideBuy, SideSell} {
				label := func() string {
					return fmt.Sprintf(core.Msg(fmt.Sprintf("quick_trade_buttons.side%d", side)), qty())
				}
				open := ui.NewSignal(false)
				title := core.Msg(fmt.Sprintf("quick_trade_buttons.confirm%d", side))
				market := core.Msg("quick_trade_buttons.market")
				confirm := core.Msg(fmt.Sprintf("order_entry.side%d", side))
				b := quickTradeButton(label, side, func() {
					if opts.Confirm {
						open.Set(true)
					} else {
						trade(side)
					}
				})
				overlay.Popconfirm(b, open, overlay.PopconfirmOptions{
					Title:        func() string { return fmt.Sprintf(title, qty(), opts.Symbol) },
					Description:  func() string { return market },
					ConfirmLabel: func() string { return confirm },
					Danger:       true,
					OnAction:     func(string) { trade(side) },
				})
			}
		})
	})
}

// quickTradeButton is a large button tinted by its side.
func quickTradeButton(label func() string, side OrderSide, onClick func()) ui.Element {
	d := core.Density()
	col := core.TrendColor(side.sign())
	return ui.ButtonBase().Style(s.Grow(1), s.Basis(0), s.MinHeight(d.ControlHeight()+d.Unit()*2), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth*1.5), s.BorderColor(col), s.TextColor(col), s.Background(col.Alpha(0.1)),
		s.Hover(s.Background(col.Alpha(0.18))), s.Pressed(s.Background(col.Alpha(0.28)))).Label(label).OnClick(onClick).Children(func() {
		ui.Icon(core.TrendIcon(side.sign())).Style(s.Size(16, 16))
		ui.Text(label).Style(s.FontWeight(700), s.SingleLine(true))
	})
}
