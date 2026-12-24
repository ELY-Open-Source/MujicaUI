package feedback

import (
	"log/slog"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CountUpOptions configure a CountUp.
type CountUpOptions struct {
	// Duration of a change; zero means StateDuration.
	Duration time.Duration
	// Decimals shown; Format overrides it.
	Decimals int
	// Format writes the shown value; nil uses Decimals.
	Format func(v float64) string
}

// CountUp counts from the last value to the new one.
func CountUp[V ui.FloatValue](value V, opts CountUpOptions) ui.Element {
	const infinite = "mujica: CountUp value must be finite"
	if core.IsNil(value) {
		panic(infinite)
	}
	if opts.Duration < 0 || opts.Decimals < 0 {
		panic("mujica: CountUp Duration and Decimals must not be negative")
	}
	read := core.Num(value)
	target := ui.NewMemo(func() float64 {
		v := read()
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(infinite)
		}
		return v
	})
	d := opts.Duration
	if d == 0 {
		d = theme.StateDuration
	}
	format := opts.Format
	if format == nil {
		format = func(v float64) string { return strconv.FormatFloat(v, 'f', opts.Decimals, 64) }
	}
	c := ui.Current()
	from, to := ui.Untrack(target.Get), ui.Untrack(target.Get)
	var start time.Time
	shown := ui.NewSignal(format(to))
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	at := func() float64 {
		if c.Preferences().ReduceMotion || start.IsZero() {
			return to
		}
		p := min(1, float64(c.Now().Sub(start))/float64(d))
		eased := float64(ui.EaseOut(float32(p)))
		return from*(1-eased) + to*eased
	}
	var step func()
	step = func() {
		stop()
		v := at()
		shown.Set(format(v))
		if v != to {
			stop = c.After(time.Second/60, step)
		}
	}
	follow(value, target.Get, func(v, _ float64) {
		if v == to {
			return
		}
		was := at()
		slog.Debug("mujica: count up", "from", was, "to", v)
		from, to, start = was, v, c.Now()
		step()
	})
	row := ui.Row().Style(s.Shrink(0)).Label(func() string { return format(target.Get()) })
	return row.Children(func() {
		ui.Text(shown).Style(s.FontFeatures("tnum"), s.SingleLine(true))
	})
}
