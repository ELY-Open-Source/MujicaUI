package finance

import (
	"fmt"
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Currency is a code, its name and its decimals.
type Currency struct {
	Code, Name string
	Decimals   int
}

// CurrencyConverterOptions configure a CurrencyConverter.
type CurrencyConverterOptions struct {
	Rate func() float64
	// RateFrom and RateTo identify refreshed rates, including equal rates.
	RateFrom, RateTo func() string
	RateTime         func() time.Time
	// OnPairChange asks the caller for the new pair's rate.
	OnPairChange func(from, to string)
	// OnResult runs with the converted amount as it changes; NaN while there is no rate.
	OnResult func(result float64)
}

type currencyPair struct{ from, to string }

// CurrencyConverter converts amount from one currency to another.
func CurrencyConverter(amount *ui.Signal[float64], from, to *ui.Signal[string], currencies []Currency, opts CurrencyConverterOptions) ui.Element {
	switch {
	case amount == nil:
		panic("mujica: CurrencyConverter requires non-nil amount")
	case from == nil:
		panic("mujica: CurrencyConverter requires non-nil from")
	case to == nil:
		panic("mujica: CurrencyConverter requires non-nil to")
	case len(currencies) < 2:
		panic("mujica: CurrencyConverter needs a state and two currencies")
	}
	seen := map[string]bool{}
	for _, cur := range currencies {
		if cur.Code == "" || seen[cur.Code] || cur.Decimals < 0 || cur.Decimals > 12 {
			panic("mujica: currencies need unique codes and decimals in 0..12")
		}
		seen[cur.Code] = true
	}
	text := func(fn func() string) string {
		if fn == nil {
			return ""
		}
		return fn()
	}
	given := func() float64 {
		if opts.Rate == nil {
			return 0
		}
		r := opts.Rate()
		if r < 0 || math.IsNaN(r) || math.IsInf(r, 0) {
			panic("mujica: CurrencyConverter Rate must be finite and not negative")
		}
		return r
	}
	// bound is the pair the rate is for.
	bound := ui.NewSignal(currencyPair{})
	type quote struct {
		rate     float64
		from, to string
	}
	ui.Watch(func() quote {
		// Reading from keeps a binding when the rate and its names are fixed.
		from.Get()
		return quote{given(), text(opts.RateFrom), text(opts.RateTo)}
	}, func(q, _ quote) {
		if q.from != "" || q.to != "" {
			bound.Set(currencyPair{q.from, q.to})
			return
		}
		bound.Set(currencyPair{from.Peek(), to.Peek()})
	})
	held := ui.NewMemo(func() float64 {
		v := amount.Get()
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			panic("mujica: currency amount must be finite and nonnegative")
		}
		return v
	})
	source := ui.NewMemo(func() Currency { return currencyFind(currencies, from.Get()) })
	target := ui.NewMemo(func() Currency { return currencyFind(currencies, to.Get()) })
	ui.Effect(func() { held.Get(); source.Get(); target.Get() })
	rate := func() float64 {
		if (currencyPair{from.Get(), to.Get()}) != bound.Get() {
			return 0
		}
		return given()
	}
	result := func() float64 {
		r := rate()
		if r <= 0 {
			return math.NaN()
		}
		return input.NumberInputSpec{Decimals: target.Get().Decimals}.Round(held.Get() * r)
	}
	if opts.OnResult != nil {
		// NaN stays NaN: that is no change.
		ui.WatchFunc(result, func(v, _ float64) { opts.OnResult(v) }, func(a, b float64) bool { return a == b || a != a && b != b })
	}
	k := core.Tokens()
	u := core.Density().Unit()
	options := make([]input.SelectOption[string], len(currencies))
	for i, cur := range currencies {
		options[i] = input.SelectOption[string]{Value: cur.Code, Label: cur.Code + " · " + cur.Name}
	}
	root := ui.Column().Style(s.Gap(u*3), s.Padding(u*4), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Radius(theme.CardRadius))
	changed := func() {
		f, t := from.Peek(), to.Peek()
		slog.Debug("mujica: currency_converter pair", "from", f, "to", t)
		if opts.OnPairChange != nil {
			opts.OnPairChange(f, t)
		}
	}
	pick := func(value *ui.Signal[string], label string) {
		input.FormField(label, input.FormFieldOptions{}, func() ui.Element {
			sel := input.Select(value, options, input.SelectOptions{Label: label})
			sel.OnChange(func() {
				root.SetChanged()
				changed()
			})
			return sel
		})
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.End), s.Wrap(true)).Children(func() {
			amountLabel := core.Msg("currency_converter.amount")
			ui.DynamicOn(func() int { return source.Get().Decimals }, func(dec int) {
				input.FormField(amountLabel, input.FormFieldOptions{}, func() ui.Element {
					field, _ := input.NumberInput(amount, input.NumberInputOptions{Min: 0, Max: 1e15, Step: math.Pow(10, -float64(dec)),
						Precision: dec, Label: amountLabel})
					field.OnChange(func() { root.SetChanged() })
					return field.Style(s.Width(170))
				})
			})
			pick(from, core.Msg("currency_converter.from"))
			core.IconAction(icons.Must("arrow-up-down"), core.Msg("currency_converter.swap"), func() {
				f, t := from.Peek(), to.Peek()
				from.Set(t)
				to.Set(f)
				if f != t {
					root.SetChanged()
				}
				changed()
			}).Style(s.Rotate(90))
			pick(to, core.Msg("currency_converter.to"))
		})
		noRate := core.Msg("currency_converter.no_rate")
		ui.Show(func() bool { return rate() > 0 }, func() {
			sum := func() string {
				return data.StatisticFormat(held.Get(), source.Get().Decimals) + " " + source.Get().Code
			}
			converted := func() string {
				return data.StatisticFormat(result(), target.Get().Decimals) + " " + target.Get().Code
			}
			ui.Row().Style(s.Gap(u*2), s.Align(s.End)).Role(ui.RoleStatus).
				Label(func() string { return sum() + " = " + converted() }).Children(func() {
				ui.Text(func() string { return sum() + " =" }).Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
				ui.Text(converted).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.TextColor(k.Text), s.FontFeatures("tnum"))
			})
			format := core.Msg("currency_converter.rate")
			ui.Text(func() string {
				note := fmt.Sprintf(format, source.Get().Code, rate(), target.Get().Code)
				if opts.RateTime != nil {
					if at := opts.RateTime(); !at.IsZero() {
						note += " · " + at.Format("2006-01-02 15:04")
					}
				}
				return note
			}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		}, func() {
			ui.Text(noRate).Style(s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
		})
	})
}

// currencyFind returns the currency with code, panicking when absent.
func currencyFind(currencies []Currency, code string) Currency {
	for _, cur := range currencies {
		if cur.Decimals < 0 {
			panic("mujica: Currency Decimals is negative")
		}
		if cur.Code == code {
			return cur
		}
	}
	panic("mujica: CurrencyConverter currency " + code + " is not offered")
}
