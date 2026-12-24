package chart

import (
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SparklineKind is how a Sparkline draws its values.
type SparklineKind int

const (
	SparklineLine SparklineKind = iota
	SparklineBar
	SparklineArea
)

// SparklineOptions configure a Sparkline; Frame.Height 0 means 28 DIPs.
type SparklineOptions struct {
	Frame ChartFrame
	// Kind follows; nil is SparklineLine.
	Kind func() SparklineKind
	// Width is the plot width; 0 means 96 DIPs.
	Width  float32
	Format func(v float64) string
}

// Sparkline is an inline chart of followed values without axes.
func Sparkline[V ui.ListValue[float64]](values V, opts SparklineOptions) ui.Element {
	w := opts.Width
	if w == 0 {
		w = 96
	}
	return sparkline(core.List[float64](values), opts, func() float32 { return w })
}

func sparkline(list func() []float64, opts SparklineOptions, width func() float32) ui.Element {
	const bad = "mujica: Sparkline needs a Label, sizes ≥ 0 and a known Kind"
	f := opts.Frame
	if f.Label == "" || f.Height < 0 || opts.Width < 0 {
		panic(bad)
	}
	if f.Height == 0 {
		f.Height = 28
	}
	u := core.Density().Unit()
	memo := &sparkMemo{}
	points := func() *sparkMemo {
		values := list()
		if id := ChartID(values); memo.id != id {
			*memo = sparkMemo{id: id, lo: math.Inf(1), hi: math.Inf(-1), last: -1}
			for i, v := range values {
				if math.IsInf(v, 0) {
					panic("mujica: Sparkline values must be finite or NaN")
				}
				if !math.IsNaN(v) {
					memo.lo, memo.hi, memo.last = min(memo.lo, v), max(memo.hi, v), i
				}
			}
		}
		return memo
	}
	kind := func() SparklineKind {
		if opts.Kind == nil {
			return SparklineLine
		}
		k := opts.Kind()
		if k < SparklineLine || k > SparklineArea {
			panic(bad)
		}
		return k
	}
	status := func() data.DataStatus {
		if f.Status == nil {
			return data.DataReady
		}
		return f.Status()
	}
	blank := func() bool {
		st := status()
		return points().last < 0 || st == data.DataLoading || st == data.DataFailed
	}
	root := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinWidth(0))
	return root.Children(func() {
		ui.Show(blank, func() {
			sparkBlank(f, status, width)
		}, func() {
			sparkPlot(f, opts.Format, list, points, kind, width)
		})
	})
}

// sparkBlank is the loading, failed or empty state in the plot's place.
func sparkBlank(f ChartFrame, status func() data.DataStatus, width func() float32) {
	k, u := core.Tokens(), core.Density().Unit()
	size := core.FontSize(theme.CaptionSize)
	loading, retry, none := core.Msg("list.loading"), core.Msg("list.retry"), core.Msg("chart.empty")
	ui.Row().Style(s.Height(f.Height), s.Width(func() s.Length { return s.Length(width()) }), s.Align(s.Center), s.Gap(u)).Children(func() {
		ui.DynamicOn(status, func(st data.DataStatus) {
			switch st {
			case data.DataLoading:
				core.Spinner(core.SpinnerOptions{Size: 14, Label: func() string { return loading }})
			case data.DataFailed:
				ui.Text(func() string {
					if f.Error == nil {
						return data.DataError("")
					}
					return data.DataError(f.Error())
				}).Style(s.FontSize(size), s.TextColor(k.Danger), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				core.IconAction(icons.Must("refresh-cw"), retry, func() {
					if f.OnRetry != nil {
						f.OnRetry()
					}
				})
			default:
				ui.Text(func() string {
					if f.Empty != nil {
						if text := f.Empty(); text != "" {
							return text
						}
					}
					return none
				}).Style(s.FontSize(size), s.TextColor(k.TextMuted), s.SingleLine(true))
			}
		})
	})
}

func sparkPlot(f ChartFrame, format func(float64) string, list func() []float64, memo func() *sparkMemo, kind func() SparklineKind, width func() float32) {
	c, k := ui.Current(), core.Tokens()
	focus := ui.NewSignal(-1)
	missing := core.Msg("chart.missing")
	say := func(v float64) string {
		if math.IsNaN(v) {
			return missing
		}
		return ChartValue(v, format)
	}
	pointer := ui.NewSignal(chartPointer{})
	plot := ui.Box().Style(s.Height(f.Height), s.Width(func() s.Length { return s.Length(width()) }), s.Shrink(0), s.Radius(theme.ControlRadius)).Focusable().Label(f.Label).Role(ui.RoleGroup)
	off := chartOff(plot)
	active := func() int {
		n, at, w := len(list()), pointer.Get(), width()
		switch {
		case at.over && !off():
			return max(0, min(n-1, int(math.Round(float64((at.x-3)/(w-6)*float32(max(n-1, 1)))))))
		case plot.Focused():
			return min(focus.Get(), n-1)
		}
		return -1
	}
	shown := func() int {
		if a := active(); a >= 0 {
			return a
		}
		return memo().last
	}
	plot.OnHover(func(in bool) {
		if !in {
			pointer.Set(chartPointer{})
		}
	}).OnPointerMove(func(x, y float32) { pointer.Set(chartPointer{x, y, true}) })
	plot.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		n := len(list())
		at := min(focus.Peek(), n-1)
		to := at
		switch ev.Key {
		case ui.KeyLeft:
			to = max(at-1, 0)
		case ui.KeyRight:
			to = min(at+1, n-1)
		case ui.KeyHome:
			to = 0
		case ui.KeyEnd:
			to = n - 1
		case ui.KeyEscape:
			if at < 0 {
				return false
			}
			to = -1
		default:
			return false
		}
		if to != focus.Peek() {
			focus.Set(to)
			if to >= 0 {
				c.Announce(say(list()[to]))
			}
			slog.Debug("mujica: sparkline focus", "label", f.Label, "mark", to)
		}
		return true
	})
	// Draw peeks what the effect read last.
	var now struct {
		values []float64
		memo   *sparkMemo
		kind   SparklineKind
		active int
		mark   s.Color
	}
	plot.Draw(func(p *ui.Painter, r ui.Rect) {
		sparkDraw(p, r, k, now.values, now.memo, now.kind, now.active, now.mark)
	})
	ui.Effect(func() {
		now.values, now.memo, now.kind, now.active = list(), memo(), kind(), active()
		now.mark = internal.Palette(core.Resolved())[0]
		plot.Repaint()
	})
	if on := f.OnPoint; on != nil {
		last := -1
		// A plot that goes away reads no mark.
		ui.OnCleanup(func() {
			if last >= 0 {
				on(-1)
			}
		})
		ui.Watch(active, func(i, _ int) {
			if i != last {
				last = i
				on(i)
			}
		})
	}
	ui.Text(func() string { return say(list()[shown()]) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Text), s.SingleLine(true)).Role(ui.RoleStatus)
}

func sparkDraw(p *ui.Painter, r ui.Rect, k theme.Tokens, values []float64, memo *sparkMemo, kind SparklineKind, active int, col s.Color) {
	lo, hi, last := memo.lo, memo.hi, memo.last
	if lo == hi {
		lo, hi = lo-1, hi+1
	}
	if kind == SparklineBar {
		lo, hi = min(lo, 0), max(hi, 0)
	}
	n := len(values)
	x := func(i int) float32 { return r.X + 3 + (r.W-6)*float32(i)/float32(max(n-1, 1)) }
	ys := internal.Linear{D0: lo, D1: hi, R0: float64(r.Y + r.H - 3), R1: float64(r.Y + 3)}
	if kind == SparklineBar {
		if memo.width != r.W || memo.indices == nil {
			memo.width = r.W
			memo.indices = internal.Columns(n, x, func(i int) float64 { return values[i] })
		}
		sparkBars(p, r, values, memo.indices, x, ys, last, active, k, col)
	} else {
		chartRuns(values, x, func(idx []int) {
			var line, fill ui.Path
			for j, i := range idx {
				px, py := chartSnap(p, x(i)), chartSnap(p, ys.Map(values[i]))
				if j == 0 {
					line.MoveTo(px, py)
					fill.MoveTo(px, py)
				} else {
					line.LineTo(px, py)
					fill.LineTo(px, py)
				}
			}
			if kind == SparklineArea {
				fill.LineTo(chartSnap(p, x(idx[len(idx)-1])), r.Y+r.H-3).LineTo(chartSnap(p, x(idx[0])), r.Y+r.H-3).Close()
				p.FillPath(&fill, col.Alpha(0.22))
			}
			p.StrokePath(&line, 1.5, col)
		})
	}
	// Diamond: last value. Ring: the value being read.
	p.FillPath(internal.Diamond(chartSnap(p, x(last)), chartSnap(p, ys.Map(values[last])), 7), k.Text)
	if active >= 0 && !math.IsNaN(values[active]) {
		var ring ui.Path
		ring.Circle(chartSnap(p, x(active)), chartSnap(p, ys.Map(values[active])), 4)
		p.StrokePath(&ring, 1.5, k.Text)
	}
}

type sparkMemo struct {
	id      string
	lo, hi  float64
	last    int
	width   float32
	indices []int
}

// sparkBars highlights the last and active bars.
func sparkBars(p *ui.Painter, r ui.Rect, values []float64, indices []int, x func(int) float32, l internal.Linear, last, active int, k theme.Tokens, mark s.Color) {
	n := len(values)
	bw := max((r.W-6)/float32(n)-1, 1)
	zero := l.Map(0)
	internal.Rule(p, r.X, r.X+r.W, zero, k.Border)
	for _, i := range indices {
		v := values[i]
		if math.IsNaN(v) {
			continue
		}
		col := k.TextMuted
		if i == last || i == active {
			col = mark
			if v < 0 {
				col = k.Danger
			}
		}
		b := l.Map(v)
		p.Fill(ui.Rect{X: x(i) - bw/2, Y: min(zero, b), W: bw, H: max(core.Abs32(zero-b), 1)}, col, 0)
	}
}
