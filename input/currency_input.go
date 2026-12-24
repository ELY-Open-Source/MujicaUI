package input

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// CurrencyInputOptions configure a CurrencyInput. All but Error is read once.
type CurrencyInputOptions struct {
	// Symbol goes before the amount, as "$" or "¥"; empty shows none.
	Symbol string
	// Decimals is the minor unit digits; zero is 2. NoFraction makes it 0, as for JPY.
	Decimals   int
	NoFraction bool
	// Label names the field for assistive technology.
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
}

// currencyInputDigits resolves the decimals of opts.
func currencyInputDigits(opts CurrencyInputOptions) int {
	switch {
	case opts.Decimals < 0 || opts.Decimals > 6:
		panic(fmt.Sprintf("mujica: CurrencyInput Decimals %d outside 0..6", opts.Decimals))
	case opts.NoFraction && opts.Decimals != 0:
		panic("mujica: CurrencyInput NoFraction with Decimals")
	case opts.NoFraction:
		return 0
	case opts.Decimals == 0:
		return 2
	}
	return opts.Decimals
}

// CurrencyFormat writes minor units as an amount with thousands separators.
func CurrencyFormat(minor int64, decimals int, group bool) string {
	neg := minor < 0
	u := uint64(minor)
	if neg {
		u = -u
	}
	p := uint64(math.Pow10(decimals))
	whole := strconv.FormatUint(u/p, 10)
	if group {
		var b strings.Builder
		for i, r := range whole {
			if i > 0 && (len(whole)-i)%3 == 0 {
				b.WriteByte(',')
			}
			b.WriteRune(r)
		}
		whole = b.String()
	}
	s := whole
	if decimals > 0 {
		s += "." + fmt.Sprintf("%0*d", decimals, u%p)
	}
	if neg {
		s = "-" + s
	}
	return s
}

// currencyInputParse reads an amount into minor units; reason is a message key when it fails.
func currencyInputParse(text string, decimals int) (minor int64, reason string) {
	t := strings.NewReplacer(",", "", " ", "", " ", "").Replace(strings.TrimSpace(text))
	neg := strings.HasPrefix(t, "-")
	t = strings.TrimPrefix(t, "-")
	whole, frac, dot := strings.Cut(t, ".")
	if whole == "" && frac == "" || strings.Trim(whole+frac, "0123456789") != "" || dot && strings.Contains(frac, ".") {
		return 0, "currency_input.invalid"
	}
	if len(frac) > decimals {
		return 0, "currency_input.precision"
	}
	frac += strings.Repeat("0", decimals-len(frac))
	v, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		return 0, "currency_input.invalid"
	}
	if neg {
		v = -v
	}
	return v, ""
}

// CurrencyInput edits value, an amount in minor units (cents); it groups thousands while not focused. in is the text field inside root.
func CurrencyInput(value *ui.Signal[int64], opts CurrencyInputOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: CurrencyInput needs a value")
	}
	dec, k := currencyInputDigits(opts), core.Tokens()
	text, bad := ui.NewSignal(CurrencyFormat(value.Peek(), dec, true)), ui.NewSignal("")
	focused := false
	// Grouped while resting; plain digits once focused, for editing.
	show := func() {
		text.Set(CurrencyFormat(value.Peek(), dec, !focused))
		bad.Set("")
	}
	// typed is the value the text already stands for, so that typing is not reformatted.
	typed := value.Peek()
	follow := func(v int64) {
		if v != typed {
			typed = v
			show()
		}
	}
	ui.Watch(value.Get, func(v, _ int64) { follow(v) })
	caller := optional(opts.Error)
	problem := func() string {
		if text := caller(); text != "" {
			return text
		}
		return bad.Get()
	}
	return textInputFrame(textInputLook{err: problem}, func(root, _ ui.Element) ui.Element {
		if opts.Symbol != "" {
			ui.Text(opts.Symbol).Style(s.TextColor(k.TextMuted), s.SingleLine(true))
		}
		in := ui.TextInputBase(text).OnChange(func() {
			v, why := currencyInputParse(text.Peek(), dec)
			switch why {
			case "":
				bad.Set("")
			case "currency_input.precision":
				bad.Set(fmt.Sprintf(core.Msg(why), dec))
			default:
				bad.Set(core.Msg(why))
			}
			if why != "" || v == value.Peek() {
				return
			}
			typed = v
			value.Set(v)
			slog.Debug("mujica: currency_input change", "minor", v)
			root.SetChanged()
			// The caller may answer the edit with another value.
			follow(value.Peek())
		}).Label(opts.Label).Style(textInputRoom(16))
		return in.OnFocus(func(on bool) {
			focused = on
			if bad.Peek() == "" {
				show()
			}
		})
	})
}
