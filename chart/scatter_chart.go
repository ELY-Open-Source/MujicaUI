package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScatterPoint is one dot; Size sets a bubble's area.
type ScatterPoint struct{ X, Y, Size float64 }

// ScatterGroup is named points sharing color and shape.
type ScatterGroup struct {
	Name   string
	Points []ScatterPoint
}

// ScatterKey names point Point of group Group.
type ScatterKey struct{ Group, Point int }

// ScatterChartOptions configure a ScatterChart.
type ScatterChartOptions struct {
	Frame ChartFrame
	// Bubbles maps Size to dot area, 4–18 DIPs across.
	Bubbles bool
	Format  func(v float64) string
}

type scatterDrag struct {
	on             bool
	x0, y0, x1, y1 float32
}

// ScatterChart plots groups; box drag, Enter or Space selects.
func ScatterChart[V ui.ListValue[ScatterGroup]](selected *ui.Signal[[]ScatterKey], groups V, opts ScatterChartOptions) ui.Element {
	if selected == nil {
		panic(fmt.Sprintf("mujica: ScatterChart %q requires non-nil value signal", opts.Frame.Label))
	}
	statsNeed(groups, "ScatterChart", opts.Frame.Label, "groups")
	ch := NewChart(opts.Frame)
	root := ch.Root()
	c := ui.Current()
	list := core.List[ScatterGroup](groups)
	k := core.Tokens()
	size := core.FontSize(theme.CaptionSize)
	sizeName, selectedName := core.Msg("scatter_chart.size"), core.Msg("scatter_chart.selected")
	drag := ui.NewSignal(scatterDrag{})
	// boxed is true while the click that ends a box drag is delivered.
	boxed := false
	// choose selects the marks inside a finished drag, on the latest data.
	var choose func(d scatterDrag, w, h float32)
	var build func() ChartSpec
	build = func() ChartSpec {
		groups, chosen, box := list(), selected.Get(), drag.Get()
		pal := internal.Palette(core.Resolved())
		keys := make([]ChartLegendItem, len(groups))
		var marks []ScatterKey
		b := [6]float64{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
		for gi, g := range groups {
			keys[gi] = ChartLegendItem{Name: g.Name, Color: pal[gi%len(pal)], Shape: gi}
			if g.Name == "" || ch.Hidden(g.Name) {
				continue
			}
			for pi, pt := range g.Points {
				if math.IsNaN(pt.X) || math.IsNaN(pt.Y) || pt.Size < 0 {
					panic("mujica: ScatterChart points need finite X, Y and Size ≥ 0")
				}
				marks = append(marks, ScatterKey{gi, pi})
				b = [6]float64{min(b[0], pt.X), max(b[1], pt.X), min(b[2], pt.Y), max(b[3], pt.Y), min(b[4], pt.Size), max(b[5], pt.Size)}
			}
		}
		var xs, ys [3]float64
		if len(marks) > 0 {
			// A margin keeps dots off the plot edges.
			px, py := (b[1]-b[0])*0.06, (b[3]-b[2])*0.06
			xs[0], xs[1], xs[2] = internal.Nice(b[0]-px, b[1]+px, 4)
			ys[0], ys[1], ys[2] = internal.Nice(b[2]-py, b[3]+py, 4)
		}
		pt := func(m ScatterKey) ScatterPoint { return groups[m.Group].Points[m.Point] }
		geom := func(r ui.Rect) (ui.Rect, internal.Linear, internal.Linear) {
			plot := ChartInset(r, 52, 26)
			return plot, internal.Linear{D0: xs[0], D1: xs[1], R0: float64(plot.X), R1: float64(plot.X + plot.W)},
				internal.Linear{D0: ys[0], D1: ys[1], R0: float64(plot.Y + plot.H), R1: float64(plot.Y)}
		}
		radius := func(m ScatterKey) float32 {
			if !opts.Bubbles || b[5] <= 0 {
				return 4
			}
			return 2 + 7*float32(math.Sqrt(pt(m).Size/b[5]))
		}
		toggle := func(m ScatterKey) {
			next := slices.Clone(selected.Peek())
			if i := slices.Index(next, m); i >= 0 {
				next = slices.Delete(next, i, i+1)
			} else {
				next = append(next, m)
			}
			selected.Set(next)
			root.SetChanged()
			slog.Debug("mujica: scatter_chart select", "count", len(next))
		}
		spec := ChartSpec{Marks: len(marks), Legend: keys, Hidden: ch.Toggles(len(groups) > 1)}
		spec.Readout = func(i int) string {
			m, p := marks[i], pt(marks[i])
			s := fmt.Sprintf("%s · x %s · y %s", groups[m.Group].Name, ChartValue(p.X, opts.Format), ChartValue(p.Y, opts.Format))
			if opts.Bubbles {
				s += " · " + sizeName + " " + ChartValue(p.Size, opts.Format)
			}
			if slices.Contains(selected.Get(), m) {
				s += " · " + selectedName
			}
			return s
		}
		spec.Pick = func(r ui.Rect, x, y float32) int {
			_, sx, sy := geom(r)
			return internal.Nearest(len(marks), func(i int) (float32, float32) { return sx.Map(pt(marks[i]).X), sy.Map(pt(marks[i]).Y) }, x, y, 14, false)
		}
		spec.Activate = func(i int) {
			if !boxed {
				toggle(marks[i])
			}
		}
		choose = func(d scatterDrag, w, h float32) {
			_, sx, sy := geom(ui.Rect{W: w, H: h})
			in := scatterRect(d, 0, 0)
			var picked []ScatterKey
			for _, m := range marks {
				if in.Contains(ui.Point{X: sx.Map(pt(m).X), Y: sy.Map(pt(m).Y)}) {
					picked = append(picked, m)
				}
			}
			if !slices.Equal(selected.Peek(), picked) {
				selected.Set(picked)
				root.SetChanged()
			}
			slog.Debug("mujica: scatter_chart box", "count", len(picked))
		}
		spec.Input = func(plot ui.Element) {
			plot.OnPointer(func(ev ui.PointerEvent) {
				d := drag.Peek()
				switch {
				case ev.Kind == ui.PointerPress && ev.Button == 0:
					drag.Set(scatterDrag{on: true, x0: ev.X, y0: ev.Y, x1: ev.X, y1: ev.Y})
				case ev.Kind == ui.PointerMove && d.on:
					d.x1, d.y1 = ev.X, ev.Y
					drag.Set(d)
				case ev.Kind == ui.PointerRelease && d.on && ev.Button == 0:
					d.x1, d.y1 = ev.X, ev.Y
					drag.Set(scatterDrag{})
					if max(core.Abs32(d.x1-d.x0), core.Abs32(d.y1-d.y0)) > 4 {
						boxed = true
						c.Post(func() { boxed = false })
						size := plot.Size().Peek()
						build()
						choose(d, size.Width, size.Height)
					}
				case ev.Kind == ui.PointerCancel:
					drag.Set(scatterDrag{})
				}
			})
		}
		spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
			plot, sx, sy := geom(r)
			internal.AxisY(p, plot, sy, internal.Ticks(ys[0], ys[1], ys[2]), func(v float64) string { return internal.FormatTick(v, ys[2]) }, size, k)
			var tx []float32
			var tl []string
			for _, t := range internal.Ticks(xs[0], xs[1], xs[2]) {
				tx, tl = append(tx, sx.Map(t)), append(tl, internal.FormatTick(t, xs[2]))
			}
			internal.AxisX(p, plot, tx, tl, size, k)
			for i, m := range marks {
				x, y, rad := sx.Map(pt(m).X), sy.Map(pt(m).Y), radius(m)
				internal.Marker(p, m.Group, x, y, 2*rad, keys[m.Group].Color.Alpha(0.85))
				if slices.Contains(chosen, m) || i == active {
					var ring ui.Path
					ring.Circle(chartSnap(p, x), chartSnap(p, y), rad+3+2*float32(chartBool(i == active)))
					p.StrokePath(&ring, 1.5, k.Text)
				}
			}
			if box.on {
				p.StrokeDashed(scatterRect(box, r.X, r.Y), k.Text, 0, 1)
			}
		}
		return spec
	}
	return ch.Build(build)
}

func scatterRect(d scatterDrag, ox, oy float32) ui.Rect {
	return ui.Rect{X: ox + min(d.x0, d.x1), Y: oy + min(d.y0, d.y1), W: core.Abs32(d.x1 - d.x0), H: core.Abs32(d.y1 - d.y0)}
}
