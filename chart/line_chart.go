package chart

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LineChartOptions configure a LineChart.
type LineChartOptions struct {
	Frame ChartFrame
	// X follows and places point i at ascending X[i]; nil means i.
	X func() []float64
	// Times follows and makes a time axis; set X or Times.
	Times func() []time.Time
	// Format writes readout values; nil uses six digits.
	Format func(v float64) string
}

// LineChart draws series as lines; NaN breaks them.
func LineChart[V ui.ListValue[ChartSeries]](series V, opts LineChartOptions) ui.Element {
	ch := NewChart(opts.Frame)
	list := core.List[ChartSeries](series)
	return chartLines(ch, func() chartLineData {
		all := list()
		n := chartCheckSeries(all)
		ax := chartAxisX(ch, n, all, opts.X, opts.Times)
		lo, hi, ok := ChartYRange(ch, all, false, nil)
		if !ok {
			n = 0
		}
		tops := make([][]float64, len(all))
		for i, s := range all {
			tops[i] = s.Values
		}
		return chartLineData{series: all, tops: tops, ax: ax, lo: lo, hi: hi, n: n, format: opts.Format}
	})
}

// chartAxisX is the memoized x axis of line and area charts.
func chartAxisX(ch *chart, n int, series []ChartSeries, xs func() []float64, times func() []time.Time) ChartX {
	var x []float64
	var t []time.Time
	if xs != nil {
		x = xs()
	}
	if times != nil {
		t = times()
	}
	return ChartMemo(ch, "x", [3]string{ChartID(x), ChartID(t), ChartID(series)}, func() ChartX { return NewChartX(n, x, t) })
}

// ChartYRange is the memoized y domain of visible series.
func ChartYRange(ch *chart, series []ChartSeries, zero bool, tops [][]float64) (lo, hi float64, ok bool) {
	d := ChartMemo(ch, "y", chartSeriesID(ch, series)+ChartID(tops), func() [3]float64 {
		src := series
		if tops != nil {
			src = make([]ChartSeries, len(series))
			for i, s := range series {
				src[i] = ChartSeries{Name: s.Name, Values: tops[i]}
			}
		}
		lo, hi, ok := chartYDomain(src, ch.Hidden, zero)
		if !ok {
			return [3]float64{}
		}
		return [3]float64{lo, hi, 1}
	})
	return d[0], d[1], d[2] == 1
}

// chartLineData is what line and area charts draw.
type chartLineData struct {
	series      []ChartSeries
	tops, bases [][]float64
	ax          ChartX
	lo, hi      float64
	n           int
	format      func(float64) string
}

// chartLines builds the chart of followed line data.
func chartLines(ch *chart, data func() chartLineData) ui.Element {
	k := core.Tokens()
	size := core.FontSize(theme.CaptionSize)
	missing := core.Msg("chart.missing")
	return ch.Build(func() ChartSpec { return chartLineSpec(ch, data(), k, size, missing) })
}

func chartLineSpec(ch *chart, d chartLineData, k theme.Tokens, size float32, missing string) ChartSpec {
	pal := internal.Palette(core.Resolved())
	keys := make([]ChartLegendItem, len(d.series))
	for i, s := range d.series {
		keys[i] = ChartLegendItem{Name: s.Name, Color: pal[i%len(pal)], Shape: i}
	}
	var ticks []float64
	var step float64
	lo, hi := d.lo, d.hi
	if d.n > 0 {
		lo, hi, step = internal.Nice(lo, hi, 4)
		ticks = internal.Ticks(lo, hi, step)
	}
	geom := func(r ui.Rect) (ui.Rect, internal.Linear, internal.Linear) {
		plot := ChartInset(r, 52, 26)
		return plot, d.ax.Scale(plot), internal.Linear{D0: lo, D1: hi, R0: float64(plot.Y + plot.H), R1: float64(plot.Y)}
	}
	value := func(v float64) string {
		if math.IsNaN(v) {
			return missing
		}
		return ChartValue(v, d.format)
	}
	spec := ChartSpec{Marks: d.n, Legend: keys, Hidden: ch.Toggles(true)}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		plot, xs, _ := geom(r)
		if !(ui.Rect{X: plot.X - 6, Y: plot.Y, W: plot.W + 12, H: plot.H}).Contains(ui.Point{X: x, Y: y}) {
			return -1
		}
		return d.ax.Nearest(xs.Invert(x))
	}
	spec.Readout = func(i int) string {
		parts := []string{d.ax.label(i)}
		for _, s := range d.series {
			if !ch.Hidden(s.Name) {
				parts = append(parts, s.Name+" "+value(s.Values[i]))
			}
		}
		return strings.Join(parts, " · ")
	}
	spec.Tooltip = func(i int) []ChartTooltipLine {
		lines := []ChartTooltipLine{{Text: d.ax.label(i)}}
		for si, s := range d.series {
			if !ch.Hidden(s.Name) {
				lines = append(lines, ChartTooltipLine{Text: s.Name + " " + value(s.Values[i]), Color: keys[si].Color, Shape: si})
			}
		}
		return lines
	}
	spec.Anchor = func(r ui.Rect, i int) (float32, float32) {
		plot, xs, _ := geom(r)
		return xs.Map(d.ax.Vals[i]), plot.Y
	}
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		plot, xs, ys := geom(r)
		internal.AxisY(p, plot, ys, ticks, func(v float64) string { return internal.FormatTick(v, step) }, size, k)
		tx, tl := d.ax.Ticks(plot)
		internal.AxisX(p, plot, tx, tl, size, k)
		x := func(i int) float32 { return xs.Map(d.ax.Vals[i]) }
		pt := func(i int, v float64) (float32, float32) { return chartSnap(p, x(i)), chartSnap(p, ys.Map(v)) }
		for si, s := range d.series {
			if ch.Hidden(s.Name) {
				continue
			}
			col, top := keys[si].Color, d.tops[si]
			chartRuns(top, x, func(idx []int) {
				var line ui.Path
				for j, i := range idx {
					if j == 0 {
						line.MoveTo(pt(i, top[i]))
					} else {
						line.LineTo(pt(i, top[i]))
					}
				}
				if d.bases != nil {
					var fill ui.Path
					for j, i := range idx {
						if j == 0 {
							fill.MoveTo(pt(i, top[i]))
						} else {
							fill.LineTo(pt(i, top[i]))
						}
					}
					for j := len(idx) - 1; j >= 0; j-- {
						fill.LineTo(pt(idx[j], max(lo, min(hi, d.bases[si][idx[j]]))))
					}
					fill.Close()
					p.FillPath(&fill, col.Alpha(0.22))
				}
				p.StrokePath(&line, 2, col)
			})
			// Sparse markers name each series by shape, not only color.
			every := max(1, int(float32(d.n)/max(plot.W/48, 1)))
			for i := 0; i < d.n; i += every {
				if !math.IsNaN(top[i]) {
					internal.Marker(p, si, x(i), ys.Map(top[i]), 7, col)
				}
			}
		}
		if active < 0 {
			return
		}
		ax0 := chartSnap(p, x(active))
		p.Line(ax0, plot.Y, ax0, plot.Y+plot.H, 1, k.TextMuted)
		for si, s := range d.series {
			if v := d.tops[si][active]; !ch.Hidden(s.Name) && !math.IsNaN(v) {
				internal.Marker(p, si, ax0, ys.Map(v), 13, k.Surface)
				internal.Marker(p, si, ax0, ys.Map(v), 9, keys[si].Color)
			}
		}
	}
	return spec
}
