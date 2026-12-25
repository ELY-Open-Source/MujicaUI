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
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OptionQuote is one contract's market.
type OptionQuote struct {
	Bid, Ask, Last float64
}

// OptionStrike is a strike with its call and put.
type OptionStrike struct {
	Strike    float64
	Call, Put OptionQuote
}

type OptionSide int

const (
	OptionCall OptionSide = iota
	OptionPut
)

// OptionChainState is the expiry shown and the chosen contract.
type OptionChainState struct {
	Expiry string
	Strike float64
	Side   OptionSide
	Chosen bool
}

// OptionChainOptions configure an OptionChain.
type OptionChainOptions struct {
	// Spot follows; zero marks none.
	Spot     func() float64
	Decimals int
	// OnExpiry asks the caller for the strikes of the chosen expiry.
	OnExpiry func(expiry string)
	// OnSubmit runs on Enter or a double click on a contract.
	OnSubmit func()
}

var optionChainCols = [3]string{"option_chain.bid", "option_chain.ask", "option_chain.last"}

// OptionChain lists calls and puts by strike for the chosen expiry.
func OptionChain[E ui.ListValue[string], V ui.ListValue[OptionStrike]](state *ui.Signal[OptionChainState], expiries E, strikes V, opts OptionChainOptions) ui.Element {
	if state == nil {
		panic("mujica: OptionChain needs a state and an expiry")
	}
	readExpiries, readStrikes := core.List[string](expiries), core.List[OptionStrike](strikes)
	if fixed, ok := any(expiries).([]string); readExpiries == nil || ok && len(fixed) == 0 {
		panic("mujica: OptionChain needs a state and an expiry")
	}
	dec := core.PriceDecimals("OptionChain", opts.Decimals)
	spot := func() float64 {
		if opts.Spot == nil {
			return 0
		}
		v := opts.Spot()
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			panic("mujica: OptionChain price or side is invalid")
		}
		return v
	}
	all := ui.NewMemoFunc(func() []OptionStrike {
		var list []OptionStrike
		if readStrikes != nil {
			list = readStrikes()
		}
		optionChainCheck(list)
		return list
	}, nil)
	byStrike := ui.NewMemoFunc(func() map[float64]OptionStrike {
		m := map[float64]OptionStrike{}
		for _, o := range all.Get() {
			m[o.Strike] = o
		}
		return m
	}, nil)
	keys := ui.NewMemoFunc(func() []float64 {
		var out []float64
		for _, o := range all.Get() {
			out = append(out, o.Strike)
		}
		return out
	}, nil)
	atm := func() float64 {
		list, v := all.Get(), spot()
		if len(list) == 0 || v <= 0 {
			return -1
		}
		i, _ := slices.BinarySearchFunc(list, v, func(o OptionStrike, v float64) int { return cmp.Compare(o.Strike, v) })
		if i == len(list) || i > 0 && v-list[i-1].Strike < list[i].Strike-v {
			i--
		}
		return list[i].Strike
	}
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	selected := ui.NewSignal(-1.0)
	root := ui.Column().Style(s.Gap(u*2), s.Grow(1), s.MinHeight(0))
	choose := func(strike float64, side OptionSide) {
		next := state.Peek()
		next.Strike, next.Side, next.Chosen = strike, side, true
		if next != state.Peek() {
			state.Set(next)
			slog.Debug("mujica: option_chain choose", "strike", strike, "side", side)
			root.SetChanged()
		}
	}
	submit := func() {
		if state.Peek().Chosen && opts.OnSubmit != nil {
			opts.OnSubmit()
		}
	}
	type listed struct {
		st   OptionChainState
		list []string
	}
	ui.WatchFunc(func() listed { return listed{state.Get(), readExpiries()} }, func(now, _ listed) {
		st := now.st
		if st.Side < OptionCall || st.Side > OptionPut {
			panic("mujica: OptionChain price or side is invalid")
		}
		if len(now.list) == 0 {
			return
		}
		switch {
		case st.Expiry != "":
			if !slices.Contains(now.list, st.Expiry) {
				panic("mujica: OptionChain expiry is not listed")
			}
		// A NaN Strike makes an unchanged write wake this.
		case now.list[0] != "":
			st.Expiry = now.list[0]
			state.Set(st)
		}
	}, nil)
	ui.Watch(func() float64 {
		if st := state.Get(); st.Chosen {
			return st.Strike
		}
		return -1
	}, func(v, _ float64) { selected.Set(v) })
	expiry := ui.NewSignal(state.Peek().Expiry)
	ui.Watch(func() string { return state.Get().Expiry }, func(v, _ string) { expiry.Set(v) })
	spotText, empty := core.Msg("option_chain.spot"), core.Msg("option_chain.empty")
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			items := func() []input.SelectOption[string] {
				var out []input.SelectOption[string]
				for _, e := range readExpiries() {
					out = append(out, input.SelectOption[string]{Value: e, Label: e})
				}
				return out
			}
			input.Select(expiry, items, input.SelectOptions{Label: core.Msg("option_chain.expiry")}).OnChange(func() {
				next := state.Peek()
				next.Expiry = expiry.Peek()
				state.Set(next)
				root.SetChanged()
				if opts.OnExpiry != nil {
					opts.OnExpiry(next.Expiry)
				}
			})
			ui.Show(func() bool { return spot() > 0 }, func() {
				ui.Text(func() string { return fmt.Sprintf(spotText, data.StatisticFormat(spot(), dec)) }).Style(s.TextColor(k.TextMuted))
			})
		})
		optionChainHeader()
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			ui.Text(empty).Style(s.TextColor(k.TextMuted), s.Padding(u*3))
		}, func() {
			l := ui.List(keys.Get, func(v float64) float64 { return v }, func(strike float64, _ ui.ListRow) {
				optionChainRow(strike, func() OptionStrike { return byStrike.Get()[strike] }, state, spot, atm, dec, choose, submit)
			}).Select(selected).RowLabel(func(v float64) string { return data.StatisticFormat(v, dec) })
			l.Style(s.Grow(1), s.MinHeight(0), s.Padding(u), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius))
			// The keyboard keeps the side; arrows left and right change it.
			side := func(v OptionSide) func() {
				return func() {
					if st := state.Peek(); st.Chosen {
						choose(st.Strike, v)
						return
					}
					next := state.Peek()
					next.Side = v
					state.Set(next)
				}
			}
			l.OnShortcut(0, ui.KeyLeft, side(OptionCall))
			l.OnShortcut(0, ui.KeyRight, side(OptionPut))
			l.OnChange(func() { choose(selected.Peek(), state.Peek().Side) })
			l.OnActivate(func(float64) { submit() })
			ui.Watch(func() string { return fmt.Sprint(state.Get().Expiry, len(keys.Get())) }, func(string, string) {
				if i := slices.Index(keys.Peek(), ui.Untrack(atm)); i >= 0 {
					l.ScrollTo(i, s.Center)
				}
			})
		})
	})
}

func optionChainCheck(strikes []OptionStrike) {
	for i, o := range strikes {
		if i > 0 && o.Strike == strikes[i-1].Strike {
			panic("mujica: OptionChain strikes must be unique")
		}
		for _, v := range []float64{o.Strike, o.Call.Bid, o.Call.Ask, o.Call.Last, o.Put.Bid, o.Put.Ask, o.Put.Last} {
			if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				panic("mujica: OptionChain quotes must be finite and nonnegative")
			}
		}
	}
	if !slices.IsSortedFunc(strikes, func(a, b OptionStrike) int { return cmp.Compare(a.Strike, b.Strike) }) {
		panic("mujica: OptionChain strikes must ascend")
	}
}

func optionChainHeader() {
	t := core.Tokens()
	u := core.Density().Unit()
	caption := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(t.TextMuted))
	half := s.Of(s.Grow(1), s.Basis(s.Length(0)))
	ui.Row().Style(s.Padding(0, u*3)).Children(func() {
		ui.Text(core.Msg("option_chain.calls")).Style(caption, half, s.TextAlign(s.Center))
		ui.Box().Style(s.Width(s.Length(90)))
		ui.Text(core.Msg("option_chain.puts")).Style(caption, half, s.TextAlign(s.Center))
	})
	ui.Row().Style(s.Padding(0, u*3)).Children(func() {
		for side, title := range []string{"option_chain.calls", "option_chain.puts"} {
			if side == 1 {
				ui.Text(core.Msg("option_chain.strike")).Style(caption, s.Width(s.Length(90)), s.TextAlign(s.Center))
			}
			ui.Row().Style(half).Label(core.Msg(title)).Children(func() {
				for _, col := range optionChainCols {
					ui.Text(core.Msg(col)).Style(caption, half, s.TextAlign(s.End))
				}
			})
		}
	})
}

func optionChainRow(strike float64, row func() OptionStrike, state *ui.Signal[OptionChainState], spot, atm func() float64, dec int, choose func(float64, OptionSide), submit func()) {
	k := core.Tokens()
	d := core.Density()
	names := [2]string{core.Msg("option_chain.call_name"), core.Msg("option_chain.put_name")}
	inMoney := core.Msg("option_chain.itm")
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Align(s.Stretch)).Children(func() {
		for _, side := range []OptionSide{OptionCall, OptionPut} {
			if side == OptionPut {
				optionChainStrike(strike, dec, func() bool { return atm() == strike })
			}
			quote := func() OptionQuote {
				if side == OptionPut {
					return row().Put
				}
				return row().Call
			}
			itm := func() bool {
				v := spot()
				return v > 0 && (side == OptionCall && strike < v || side == OptionPut && strike > v)
			}
			chosen := func() bool {
				st := state.Get()
				return st.Chosen && st.Strike == strike && st.Side == side
			}
			half := ui.Row().Style(s.Grow(1), s.Basis(s.Length(0)), s.Align(s.Center), s.Radius(theme.ControlRadius),
				s.Background(func() s.Color {
					if itm() {
						return k.Selection
					}
					return s.Transparent
				})).
				Label(func() string {
					q := quote()
					text := fmt.Sprintf(names[side], data.StatisticFormat(strike, dec), data.StatisticFormat(q.Bid, dec), data.StatisticFormat(q.Ask, dec), data.StatisticFormat(q.Last, dec))
					if itm() {
						text += ", " + inMoney
					}
					return text
				})
			half.OnClick(func() { choose(strike, side) })
			half.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
					choose(strike, side)
					submit()
				}
			})
			ui.Effect(func() {
				itm()
				chosen()
				half.Repaint()
			})
			half.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if ui.Untrack(itm) {
					p.FillPath(internal.Diamond(r.X+5, r.Y+r.H/2, 6), k.AccentText)
				}
				if ui.Untrack(chosen) {
					internal.Frame(p, r, 1, 5, k.AccentText)
				}
			})
			half.Children(func() {
				for i := range 3 {
					ui.Text(func() string {
						q := quote()
						return data.StatisticFormat([3]float64{q.Bid, q.Ask, q.Last}[i], dec)
					}).Style(s.Grow(1), s.Basis(s.Length(0)), s.TextAlign(s.End), s.FontFeatures("tnum"), s.SingleLine(true))
				}
			})
		}
	})
}

func optionChainStrike(strike float64, dec int, atm func() bool) {
	k := core.Tokens()
	ui.Row().Style(s.Width(s.Length(90)), s.Gap(4), s.Justify(s.Center), s.Align(s.Center), s.Background(k.Background)).Children(func() {
		ui.Show(atm, func() {
			ui.Box().Style(s.Size(s.Length(8), s.Length(8))).Draw(func(p *ui.Painter, r ui.Rect) { p.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.AccentText) })
		})
		ui.Text(data.StatisticFormat(strike, dec)).Style(s.FontWeight(700), s.FontFeatures("tnum"))
	})
}
