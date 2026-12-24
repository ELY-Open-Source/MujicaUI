package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IndicatorPaneSpec is one lower pane: MACD, RSI, KDJ or OBV.
type IndicatorPaneSpec struct {
	Kind IndicatorKind
	// Params nil uses the kind's defaults.
	Params []float64
}

// IndicatorPanes holds stacked indicators and their height shares.
type IndicatorPanes struct {
	Panes []IndicatorPaneSpec
	// Sizes reset to equal shares when pane count changes.
	Sizes []float32
}

// IndicatorPaneOptions configure an IndicatorPane.
type IndicatorPaneOptions struct {
	// Height defaults to 140 per pane.
	Height float32
	// Label prefixes each pane's accessible name, as the symbol.
	Label  string
	Status func() data.DataStatus
	Error  func() string
	Empty  func() string
	// OnRemove runs after a pane was closed, with its index.
	OnRemove func(i int)
	// OnResize runs on finished height changes, for saving.
	OnResize func()
	// OnPoint runs as a pane's readout moves to another mark; -1 is none.
	OnPoint func(pane, i int)
}

// IndicatorPane stacks resizable technical indicators using the shared window.
func IndicatorPane[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], panes *ui.Signal[IndicatorPanes], opts IndicatorPaneOptions) ui.Element {
	if view == nil || panes == nil {
		panic("mujica: IndicatorPane needs a view and panes")
	}
	if opts.Height < 0 {
		panic("mujica: IndicatorPane Height must be non-negative")
	}
	list := core.List[Candle](candles)
	u := core.Density().Unit()
	lineH := core.FontSize(theme.CaptionSize) * theme.LineHeight
	chrome := 2*max(theme.MinHitSize, lineH) + max(u*5, lineH) + 4*u
	minimum := chrome + 40
	removeWord := core.Msg("indicator_pane.remove")
	// keys checks the panes and names each by kind, place among its kind and parameters.
	keys := func() []string {
		var kinds []IndicatorKind
		all := panes.Get().Panes
		for _, p := range all {
			if _ = p.Kind.String(); indicatorInfo[p.Kind].overlay {
				panic(fmt.Sprintf("mujica: %v is an overlay, not a pane indicator", p.Kind))
			}
			indicatorParams(p.Kind, p.Params)
			kinds = append(kinds, p.Kind)
		}
		out := indicatorKeys(kinds)
		for i, p := range all {
			out[i] += fmt.Sprint(p.Params)
		}
		return out
	}
	height := func() float32 {
		if opts.Height != 0 {
			return opts.Height
		}
		return 140 * float32(len(panes.Get().Panes))
	}
	box := ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
		n := len(panes.Get().Panes)
		if n == 0 {
			return s.Of()
		}
		return s.Of(s.Height(height()), s.MinHeight(float32(n)*minimum+float32(n-1)*theme.BorderWidth))
	}))
	remove := func(i int) {
		next := panes.Peek()
		slog.Debug("mujica: indicator_pane removed", "kind", next.Panes[i].Kind)
		next.Panes = append(next.Panes[:i:i], next.Panes[i+1:]...)
		next.Sizes = nil
		panes.Set(next)
		box.SetChanged()
		if opts.OnRemove != nil {
			opts.OnRemove(i)
		}
	}
	build := func(i int) func() {
		return func() {
			col := ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			col.Children(func() {
				ui.DynamicOn(func() float32 {
					h := col.Size().Get().Height
					if h == 0 {
						h = height() / float32(max(1, len(panes.Get().Panes)))
					}
					return max(40, h-chrome)
				}, func(plotH float32) {
					all := ui.Untrack(panes.Get).Panes
					if i < len(all) {
						indicatorPaneOne(box, list, view, all[i], i, opts, plotH, removeWord, func() { remove(i) })
					}
				})
			})
		}
	}
	// Sizes hold equal shares until the user resizes, anew as the pane count changes.
	ui.Watch(func() bool { n := len(panes.Get().Panes); return n > 1 && len(panes.Get().Sizes) != n }, func(stale, _ bool) {
		if !stale {
			return
		}
		next := panes.Peek()
		next.Sizes = make([]float32, len(next.Panes))
		for i := range next.Sizes {
			next.Sizes[i] = 1 / float32(len(next.Panes))
		}
		panes.Set(next)
	})
	return box.Children(func() {
		ui.DynamicOn(func() string { return strings.Join(keys(), ";") }, func(string) {
			all, ids := ui.Untrack(panes.Get).Panes, ui.Untrack(keys)
			switch len(all) {
			case 0:
				return
			case 1:
				build(0)()
				return
			}
			group := make([]input.ResizablePanel, len(all))
			for i, p := range all {
				group[i] = input.ResizablePanel{ID: ids[i], Label: indicatorName(p.Kind, indicatorParams(p.Kind, p.Params)), Min: minimum, Build: build(i)}
			}
			kept := func() []float32 {
				now := panes.Get()
				if len(now.Sizes) != len(now.Panes) {
					return nil
				}
				return slices.Clone(now.Sizes)
			}
			sizes := ui.NewSignalFunc(ui.Untrack(kept), slices.Equal[[]float32])
			ui.Watch(func() string { return fmt.Sprint(kept()) }, func(string, string) {
				if v := ui.Untrack(kept); v != nil {
					sizes.Set(v)
				}
			})
			r := input.ResizablePanelGroup(sizes, group, input.ResizablePanelGroupOptions{Vertical: true, OnCommit: opts.OnResize})
			r.Style(s.Grow(1), s.Width(s.Fill)).OnChange(func() {
				next := panes.Peek()
				next.Sizes = slices.Clone(sizes.Peek())
				panes.Set(next)
				box.SetChanged()
			})
		})
	})
}

// indicatorPaneOne draws one indicator.
func indicatorPaneOne(box ui.Element, list func() []Candle, view *ui.Signal[MarketView], spec IndicatorPaneSpec, pane int, opts IndicatorPaneOptions, height float32, removeWord string, closed func()) *mktCore {
	k := core.Tokens()
	params := indicatorParams(spec.Kind, spec.Params)
	name := indicatorName(spec.Kind, params)
	ui.Row().Style(s.Align(s.Center), s.Gap(core.Density().Unit())).Children(func() {
		ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.TextColor(k.Text), s.Grow(1))
		core.IconAction(icons.Must("x"), fmt.Sprintf(removeWord, name), closed)
	})
	frame := ChartFrame{Label: strings.TrimSpace(opts.Label + " " + name), Height: height, Status: opts.Status, Error: opts.Error, Empty: opts.Empty}
	if on := opts.OnPoint; on != nil {
		frame.OnPoint = func(i int) { on(pane, i) }
	}
	ch := NewChart(frame)
	m := newMktCore(ch, view)
	size := core.FontSize(theme.CaptionSize)
	var lines []mktLine
	draw := func(p *ui.Painter, r ui.Rect, active int) {
		g := m.paneGeom(r)
		internal.AxisY(p, g.plot, g.ys, g.ticks, func(v float64) string { return volumeShort(v, g.step) }, size, k)
		p.Clip(g.plot, 0, func() {
			for i, l := range lines {
				if spec.Kind == IndicatorMACD && i == 2 {
					indicatorPaneBars(p, g, m, l.values)
					continue
				}
				mktPaintLine(p, g, m, l.values, l.color, i)
			}
		})
		m.st.drawn = m.to - m.from
		if active >= m.from && active < m.to {
			x := chartSnap(p, g.x(m, active))
			p.Line(x, g.plot.Y, x, g.plot.Y+g.plot.H, 1, k.TextMuted)
		}
	}
	root := ch.Build(func() ChartSpec {
		candles := list()
		series := ChartMemo(ch, "series", fmt.Sprintf("%s|%v|%v", ChartID(candles), spec.Kind, params), func() []ChartSeries {
			marketCheckCandles(candles)
			return indicatorSeries(spec.Kind, params, candles)
		})
		m.candles = candles
		pal := internal.Palette(core.Resolved())
		m.window()
		lines = make([]mktLine, len(series))
		keys := make([]ChartLegendItem, len(series))
		for i, s := range series {
			lines[i] = mktLine{name: s.Name, values: s.Values, color: pal[(i+1)%len(pal)], shape: i}
			keys[i] = ChartLegendItem{Name: s.Name, Color: lines[i].color, Shape: i}
		}
		yr := ChartMemo(ch, "y", [5]any{ChartID(candles), m.from, m.to, spec.Kind, fmt.Sprint(params)}, func() [2]float64 {
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, l := range lines {
				for i := m.from; i < m.to; i++ {
					if v := l.values[i]; !math.IsNaN(v) {
						lo, hi = min(lo, v), max(hi, v)
					}
				}
			}
			if spec.Kind == IndicatorRSI {
				lo, hi = 0, 100
			}
			return [2]float64{lo, hi}
		})
		lo, hi := yr[0], yr[1]
		spec2 := ChartSpec{Marks: len(candles), Legend: keys, Draw: draw, Input: func(plot ui.Element) {
			m.area = plot
			m.input(plot)
		}}
		if m.to <= m.from || math.IsInf(lo, 0) {
			spec2.Marks = 0
		}
		m.lo, m.hi = lo, hi
		spec2.Pick = func(r ui.Rect, x, y float32) int {
			g := m.paneGeom(r)
			if !g.plot.Contains(ui.Point{X: x, Y: y}) {
				return -1
			}
			return g.index(m, x)
		}
		spec2.Readout = func(i int) string {
			parts := []string{candles[i].Time.Format("2006-01-02 15:04")}
			for _, l := range lines {
				parts = append(parts, l.name+" "+ChartValue(l.values[i], func(v float64) string { return fmt.Sprintf("%.2f", v) }))
			}
			return strings.Join(parts, " · ")
		}
		return spec2
	})
	root.OnChange(func() { box.SetChanged() })
	return m
}

// paneGeom is geom without the time axis, for lower panes.
func (m *mktCore) paneGeom(r ui.Rect) mktGeom {
	plot := ChartInset(r, 60, 4)
	lo, hi, step := internal.Nice(m.lo, m.hi, 2)
	return mktGeom{plot: plot, band: internal.Band{N: m.to - m.from, R0: plot.X, R1: plot.X + plot.W, Pad: 0.3},
		ys: internal.Linear{D0: lo, D1: hi, R0: float64(plot.Y + plot.H), R1: float64(plot.Y)}, ticks: internal.Ticks(lo, hi, step), step: step}
}

// indicatorPaneBars draws MACD's histogram: hollow bars above zero, filled below.
func indicatorPaneBars(p *ui.Painter, g mktGeom, m *mktCore, vals []float64) {
	k := m.k
	zero := g.ys.Map(0)
	w := max(1, g.band.Width())
	for i := m.from; i < m.to; i++ {
		v := vals[i]
		if math.IsNaN(v) {
			continue
		}
		y := g.ys.Map(v)
		x := chartSnap(p, g.x(m, i))
		bar := ui.Rect{X: x - w/2, Y: min(y, zero), W: w, H: max(1, float32(math.Abs(float64(y-zero))))}
		if v >= 0 && w >= 3 {
			p.Fill(bar, k.Surface, 0)
			p.Border(bar, m.words.up, 1, 0)
		} else {
			col := m.words.up
			if v < 0 {
				col = m.words.down
			}
			p.Fill(bar, col, 0)
		}
	}
}
