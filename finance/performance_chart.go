package finance

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PerformanceChartOptions configure a PerformanceChart.
type PerformanceChartOptions struct {
	Frame chart.ChartFrame
	// Version follows and must change when values change in place.
	Version func() int
	// Times follows and dates each value; required, ascending.
	Times func() []time.Time
	// Benchmark follows and is compared against the portfolio; nil shows none.
	Benchmark           func() []float64
	Name, BenchmarkName string
}

type Drawdown struct {
	Peak, Trough int
	Percent      float64
}

func MaxDrawdown(values []float64) Drawdown {
	var dd Drawdown
	peak := 0
	for i, v := range values {
		if v > values[peak] {
			peak = i
		}
		if f := (v/values[peak] - 1) * 100; f < dd.Percent {
			dd = Drawdown{Peak: peak, Trough: i, Percent: f}
		}
	}
	return dd
}

// PerformanceChart draws cumulative returns and marks the largest drawdown.
func PerformanceChart[V ui.ListValue[float64]](values V, opts PerformanceChartOptions) ui.Element {
	ch := chart.NewChart(opts.Frame)
	readValues := core.List[float64](values)
	k := core.Tokens()
	size := core.FontSize(theme.CaptionSize)
	name := opts.Name
	if name == "" {
		name = core.Msg("performance_chart.portfolio")
	}
	bname := opts.BenchmarkName
	if bname == "" {
		bname = core.Msg("performance_chart.benchmark")
	}
	if opts.Benchmark != nil && name == bname {
		panic("mujica: PerformanceChart series names must differ")
	}
	down, dropText, rangeText := core.TrendColor(-1), core.Msg("performance_chart.drawdown"), core.Msg("performance_chart.drawdown_range")
	pct := func(v float64) string { return data.StatisticSigned(v, 2) + "%" }
	read := func() (values, benchmark []float64, times []time.Time, version int) {
		if readValues != nil {
			values = readValues()
		}
		if opts.Benchmark != nil {
			benchmark = opts.Benchmark()
		}
		if benchmark != nil && len(benchmark) != len(values) {
			panic("mujica: PerformanceChart Benchmark length differs")
		}
		if opts.Times != nil {
			times = opts.Times()
		}
		if len(times) != len(values) {
			panic("mujica: PerformanceChart Times length differs")
		}
		if opts.Version != nil {
			version = opts.Version()
		}
		return values, benchmark, times, version
	}
	drawdown := func(values []float64, version int) Drawdown {
		return chart.ChartMemo(ch, "dd", chart.ChartID(values)+fmt.Sprint(version), func() Drawdown { return MaxDrawdown(values) })
	}
	caption := func() string {
		values, _, times, version := read()
		dd := drawdown(values, version)
		if dd.Percent >= 0 || len(values) == 0 {
			return ""
		}
		return fmt.Sprintf(rangeText, pct(dd.Percent), times[dd.Peak].Format("2006-01-02"), times[dd.Trough].Format("2006-01-02"))
	}
	root := ch.Build(func() chart.ChartSpec {
		values, benchmark, times, version := read()
		series := chart.ChartMemo(ch, "returns", [4]string{chart.ChartID(values), chart.ChartID(benchmark), name + fmt.Sprint(version), bname}, func() []chart.ChartSeries {
			for _, vs := range [][]float64{values, benchmark} {
				for _, v := range vs {
					if !(v > 0) || math.IsInf(v, 0) {
						panic("mujica: PerformanceChart values must be positive")
					}
				}
			}
			out := []chart.ChartSeries{{Name: name, Values: performanceReturns(values)}}
			if benchmark != nil {
				out = append(out, chart.ChartSeries{Name: bname, Values: performanceReturns(benchmark)})
			}
			return out
		})
		n := len(values)
		ax := chart.ChartMemo(ch, "x", chart.ChartID(times)+fmt.Sprint(version), func() chart.ChartX { return chart.NewChartX(n, nil, times) })
		dd := drawdown(values, version)
		lo, hi, ok := chart.ChartYRange(ch, series, true, nil)
		if !ok {
			n = 0
		}
		resolved := core.Resolved()
		pal := internal.Palette(resolved)
		ink := chart.ChartInk(resolved, resolved.Surface)
		keys := make([]chart.ChartLegendItem, len(series))
		for i, s := range series {
			keys[i] = chart.ChartLegendItem{Name: s.Name, Color: pal[i], Shape: i}
		}
		var ticks []float64
		var step float64
		if n > 0 {
			lo, hi, step = internal.Nice(lo, hi, 4)
			ticks = internal.Ticks(lo, hi, step)
		}
		geom := func(r ui.Rect) (ui.Rect, internal.Linear, internal.Linear) {
			plot := chart.ChartInset(r, 56, 26)
			return plot, ax.Scale(plot), internal.Linear{D0: lo, D1: hi, R0: float64(plot.Y + plot.H), R1: float64(plot.Y)}
		}
		spec := chart.ChartSpec{Marks: n, Legend: keys, Hidden: ch.Toggles(true)}
		spec.Pick = func(r ui.Rect, x, y float32) int {
			plot, xs, _ := geom(r)
			if !plot.Contains(ui.Point{X: x, Y: y}) {
				return -1
			}
			return ax.Nearest(xs.Invert(x))
		}
		spec.Readout = func(i int) string {
			parts := []string{times[i].Format("2006-01-02")}
			for _, s := range series {
				if !ch.Hidden(s.Name) {
					parts = append(parts, s.Name+" "+pct(s.Values[i]))
				}
			}
			return strings.Join(parts, " · ")
		}
		spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
			plot, xs, ys := geom(r)
			x := func(i int) float32 { return payoffSnap(p, xs.Map(ax.Vals[i])) }
			if dd.Percent < 0 && !ch.Hidden(name) {
				band := ui.Rect{X: x(dd.Peak), Y: plot.Y, W: x(dd.Trough) - x(dd.Peak), H: plot.H}
				p.Fill(band, down.Alpha(0.1), 0)
				p.Line(band.X, plot.Y, band.X, plot.Y+plot.H, 1, down.Alpha(0.5))
				p.Line(band.X+band.W, plot.Y, band.X+band.W, plot.Y+plot.H, 1, down.Alpha(0.5))
				chart.ChartText(p, fmt.Sprintf(dropText, pct(dd.Percent)), band.X+4, plot.Y+2, size, ink, 0, 0)
			}
			internal.AxisY(p, plot, ys, ticks, func(v float64) string { return internal.FormatTick(v, step) + "%" }, size, k)
			tx, tl := ax.Ticks(plot)
			internal.AxisX(p, plot, tx, tl, size, k)
			zero := payoffSnap(p, ys.Map(0))
			p.Line(plot.X, zero, plot.X+plot.W, zero, 1, k.ControlBorder)
			for si, s := range series {
				if ch.Hidden(s.Name) {
					continue
				}
				var line ui.Path
				idx := chart.ChartMemo(ch, "performance.geometry."+s.Name, [3]any{chart.ChartID(s.Values), chart.ChartID(ax.Vals), plot.W}, func() []int {
					return internal.Columns(n, func(i int) float32 { return xs.Map(ax.Vals[i]) - plot.X }, func(i int) float64 { return s.Values[i] })
				})
				for j, i := range idx {
					if j == 0 {
						line.MoveTo(x(i), payoffSnap(p, ys.Map(s.Values[i])))
					} else {
						line.LineTo(x(i), payoffSnap(p, ys.Map(s.Values[i])))
					}
				}
				p.StrokePath(&line, 2, keys[si].Color)
				every := max(1, int(float32(n)/max(plot.W/48, 1)))
				for i := 0; i < n; i += every {
					internal.Marker(p, si, x(i), ys.Map(s.Values[i]), 7, keys[si].Color)
				}
			}
			if active >= 0 {
				p.Line(x(active), plot.Y, x(active), plot.Y+plot.H, 1, k.TextMuted)
				for si, s := range series {
					if !ch.Hidden(s.Name) {
						internal.Marker(p, si, x(active), ys.Map(s.Values[active]), 13, k.Surface)
						internal.Marker(p, si, x(active), ys.Map(s.Values[active]), 9, keys[si].Color)
					}
				}
			}
		}
		return spec
	})
	return root.Children(func() {
		ui.Show(func() bool { return caption() != "" }, func() {
			ui.Text(caption).Style(s.FontSize(size), s.TextColor(k.TextMuted))
		})
	})
}

// performanceReturns turns values into cumulative percent return from the first.
func performanceReturns(values []float64) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = (v/values[0] - 1) * 100
	}
	return out
}
