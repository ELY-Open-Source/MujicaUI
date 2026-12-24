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
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SunburstOptions configure a Sunburst.
type SunburstOptions struct {
	Frame ChartFrame
	// Depth follows the number of rings; nil and 0 mean 3.
	Depth  func() int
	Format func(v float64) string
}

// sunArc is one drawn segment of a ring.
type sunArc struct {
	path   []string
	node   ChartNode
	ring   int
	a0, a1 float64
	color  int
}

// Sunburst draws descendants of path as rings; branches drill in.
func Sunburst(path *ui.Signal[[]string], root func() ChartNode, opts SunburstOptions) ui.Element {
	if path == nil {
		panic(fmt.Sprintf("mujica: Sunburst %q requires non-nil value signal", opts.Frame.Label))
	}
	if root == nil {
		panic(fmt.Sprintf("mujica: Sunburst %q requires non-nil root", opts.Frame.Label))
	}
	size, body := core.FontSize(theme.CaptionSize), core.FontSize(theme.BodySize)
	opens := core.Msg("chart.opens")
	wrap := ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0))
	drill := func(to []string) {
		path.Set(to)
		wrap.SetChanged()
	}
	return wrap.Children(func() {
		chartPath(func() string { return root().Name }, path, func() { wrap.SetChanged() })
		ch := NewChart(opts.Frame)
		ch.Build(func() ChartSpec {
			sp := sunburstSpec(root(), path.Get(), opts, size, body, opens, drill)
			sp.Input = func(plot ui.Element) {
				plot.OnShortcut(0, ui.KeyBackspace, func() {
					if at := path.Peek(); len(at) > 0 {
						drill(slices.Clone(at[:len(at)-1]))
					}
				})
			}
			return sp
		})
	})
}

func sunburstSpec(root ChartNode, at []string, opts SunburstOptions, size, body float32, opens string, drill func([]string)) ChartSpec {
	depth := 0
	if opts.Depth != nil {
		depth = opts.Depth()
	}
	if depth < 0 {
		panic("mujica: Sunburst Depth must be ≥ 0")
	}
	if depth == 0 {
		depth = 3
	}
	chartCheckTree(root)
	node := chartDescend(root, at)
	k := core.Resolved()
	pal := internal.Palette(k)
	sum := node.total()
	var arcs []sunArc
	var walk func(n ChartNode, at []string, ring int, a0, a1 float64, color int)
	walk = func(n ChartNode, at []string, ring int, a0, a1 float64, color int) {
		total, width := n.total(), a1-a0
		for i, ch := range n.Children {
			v := ch.total()
			if v <= 0 {
				continue
			}
			span := width * v / total
			col := color
			if ring == 0 {
				col = i
			}
			arc := sunArc{path: append(slices.Clone(at), ch.Name), node: ch, ring: ring, a0: a0, a1: a0 + span, color: col}
			arcs = append(arcs, arc)
			if ring+1 < depth {
				walk(ch, arc.path, ring+1, arc.a0, arc.a1, col)
			}
			a0 += span
		}
	}
	if sum > 0 {
		walk(node, nil, 0, 0, 2*math.Pi, 0)
	}
	geom := func(r ui.Rect) (cx, cy, hole, ring float32) {
		rad := min(r.W, r.H)/2 - 6
		hole = rad * 0.3
		return r.X + r.W/2, r.Y + r.H/2, hole, (rad - hole) / float32(depth)
	}
	spec := ChartSpec{Marks: len(arcs)}
	spec.Readout = func(i int) string {
		a := arcs[i]
		text := fmt.Sprintf("%s · %s · %.1f%%", strings.Join(a.path, " › "), ChartValue(a.node.total(), opts.Format), 100*a.node.total()/sum)
		if len(a.node.Children) > 0 {
			text += " · " + opens
		}
		return text
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		cx, cy, hole, ring := geom(r)
		d := float32(math.Hypot(float64(x-cx), float64(y-cy)))
		a := math.Atan2(float64(x-cx), float64(cy-y))
		if a < 0 {
			a += 2 * math.Pi
		}
		for i, arc := range arcs {
			r0 := hole + ring*float32(arc.ring)
			if d >= r0 && d < r0+ring && a >= arc.a0 && a < arc.a1 {
				return i
			}
		}
		return -1
	}
	spec.Activate = func(i int) {
		if len(arcs[i].node.Children) > 0 {
			to := append(slices.Clone(at), arcs[i].path...)
			slog.Debug("mujica: sunburst drill", "path", strings.Join(to, "/"))
			drill(to)
		}
	}
	// color fades outer rings, keeping 3:1 against Surface.
	color := func(a sunArc) s.Color {
		col := pal[a.color%len(pal)]
		if faded := col.Mix(k.Surface, 0.18*float32(a.ring)); theme.Contrast(faded, k.Surface) >= 3 {
			return faded
		}
		return col
	}
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		cx, cy, hole, ring := geom(r)
		for i, a := range arcs {
			r0 := hole + ring*float32(a.ring)
			col := color(a)
			p.FillPath(internal.Sector(cx, cy, r0, r0+ring, a.a0, a.a1), col)
			p.StrokePath(internal.Sector(cx, cy, r0, r0+ring, a.a0, a.a1), 1.5, k.Surface)
			if i == active {
				p.StrokePath(internal.Sector(cx, cy, r0+2, r0+ring-2, a.a0, a.a1), 2, ChartInk(k, col))
			}
		}
		// Labels go on top where arcs are long enough.
		for _, a := range arcs {
			r0 := hole + ring*float32(a.ring)
			col := color(a)
			if mid := float64(r0+ring/2) * (a.a1 - a.a0); mid > 44 {
				x, y := internal.Polar(cx, cy, r0+ring/2, (a.a0+a.a1)/2)
				ChartText(p, chartFit(p, a.node.Name, min(float32(mid)*0.8, ring*1.25), size), x, y, size, ChartInk(k, col), 0.5, 0.5)
			}
		}
		ChartText(p, chartFit(p, node.Name, hole*2-8, size), cx, cy, size, k.TextMuted, 0.5, 1)
		ChartText(p, ChartValue(sum, opts.Format), cx, cy+2, body, k.Text, 0.5, 0)
	}
	return spec
}
