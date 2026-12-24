package finance

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SentimentGaugeOptions configure a SentimentGauge.
type SentimentGaugeOptions struct {
	// Label names the index, such as "Fear & Greed".
	Label string
	// Size is the dial width; zero is 240 DIPs.
	Size float32
	// Status, Error and Empty follow the caller's loading.
	Status  func() data.DataStatus
	Error   func() string
	Empty   func() bool
	OnRetry func()
}

var sentimentBands = [5]string{"sentiment_gauge.extreme_fear", "sentiment_gauge.fear", "sentiment_gauge.neutral",
	"sentiment_gauge.greed", "sentiment_gauge.extreme_greed"}

func sentimentBand(v float64) int { return min(4, int(v/20)) }

// SentimentGauge shows value, 0 to 100, on a dial of fear and greed.
func SentimentGauge[V ui.FloatValue](value V, opts SentimentGaugeOptions) ui.Element {
	if core.IsNil(value) {
		panic("mujica: SentimentGauge requires non-nil value")
	}
	read := core.Num(value)
	at := ui.NewMemo(func() float64 {
		v := read()
		if math.IsNaN(v) || v < 0 || v > 100 {
			panic("mujica: SentimentGauge value must be in 0..100")
		}
		return v
	})
	at.Peek()
	if math.IsNaN(float64(opts.Size)) || math.IsInf(float64(opts.Size), 0) || opts.Size != 0 && opts.Size < 48 {
		panic("mujica: SentimentGauge Size is negative")
	}
	w := opts.Size
	if w == 0 {
		w = 240
	}
	status := func() data.DataStatus {
		if opts.Status == nil {
			return data.DataReady
		}
		return opts.Status()
	}
	empty := func() bool { return opts.Empty != nil && opts.Empty() }
	errText := func() string {
		if opts.Error == nil {
			return ""
		}
		return opts.Error()
	}
	k, u := core.Tokens(), core.Density().Unit()
	dialHeight := max(w/2+8, u*30)
	var words [5]string
	for i, key := range sentimentBands {
		words[i] = core.Msg(key)
	}
	word := func() string { return words[sentimentBand(at.Get())] }
	loading, noData, failed := core.Msg("list.loading"), core.Msg("chart.empty"), core.Msg("list.failed")
	label := func() string {
		text := fmt.Sprintf("%.0f, %s", at.Get(), word())
		switch st := status(); {
		case st == data.DataLoading || st == data.DataLoadingMore || st == data.DataUnloaded:
			text = loading
		case st == data.DataFailed:
			if text = errText(); text == "" {
				text = failed
			}
		case empty():
			text = noData
		}
		if opts.Label != "" {
			text = opts.Label + ": " + text
		}
		return text
	}
	size := core.FontSize(theme.CaptionSize)
	root := ui.Column().Style(s.Gap(u), s.Align(s.Center), s.Radius(theme.ControlRadius)).Role(ui.RoleMeter).Label(label).Focusable()
	c := ui.Current()
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		root.OnShortcut(0, key, func() { c.Announce(ui.Untrack(label)) })
	}
	return root.Children(func() {
		if opts.Label != "" {
			ui.Text(opts.Label).Style(s.Font(theme.SerifFont), s.TextColor(k.TextMuted))
		}
		ui.Show(func() bool { return status() != data.DataReady || empty() }, func() {
			ui.Box().Style(s.Size(w, s.Px(dialHeight))).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					data.DataPlaceholder(status, errText, nil, noData, opts.OnRetry)
				})
			})
			ui.Box().Style(s.Height(core.FontSize(theme.H1Size)*theme.LineHeight + u + core.FontSize(theme.BodySize)*theme.LineHeight))
		}, func() {
			dial := ui.Box().Style(s.Size(w, s.Px(dialHeight)))
			dial.Draw(func(p *ui.Painter, r ui.Rect) {
				pal := internal.Palette(core.Resolved())
				cols := [5]s.Color{pal[0], pal[3], pal[5], pal[1], pal[2]}
				cx, cy := r.X+r.W/2, r.Y+r.W/2
				outer, inner := r.W/2-2, r.W/2-18
				for i := range 5 {
					a0 := -math.Pi/2 + float64(i)*math.Pi/5
					p.FillPath(internal.Sector(cx, cy, inner, outer, a0+0.012, a0+math.Pi/5-0.012), cols[i])
				}
				a := -math.Pi/2 + at.Peek()/100*math.Pi
				tx, ty := internal.Polar(cx, cy, inner-6, a)
				var needle ui.Path
				needle.MoveTo(financeSnap(p, cx), financeSnap(p, cy)).LineTo(financeSnap(p, tx), financeSnap(p, ty))
				p.StrokePath(&needle, 2.5, k.Text)
				p.FillPath(internal.Diamond(financeSnap(p, cx), financeSnap(p, cy), 10), k.Text)
				chart.ChartText(p, "0", r.X+2, cy+4, size, k.TextMuted, 0, 0)
				chart.ChartText(p, "100", r.X+r.W-2, cy+4, size, k.TextMuted, 1, 0)
			})
			ui.Effect(func() {
				at.Get()
				dial.Repaint()
			})
			ui.Text(func() string { return fmt.Sprintf("%.0f", at.Get()) }).Style(s.Font(theme.SerifFont),
				s.FontSize(core.FontSize(theme.H1Size)), s.TextColor(k.Text), s.FontFeatures("tnum"))
			ui.Text(word).Style(s.FontWeight(600), s.TextColor(k.Text))
		})
	})
}

// financeSnap rounds v to a quarter of a pixel.
func financeSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
