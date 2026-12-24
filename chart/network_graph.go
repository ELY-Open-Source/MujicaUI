package chart

import (
	"fmt"
	"log/slog"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// GraphNode is a node placed at X, Y unless forced.
type GraphNode struct {
	ID, Label string
	X, Y      float64
}

// GraphEdge joins two nodes by ID.
type GraphEdge struct{ From, To string }

// NetworkGraphOptions configure a NetworkGraph.
type NetworkGraphOptions struct {
	Frame ChartFrame
	// Force lays nodes out by a simple force simulation.
	Force bool
}

// NetworkGraphState holds node positions, zoom and pan.
type NetworkGraphState struct {
	pos    map[string][2]float64
	lo, hi [2]float64
	layout string
	zoom   float32
	panX   float32
	panY   float32
	drag   string
	rev    *ui.Signal[int]
}

// Position returns where node id is, in layout units.
func (s *NetworkGraphState) Position(id string) (x, y float64, ok bool) {
	p, ok := s.pos[id]
	return p[0], p[1], ok
}

// Zoom returns the view's scale, 1 when fitted.
func (s *NetworkGraphState) Zoom() float32 { return max(s.zoom, 0) }

// ResetView fits the graph again.
func (s *NetworkGraphState) ResetView() {
	s.zoom, s.panX, s.panY = 1, 0, 0
	s.changed()
}

// changed redraws the chart that shows this state.
func (s *NetworkGraphState) changed() {
	if s.rev != nil {
		s.rev.Set(s.rev.Peek() + 1)
	}
}

// networkForceLimit bounds the nodes the O(n²) force layout takes.
const networkForceLimit = 500

// NetworkGraph draws nodes and edges; drag, pan and zoom.
func NetworkGraph[N ui.ListValue[GraphNode], E ui.ListValue[GraphEdge]](s *NetworkGraphState, nodes N, edges E, opts NetworkGraphOptions) ui.Element {
	ch := NewChart(opts.Frame)
	if s == nil {
		panic(fmt.Sprintf("mujica: NetworkGraph %q requires non-nil state", opts.Frame.Label))
	}
	if core.IsNil(nodes) {
		panic(fmt.Sprintf("mujica: NetworkGraph %q requires non-nil nodes", opts.Frame.Label))
	}
	if core.IsNil(edges) {
		panic(fmt.Sprintf("mujica: NetworkGraph %q requires non-nil edges", opts.Frame.Label))
	}
	if s.rev == nil {
		s.rev = ui.NewSignal(0)
	}
	nodeList, edgeList := core.List[GraphNode](nodes), core.List[GraphEdge](edges)
	size := core.FontSize(theme.CaptionSize)
	readout := core.Msg("network_graph.readout")
	return ch.Build(func() ChartSpec {
		list := nodeList()
		spec := networkSpec(s, list, edgeList(), opts, size, readout)
		// The input outlives this spec, so it picks among the nodes as they are then.
		pick := func(r ui.Rect, x, y float32) int {
			return networkSpec(s, nodeList(), edgeList(), opts, size, readout).Pick(r, x, y)
		}
		spec.Input = func(plot ui.Element) { networkInput(plot, s, ch.focus, nodeList, pick) }
		return spec
	})
}

func networkSpec(s *NetworkGraphState, nodes []GraphNode, edges []GraphEdge, opts NetworkGraphOptions, size float32, readout string) ChartSpec {
	s.rev.Get()
	at := map[string]int{}
	for i, n := range nodes {
		if _, dup := at[n.ID]; dup || n.ID == "" || n.Label == "" {
			panic("mujica: NetworkGraph nodes need unique IDs and labels")
		}
		at[n.ID] = i
	}
	links := make([][2]int, len(edges))
	for i, e := range edges {
		f, okf := at[e.From]
		t, okt := at[e.To]
		if !okf || !okt {
			panic("mujica: NetworkGraph edge ends must be node IDs")
		}
		links[i] = [2]int{f, t}
	}
	if opts.Force && len(nodes) > networkForceLimit {
		panic("mujica: NetworkGraph Force takes at most 500 nodes")
	}
	if s.zoom == 0 {
		s.zoom = 1
	}
	if key := ChartID(nodes) + ChartID(edges) + fmt.Sprint(opts.Force); s.layout != key {
		s.layout, s.pos = key, networkLayout(nodes, links, opts.Force)
		// The view fits the layout; dragging does not refit.
		s.lo, s.hi = [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
		for _, p := range s.pos {
			s.lo, s.hi = [2]float64{min(s.lo[0], p[0]), min(s.lo[1], p[1])}, [2]float64{max(s.hi[0], p[0]), max(s.hi[1], p[1])}
		}
		slog.Debug("mujica: network_graph layout", "nodes", len(nodes))
	}
	k := core.Resolved()
	pal := internal.Palette(k)
	lo, hi := s.lo, s.hi
	// screen maps a layout point into r, zoomed and panned.
	screen := func(r ui.Rect, p [2]float64) (float32, float32) {
		span := max(hi[0]-lo[0], hi[1]-lo[1], 1e-9)
		fit := float64(min(r.W, r.H)-48) / span
		cx, cy := (lo[0]+hi[0])/2, (lo[1]+hi[1])/2
		x := float32((p[0]-cx)*fit)*s.zoom + r.X + r.W/2 + s.panX
		y := float32((p[1]-cy)*fit)*s.zoom + r.Y + r.H/2 + s.panY
		return x, y
	}
	pt := func(r ui.Rect, i int) (float32, float32) { return screen(r, s.pos[nodes[i].ID]) }
	spec := ChartSpec{Marks: len(nodes)}
	spec.Readout = func(i int) string {
		var near []string
		for _, l := range links {
			switch i {
			case l[0]:
				near = append(near, nodes[l[1]].Label)
			case l[1]:
				near = append(near, nodes[l[0]].Label)
			}
		}
		return fmt.Sprintf(readout, nodes[i].Label, len(near), strings.Join(near, ", "))
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		return internal.Nearest(len(nodes), func(i int) (float32, float32) { return pt(r, i) }, x, y, 12, false)
	}
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		p.Clip(r, 0, func() {
			for _, l := range links {
				x0, y0 := pt(r, l[0])
				x1, y1 := pt(r, l[1])
				var line ui.Path
				line.MoveTo(x0, y0).LineTo(x1, y1)
				w, col := float32(1.25), k.ControlBorder
				if active == l[0] || active == l[1] {
					w, col = 2.5, k.Text
				}
				p.StrokePath(&line, w, col)
			}
			for i, n := range nodes {
				x, y := pt(r, i)
				internal.Marker(p, 0, x, y, 14, k.Surface)
				internal.Marker(p, 0, x, y, 11, pal[i%len(pal)])
				if i == active {
					var ring ui.Path
					ring.Circle(x, y, 10)
					p.StrokePath(&ring, 2, k.Text)
				}
				ChartText(p, n.Label, x, y+9, size, k.Text, 0.5, 0)
			}
		})
	}
	return spec
}

// networkUnit is the layout distance of one DIP in r.
func networkUnit(s *NetworkGraphState, r ui.Rect) float64 {
	return max(s.hi[0]-s.lo[0], s.hi[1]-s.lo[1], 1e-9) / float64(min(r.W, r.H)-48) / float64(s.zoom)
}

// networkInput drags, pans, zooms and moves the focused node.
func networkInput(plot ui.Element, s *NetworkGraphState, focus *ui.Signal[int], nodes func() []GraphNode, pick func(r ui.Rect, x, y float32) int) {
	box := func() ui.Rect {
		size := plot.Size().Peek()
		return ui.Rect{W: size.Width, H: size.Height}
	}
	move := func(id string, dx, dy float32) {
		p, unit := s.pos[id], networkUnit(s, box())
		s.pos[id] = [2]float64{p[0] + float64(dx)*unit, p[1] + float64(dy)*unit}
	}
	zoom := func(f float32) {
		s.zoom = max(0.25, min(8, s.zoom*f))
		s.changed()
	}
	var lastX, lastY float32
	held, moved := false, false
	plot.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			held, moved, lastX, lastY, s.drag = true, false, ev.X, ev.Y, ""
			if i := pick(box(), ev.X, ev.Y); i >= 0 {
				s.drag = nodes()[i].ID
			}
		case ui.PointerMove:
			dx, dy := ev.X-lastX, ev.Y-lastY
			if !held || dx == 0 && dy == 0 {
				return
			}
			lastX, lastY, moved = ev.X, ev.Y, true
			if s.drag != "" {
				move(s.drag, dx, dy)
			} else {
				s.panX, s.panY = s.panX+dx, s.panY+dy
			}
			s.changed()
		case ui.PointerRelease, ui.PointerCancel:
			if held && moved {
				slog.Debug("mujica: network_graph drag", "node", s.drag)
			}
			held = false
		}
	})
	plot.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 {
			return false
		}
		if ev.DY < 0 {
			zoom(1.2)
		} else {
			zoom(1 / 1.2)
		}
		return true
	})
	plot.OnShortcut(0, ui.KeyEqual, func() { zoom(1.2) })
	plot.OnShortcut(ui.Shift, ui.KeyEqual, func() { zoom(1.2) })
	plot.OnShortcut(0, ui.KeyMinus, func() { zoom(1 / 1.2) })
	plot.OnShortcut(0, ui.Key0, s.ResetView)
	for key, d := range map[ui.Key][2]float32{ui.KeyLeft: {-12, 0}, ui.KeyRight: {12, 0}, ui.KeyUp: {0, -12}, ui.KeyDown: {0, 12}} {
		plot.OnShortcut(ui.Shift, key, func() {
			if i, list := focus.Peek(), nodes(); i >= 0 && i < len(list) {
				move(list[i].ID, d[0], d[1])
				s.changed()
			}
		})
	}
}

// networkLayout uses X, Y, or fixed force steps.
func networkLayout(nodes []GraphNode, links [][2]int, force bool) map[string][2]float64 {
	pos := make([][2]float64, len(nodes))
	for i, n := range nodes {
		pos[i] = [2]float64{n.X, n.Y}
		if force {
			a := 2 * math.Pi * float64(i) / float64(len(nodes))
			pos[i] = [2]float64{math.Cos(a), math.Sin(a)}
		}
	}
	if force && len(nodes) > 1 {
		ideal := math.Sqrt(4.0 / float64(len(nodes)))
		for step := range 300 {
			heat := 0.1 * (1 - float64(step)/300)
			move := make([][2]float64, len(nodes))
			for i := range pos {
				for j := range pos {
					if i == j {
						continue
					}
					dx, dy := pos[i][0]-pos[j][0], pos[i][1]-pos[j][1]
					d := max(math.Hypot(dx, dy), 1e-6)
					f := ideal * ideal / d
					move[i][0], move[i][1] = move[i][0]+dx/d*f, move[i][1]+dy/d*f
				}
			}
			for _, l := range links {
				dx, dy := pos[l[0]][0]-pos[l[1]][0], pos[l[0]][1]-pos[l[1]][1]
				d := max(math.Hypot(dx, dy), 1e-6)
				f := d * d / ideal
				move[l[0]][0], move[l[0]][1] = move[l[0]][0]-dx/d*f, move[l[0]][1]-dy/d*f
				move[l[1]][0], move[l[1]][1] = move[l[1]][0]+dx/d*f, move[l[1]][1]+dy/d*f
			}
			for i, m := range move {
				d := max(math.Hypot(m[0], m[1]), 1e-9)
				pos[i][0] += m[0] / d * min(d, heat)
				pos[i][1] += m[1] / d * min(d, heat)
			}
		}
	}
	out := make(map[string][2]float64, len(nodes))
	for i, n := range nodes {
		out[n.ID] = pos[i]
	}
	return out
}
