package feedback

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MeterOptions configure a Meter.
type MeterOptions struct {
	// Min and Max bound the value; both zero mean 0 to 1.
	Min, Max float64
	// Levels are the High and Critical thresholds; Critical below Warning flags low values.
	Levels    *ui.MeterLevels
	Label     string
	ShowValue bool
	// Width is the bar width; zero fills.
	Width float32
}

// meterLevel is 0 normal, 1 warning, 2 critical.
func meterLevel(v float64, l *ui.MeterLevels) int {
	if l == nil || l.Warning == l.Critical {
		return 0
	}
	low := l.Critical < l.Warning
	switch {
	case !low && v >= l.Critical, low && v <= l.Critical:
		return 2
	case !low && v >= l.Warning, low && v <= l.Warning:
		return 1
	}
	return 0
}

// Meter shows a level within a range with threshold ticks and a level word, not color alone.
func Meter[V ui.FloatValue](value V, opts MeterOptions) ui.Element {
	lo, hi := opts.Min, opts.Max
	if lo == 0 && hi == 0 {
		hi = 1
	}
	if !finite(lo) || !finite(hi) || !(hi > lo) {
		panic(fmt.Sprintf("mujica: Meter range %v..%v is empty", lo, hi))
	}
	if core.IsNil(value) {
		panic("mujica: Meter requires non-nil value")
	}
	read := core.Num(value)
	at := ui.NewMemo(func() float64 {
		v := read()
		if math.IsNaN(v) || v < lo || v > hi {
			panic(fmt.Sprintf("mujica: Meter value %v outside %v..%v", v, lo, hi))
		}
		return v
	})
	if l := opts.Levels; l != nil && !(l.Warning >= lo && l.Warning <= hi && l.Critical >= lo && l.Critical <= hi) {
		panic(fmt.Sprintf("mujica: Meter levels %+v outside %v..%v", *l, lo, hi))
	}
	if !(opts.Width >= 0) || math.IsInf(float64(opts.Width), 1) {
		panic(fmt.Sprintf("mujica: Meter Width %v invalid", opts.Width))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	level := ui.NewMemo(func() int { return meterLevel(at.Get(), opts.Levels) })
	var normal, critical, low, warning string
	if opts.Levels != nil {
		normal, critical = core.Msg("meter.normal"), core.Msg("meter.critical")
		low, warning = core.Msg("meter.low_warning"), core.Msg("meter.warning")
	}
	word := func() string {
		l := opts.Levels
		if l == nil {
			return ""
		}
		switch n := level.Get(); {
		case n == 2:
			return critical
		case n == 1 && l.Critical < l.Warning:
			return low
		case n == 1:
			return warning
		}
		return normal
	}
	caption := func() string {
		w := word()
		if !opts.ShowValue {
			return w
		}
		text := strconv.FormatFloat(at.Get(), 'f', -1, 64) + " / " + strconv.FormatFloat(hi, 'f', -1, 64)
		if w != "" {
			text += " · " + w
		}
		return text
	}
	name := func() string {
		if w := word(); w != "" {
			return opts.Label + " (" + w + ")"
		}
		return opts.Label
	}
	frac := func(v float64) float32 { return float32((v - lo) / (hi - lo)) }
	width := s.Width(s.Fill)
	if opts.Width > 0 {
		width = s.Width(s.Length(opts.Width))
	}
	return ui.Column().Style(s.Gap(u*1.5), width).Children(func() {
		ui.Show(func() bool { return opts.Label != "" || caption() != "" }, func() {
			ui.Row().Style(s.Gap(u * 2)).Children(func() {
				ui.Text(opts.Label).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1))
				ui.Text(caption).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
			})
		})
		bar := ui.Meter(at.Get, lo, hi, opts.Levels).Label(name).
			Style(s.Width(s.Fill), s.Height(s.Length(u*2)), s.Radius(theme.ControlRadius), s.Background(k.Border))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			tone := []s.Color{k.Success, k.Warning, k.Danger}[level.Peek()]
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * frac(at.Peek()), H: r.H}, tone, theme.ControlRadius)
		})
		ui.Effect(func() {
			at.Get()
			bar.Repaint()
		})
		if l := opts.Levels; l != nil {
			// Ticks at the thresholds, over the fill.
			bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
				for _, v := range []float64{l.Warning, l.Critical} {
					x := float32(math.Round(float64(r.X + r.W*frac(v))))
					p.Fill(ui.Rect{X: x - 1, Y: r.Y, W: 2, H: r.H}, k.Text.Alpha(0.6), 0)
				}
			})
		}
	})
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
