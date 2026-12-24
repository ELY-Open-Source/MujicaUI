package media

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MicLevelMeterOptions configure a MicLevelMeter.
type MicLevelMeterOptions struct {
	// Hold keeps the peak mark this long; zero is 1.5s.
	Hold time.Duration
	// Label names the meter for assistive technology.
	Label string
}

const micSegments = 24

// MicLevelMeter shows level as segments, held peak and dB.
func MicLevelMeter[V ui.FloatValue](level V, opts MicLevelMeterOptions) ui.Element {
	const bad = "mujica: MicLevelMeter needs level in 0..1 and Hold >= 0"
	if opts.Hold < 0 {
		panic(bad)
	}
	need(level, "mujica: MicLevelMeter requires non-nil level")
	hold := opts.Hold
	if hold == 0 {
		hold = 1500 * time.Millisecond
	}
	num := core.Num(level)
	at := ui.NewMemo(func() float32 {
		v := float32(num())
		if v < 0 || v > 1 || math.IsNaN(float64(v)) {
			panic(bad)
		}
		return v
	})
	c, k := ui.Current(), core.Tokens()
	label := opts.Label
	if label == "" {
		label = core.Msg("mic_level_meter.label")
	}
	first := ui.Untrack(at.Get)
	peak, held, since, stop := ui.NewSignal(first), first, c.Now(), func() {}
	follow := func(v float32) {
		stop()
		now := c.Now()
		// The hold starts as the level leaves the peak.
		if v >= peak.Peek() || held >= peak.Peek() {
			since = now
		}
		held = v
		switch left := hold - now.Sub(since); {
		case v >= peak.Peek() || left <= 0:
			peak.Set(v)
		default:
			stop = c.After(left, func() { peak.Set(held) })
		}
	}
	ui.OnCleanup(func() { stop() })
	if !fixedKind(level) {
		ui.Watch(at.Get, func(v, _ float32) { follow(v) })
	}
	mark := core.Msg("mic_level_meter.peak")
	row := ui.Row().Role(ui.RoleMeter).Label(label).Description(func() string { return micDB(at.Get()) + ", " + mark + " " + micDB(peak.Get()) })
	row.Style(s.Gap(core.Density().Unit()*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize))
	return row.Children(func() {
		bar := ui.Box().Style(s.Height(12), s.MinWidth(120), s.Grow(1))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			gap := float32(2)
			w := (r.W - gap*(micSegments-1)) / micSegments
			lit := int(math.Round(float64(at.Peek() * micSegments)))
			top := int(math.Round(float64(peak.Peek()*micSegments))) - 1
			for i := range micSegments {
				x := r.X + float32(i)*(w+gap)
				seg := ui.Rect{X: x, Y: r.Y, W: w, H: r.H}
				col := micZone(k, i)
				switch {
				case i < lit:
					p.Fill(seg, col, 1)
				case i == top:
					p.Fill(seg, col, 1)
					p.Fill(ui.Rect{X: x + 1, Y: r.Y + 2, W: w - 2, H: r.H - 4}, k.Surface, 0)
				default:
					p.Border(seg, k.Border, 1, 1)
				}
			}
		})
		if !fixedKind(level) {
			ui.Effect(func() {
				at.Get()
				peak.Get()
				bar.Repaint()
			})
		}
		ui.Text(func() string { return micDB(at.Get()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"),
			s.TextColor(k.TextMuted), s.MinWidth(56), s.TextAlign(s.End), s.SingleLine(true))
	})
}

// micZone colors the safe, loud and clipping zones.
func micZone(k theme.Tokens, i int) s.Color {
	switch {
	case i >= micSegments*9/10:
		return k.Danger
	case i >= micSegments*7/10:
		return k.Warning
	}
	return k.Success
}

// micDB writes a full-scale level in decibels.
func micDB(v float32) string {
	if v <= 0 {
		return "-∞ dB"
	}
	// Adding 0 turns a rounded -0 into 0.
	return fmt.Sprintf("%.0f dB", math.Round(20*math.Log10(float64(v)))+0)
}
