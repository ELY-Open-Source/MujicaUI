package finance

import (
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PnL is profit and loss: realized, unrealized and today's.
type PnL struct {
	Realized, Unrealized, Today float64
}

// PnLDisplayOptions configure a PnLDisplay.
type PnLDisplayOptions struct {
	// Decimals of the amounts; zero means 2.
	Decimals int
	// Currency prefixes each amount, as "$".
	Currency string
}

// PnLDisplay shows three profits signed; hidden masks them.
func PnLDisplay(pnl func() PnL, hidden *ui.Signal[bool], opts PnLDisplayOptions) ui.Element {
	dec := core.PriceDecimals("PnLDisplay", opts.Decimals)
	if pnl == nil {
		panic("mujica: PnLDisplay requires non-nil pnl")
	}
	if hidden == nil {
		panic("mujica: PnLDisplay requires non-nil hidden")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	up, flat, down := core.TrendColor(1), core.TrendColor(0), core.TrendColor(-1)
	words := [3]string{core.TrendWord(-1), core.TrendWord(0), core.TrendWord(1)}
	masked, hide, show := core.Msg("pnl_display.masked"), core.Msg("pnl_display.hide"), core.Msg("pnl_display.show")
	root := ui.Row().Style(s.Gap(u*6), s.Align(s.Start), s.Wrap(true)).Role(ui.RoleGroup).Label(core.Msg("pnl_display.label"))
	return root.Children(func() {
		for _, item := range []struct {
			key string
			v   func() float64
		}{
			{"pnl_display.realized", func() float64 { return pnl().Realized }},
			{"pnl_display.unrealized", func() float64 { return pnl().Unrealized }},
			{"pnl_display.today", func() float64 { return pnl().Today }},
		} {
			title := core.Msg(item.key)
			sign := func() int { return core.TrendSign(item.v()) }
			amount := func() string {
				if opts.Currency != "" {
					return pnlDisplaySign(sign()) + opts.Currency + data.StatisticFormat(math.Abs(item.v()), dec)
				}
				return data.StatisticSigned(item.v(), dec)
			}
			text := func() string {
				if hidden.Get() {
					return "••••"
				}
				return amount()
			}
			col := func() s.Color {
				switch n := sign(); {
				case hidden.Get():
					return k.TextMuted
				case n > 0:
					return up
				case n < 0:
					return down
				}
				return flat
			}
			spoken := func() string {
				if hidden.Get() {
					return title + ", " + masked
				}
				return title + ", " + words[sign()+1] + " " + amount()
			}
			ui.Column().Style(s.Gap(u)).Label(spoken).Role(ui.RoleText).Children(func() {
				ui.Text(title).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted)).Role(ui.RoleNone)
				ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(col)).Role(ui.RoleNone).Children(func() {
					ui.Show(func() bool { return !hidden.Get() }, func() {
						ui.Icon(func() *ui.SVG { return core.TrendIcon(sign()) }).Style(s.Size(s.Length(16), s.Length(16)))
					})
					ui.Text(text).Style(s.FontSize(core.FontSize(theme.H3Size)), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
				})
			})
		}
		off, on := icons.Must("eye-off"), icons.Must("eye")
		core.IconAction(func() *ui.SVG {
			if hidden.Get() {
				return on
			}
			return off
		}, func() string {
			if hidden.Get() {
				return show
			}
			return hide
		}, func() {
			hidden.Set(!hidden.Peek())
			slog.Debug("mujica: pnl_display mask", "hidden", hidden.Peek())
			root.SetChanged()
		})
	})
}

func pnlDisplaySign(sign int) string {
	switch {
	case sign > 0:
		return "+"
	case sign < 0:
		return "−"
	}
	return ""
}
