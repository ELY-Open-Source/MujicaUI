package core

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// Trend picks the rise color: green, or red (China).
type Trend int

// UseTrend makes view with the window's rise and fall colors: call it once per window, around everything that shows a trend, inside Use. trend is followed: another one makes view anew.
func UseTrend(trend func() Trend, view func()) {
	if trend == nil {
		panic("mujica: UseTrend requires non-nil trend")
	}
	if view == nil {
		panic("mujica: UseTrend requires non-nil view")
	}
	c, in := ui.Current(), *current()
	ui.DynamicOn(func() Trend {
		t := trend()
		if t != GreenUp && t != RedUp {
			panic(fmt.Sprintf("mujica: UseTrend invalid Trend %d (0 or 1)", t))
		}
		return t
	}, func(t Trend) {
		w := in
		w.trend = t
		w.enter(c)
		view()
	})
}

// TrendColor colors a rise (sign > 0), fall or flat. It follows the theme at paint, as Tokens do.
func TrendColor(sign int) style.Color {
	k := Tokens()
	up, down := k.Success, k.Danger
	if current().trend == RedUp {
		up, down = k.Danger, k.Success
	}
	switch {
	case sign > 0:
		return up
	case sign < 0:
		return down
	}
	return k.TextMuted
}

// TrendIcon is the arrow that says the direction without color.
func TrendIcon(sign int) *ui.SVG {
	switch {
	case sign > 0:
		return icons.Must("arrow-up")
	case sign < 0:
		return icons.Must("arrow-down")
	}
	return icons.Must("minus")
}

// TrendWord names the direction for assistive technology.
func TrendWord(sign int) string {
	switch {
	case sign > 0:
		return Msg("price_text.up")
	case sign < 0:
		return Msg("price_text.down")
	}
	return Msg("price_text.flat")
}

func TrendSign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// PriceDecimals resolves a Decimals option: zero means 2, negative panics.
func PriceDecimals(name string, d int) int {
	if d < 0 {
		panic("mujica: " + name + " with negative Decimals")
	}
	if d == 0 {
		return 2
	}
	return d
}

// PriceUngrouped writes v with dec decimals and no separators.
func PriceUngrouped(v float64, dec int) string {
	if dec < 0 {
		panic(fmt.Sprintf("mujica: PriceUngrouped invalid decimals %d (>=0)", dec))
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', dec, 64)
	if v < 0 && s != strconv.FormatFloat(0, 'f', dec, 64) {
		return "−" + s
	}
	return s
}

const (
	GreenUp Trend = iota
	RedUp
)
