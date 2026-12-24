package chart

import (
	"fmt"
	"log/slog"
	"maps"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ParallelCoordinatesOptions configure a ParallelCoordinates chart.
type ParallelCoordinatesOptions struct {
	Frame ChartFrame
	// Names follows and labels rows; nil uses row numbers.
	Names  func() []string
	Format func(v float64) string
}

// pcDrag is a brush being dragged on one axis.
type pcDrag struct {
	axis   int
	y0, y1 float32
}

// ParallelCoordinates draws rows across parallel axes; dragging an axis filters.
func ParallelCoordinates[R ui.ListValue[[]float64]](filters *ui.Signal[map[string][2]float64], axes []string, rows R, opts ParallelCoordinatesOptions) ui.Element {
	root, _ := parallelCoordinates(filters, axes, rows, opts)
	return root
}

const pcNeeds = "mujica: ParallelCoordinates needs filters, two or more axes and a name per row"

// parallelCoordinates also returns the rows the last draw built.
func parallelCoordinates[R ui.ListValue[[]float64]](filters *ui.Signal[map[string][2]float64], axes []string, rows R, opts ParallelCoordinatesOptions) (ui.Element, *[]int) {
	if filters == nil || len(axes) < 2 {
		panic(pcNeeds)
	}
	seen := map[string]bool{}
	for _, name := range axes {
		if name == "" || seen[name] {
			panic("mujica: ParallelCoordinates axes need unique names")
		}
		seen[name] = true
	}
	ch := NewChart(opts.Frame)
	if core.IsNil(rows) {
		panic(fmt.Sprintf("mujica: ParallelCoordinates %q requires non-nil rows", opts.Frame.Label))
	}
	st := pcState{
		ch: ch, filters: filters, axes: axes, opts: opts, seen: seen, visible: new([]int),
		drag: ui.NewSignal(pcDrag{axis: -1}), size: core.FontSize(theme.CaptionSize),
		filtered: core.Msg("parallel_coordinates.filtered"), brush: core.Msg("parallel_coordinates.brush"),
	}
	list := core.List[[]float64](rows)
	keyAxis := 0
	var root ui.Element
	// set applies an edit of the user, if it changes the filters.
	set := func(m map[string][2]float64) bool {
		if maps.Equal(m, filters.Peek()) {
			return false
		}
		filters.Set(m)
		root.SetChanged()
		return true
	}
	root = ch.Root()
	ch.Build(func() ChartSpec {
		spec := st.spec(list())
		spec.Input = func(plot ui.Element) { st.input(plot, list, &keyAxis, set) }
		return spec
	})
	return root, st.visible
}

type pcState struct {
	ch              *chart
	filters         *ui.Signal[map[string][2]float64]
	axes            []string
	opts            ParallelCoordinatesOptions
	seen            map[string]bool
	visible         *[]int
	drag            *ui.Signal[pcDrag]
	size            float32
	filtered, brush string
}

type pcScales struct{ lo, hi []float64 }

// scales checks rows and spans each axis.
func (st pcState) scales(rows [][]float64) pcScales {
	axes := st.axes
	return ChartMemo(st.ch, "scales", [2]string{ChartID(rows), ChartID(axes)}, func() pcScales {
		for _, r := range rows {
			if len(r) != len(axes) {
				panic("mujica: ParallelCoordinates rows need one value per axis")
			}
			for _, v := range r {
				if math.IsInf(v, 0) {
					panic("mujica: ParallelCoordinates values must be finite or NaN")
				}
			}
		}
		out := pcScales{lo: make([]float64, len(axes)), hi: make([]float64, len(axes))}
		for a := range axes {
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, r := range rows {
				if !math.IsNaN(r[a]) {
					lo, hi = min(lo, r[a]), max(hi, r[a])
				}
			}
			if math.IsInf(lo, 1) {
				lo, hi = 0, 1
			}
			out.lo[a], out.hi[a], _ = internal.Nice(lo, hi, 4)
		}
		return out
	})
}

// geom places the axes of sc in the chart box r.
func (st pcState) geom(sc pcScales, r ui.Rect) (ui.Rect, func(a int) float32, func(a int, v float64) float32) {
	plot := ui.Rect{X: r.X + 36, Y: r.Y + 24, W: r.W - 72, H: r.H - 32}
	ax := func(a int) float32 { return plot.X + plot.W*float32(a)/float32(len(st.axes)-1) }
	y := func(a int, v float64) float32 {
		return plot.Y + plot.H*float32(1-(v-sc.lo[a])/(sc.hi[a]-sc.lo[a]))
	}
	return plot, ax, y
}

func (st pcState) spec(rows [][]float64) ChartSpec {
	axes, opts, visible := st.axes, st.opts, st.visible
	var names []string
	if opts.Names != nil {
		names = opts.Names()
	}
	if names != nil && len(names) != len(rows) {
		panic(pcNeeds)
	}
	filters := st.filters.Get()
	for name, f := range filters {
		if !st.seen[name] || math.IsNaN(f[0]) || math.IsNaN(f[1]) || math.IsInf(f[0], 0) || math.IsInf(f[1], 0) || f[0] > f[1] {
			panic("mujica: ParallelCoordinates filters need known axes and finite ascending ranges")
		}
	}
	sc := st.scales(rows)
	size := st.size
	k := core.Resolved()
	ink := internal.Palette(k)[0]
	keep := func(r []float64) bool {
		for a, name := range axes {
			if f, ok := filters[name]; ok && (math.IsNaN(r[a]) || r[a] < f[0] || r[a] > f[1]) {
				return false
			}
		}
		return true
	}
	passing := ChartMemo(st.ch, "pc_filter", [2]string{ChartID(rows), fmt.Sprint(filters)}, func() []bool {
		out := make([]bool, len(rows))
		for i, row := range rows {
			out[i] = keep(row)
		}
		return out
	})
	name := func(i int) string {
		if names != nil {
			return names[i]
		}
		return "#" + ChartValue(float64(i+1), nil)
	}
	spec := ChartSpec{Marks: len(rows)}
	spec.Readout = func(i int) string {
		parts := []string{name(i)}
		for a, n := range axes {
			parts = append(parts, n+" "+ChartValue(rows[i][a], opts.Format))
		}
		if !passing[i] {
			parts = append(parts, st.filtered)
		}
		return strings.Join(parts, " · ")
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		_, ax, ys := st.geom(sc, r)
		best, dist := -1, float32(8)
		for _, i := range *visible {
			row := rows[i]
			for a := 0; a+1 < len(axes); a++ {
				x0, x1 := ax(a), ax(a+1)
				if x < x0 || x > x1 || math.IsNaN(row[a]) || math.IsNaN(row[a+1]) {
					continue
				}
				t := (x - x0) / (x1 - x0)
				if d := core.Abs32(ys(a, row[a]) + t*(ys(a+1, row[a+1])-ys(a, row[a])) - y); d < dist {
					best, dist = i, d
				}
			}
		}
		return best
	}
	shownDrag := st.drag.Get()
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		plot, ax, ys := st.geom(sc, r)
		*visible = chartVisibleIndices(len(rows), max(1, int(plot.H*2)), active)
		line := func(row []float64, w float32, col s.Color) {
			var path ui.Path
			started := false
			for a := range axes {
				if math.IsNaN(row[a]) {
					started = false
					continue
				}
				x, y := ax(a), ys(a, row[a])
				if started {
					path.LineTo(x, y)
				} else {
					path.MoveTo(x, y)
				}
				started = true
			}
			p.StrokePath(&path, w, col)
		}
		for _, i := range *visible {
			if !passing[i] {
				line(rows[i], 1, k.Border)
			}
		}
		for _, i := range *visible {
			if passing[i] {
				line(rows[i], 1.25, ink)
			}
		}
		if active >= 0 {
			line(rows[active], 3, k.Text)
		}
		for a, n := range axes {
			x := ax(a)
			p.Line(x, plot.Y, x, plot.Y+plot.H, 1.5, k.ControlBorder)
			if f, ok := filters[n]; ok {
				y0, y1 := max(plot.Y, ys(a, f[1])), min(plot.Y+plot.H, ys(a, f[0]))
				p.Fill(ui.Rect{X: x - 6, Y: y0, W: 12, H: max(y1-y0, 1)}, k.Selection, 2)
				p.Border(ui.Rect{X: x - 6, Y: y0, W: 12, H: max(y1-y0, 1)}, k.AccentText, 1.5, 2)
			}
			ChartText(p, n, x, plot.Y-8, size, k.Text, 0.5, 1)
			ChartText(p, internal.FormatTick(sc.hi[a], (sc.hi[a]-sc.lo[a])/4), x+10, plot.Y, size, k.TextMuted, 0, 0)
			ChartText(p, internal.FormatTick(sc.lo[a], (sc.hi[a]-sc.lo[a])/4), x+10, plot.Y+plot.H, size, k.TextMuted, 0, 1)
		}
		if shownDrag.axis >= 0 && !p.Disabled() {
			x := ax(shownDrag.axis)
			p.Border(ui.Rect{X: x - 6, Y: min(shownDrag.y0, shownDrag.y1), W: 12, H: core.Abs32(shownDrag.y1 - shownDrag.y0)}, k.AccentText, 1.5, 2)
		}
	}
	return spec
}

// input takes the brush keys and drags of the plot.
func (st pcState) input(plot ui.Element, list func() [][]float64, keyAxis *int, set func(map[string][2]float64) bool) {
	c, axes, format := ui.Current(), st.axes, st.opts.Format
	edit := func() map[string][2]float64 {
		m := maps.Clone(st.filters.Peek())
		if m == nil {
			m = map[string][2]float64{}
		}
		return m
	}
	// nudge moves one end of the keyboard axis' range.
	nudge := func(change func(f [2]float64, lo, hi, step float64) [2]float64, clear bool) {
		sc := st.scales(list())
		a := *keyAxis
		m := edit()
		f, ok := m[axes[a]]
		if !ok {
			f = [2]float64{sc.lo[a], sc.hi[a]}
		}
		to := change(f, sc.lo[a], sc.hi[a], (sc.hi[a]-sc.lo[a])/100)
		switch {
		case clear:
			delete(m, axes[a])
		case to != f:
			m[axes[a]] = to
		}
		if set(m) {
			c.Announce(fmt.Sprintf(st.brush, axes[a], ChartValue(to[0], format), ChartValue(to[1], format)))
			slog.Debug("mujica: parallel_coordinates keyboard", "axis", axes[a])
		}
	}
	key := func(mods ui.Modifiers, k ui.Key, change func(f [2]float64, lo, hi, step float64) [2]float64) {
		plot.OnShortcut(mods, k, func() { nudge(change, false) })
	}
	plot.OnShortcut(ui.Alt, ui.KeyPageDown, func() { *keyAxis = (*keyAxis + 1) % len(axes) })
	plot.OnShortcut(ui.Alt, ui.KeyPageUp, func() { *keyAxis = (*keyAxis + len(axes) - 1) % len(axes) })
	key(ui.Alt, ui.KeyUp, func(f [2]float64, _, _, step float64) [2]float64 { return [2]float64{min(f[1], f[0]+step), f[1]} })
	key(ui.Alt, ui.KeyDown, func(f [2]float64, lo, _, step float64) [2]float64 { return [2]float64{max(lo, f[0]-step), f[1]} })
	key(ui.Alt|ui.Shift, ui.KeyUp, func(f [2]float64, _, hi, step float64) [2]float64 { return [2]float64{f[0], min(hi, f[1]+step)} })
	key(ui.Alt|ui.Shift, ui.KeyDown, func(f [2]float64, _, _, step float64) [2]float64 { return [2]float64{f[0], max(f[0], f[1]-step)} })
	plot.OnShortcut(ui.Alt, ui.KeyDelete, func() {
		nudge(func(f [2]float64, _, _, _ float64) [2]float64 { return f }, true)
	})
	box := func() (ui.Rect, func(a int) float32) {
		size := plot.Size().Peek()
		r, ax, _ := st.geom(st.scales(list()), ui.Rect{W: size.Width, H: size.Height})
		return r, ax
	}
	plot.OnPointer(func(ev ui.PointerEvent) {
		drag := st.drag.Peek()
		switch ev.Kind {
		case ui.PointerPress:
			drag = pcDrag{axis: -1}
			_, ax := box()
			for a := range axes {
				if ev.Button == 0 && core.Abs32(ev.X-ax(a)) <= 12 {
					drag = pcDrag{axis: a, y0: ev.Y, y1: ev.Y}
				}
			}
		case ui.PointerMove:
			if drag.axis >= 0 {
				r, _ := box()
				drag.y1 = max(r.Y, min(r.Y+r.H, ev.Y))
			}
		case ui.PointerRelease:
			if a := drag.axis; a >= 0 {
				r, _ := box()
				sc := st.scales(list())
				m := edit()
				if core.Abs32(drag.y1-drag.y0) < 4 {
					delete(m, axes[a])
				} else {
					v := func(y float32) float64 {
						return sc.lo[a] + float64((r.Y+r.H-y)/r.H)*(sc.hi[a]-sc.lo[a])
					}
					m[axes[a]] = [2]float64{min(v(drag.y0), v(drag.y1)), max(v(drag.y0), v(drag.y1))}
				}
				drag = pcDrag{axis: -1}
				if set(m) {
					slog.Debug("mujica: parallel_coordinates brush", "axis", axes[a], "filters", len(m))
				}
			}
		case ui.PointerCancel:
			drag = pcDrag{axis: -1}
		}
		st.drag.Set(drag)
	})
}
