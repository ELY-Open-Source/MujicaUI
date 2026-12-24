package chart

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var graphNodes = []GraphNode{{"a", "Abbot", 0, 0}, {"b", "Prior", 10, 0}, {"c", "Cellarer", 10, 10}, {"d", "Novice", 0, 10}}
var graphEdges = []GraphEdge{{"a", "b"}, {"a", "c"}, {"c", "d"}}

func TestNetworkGraphReadoutAndKeys(t *testing.T) {
	var s NetworkGraphState
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return NetworkGraph(&s, graphNodes, graphEdges, NetworkGraphOptions{Frame: ChartFrame{Label: "House", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "House")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Abbot · 2 links: Prior, Cellarer" {
		t.Fatalf("readout %q", got)
	}
	x0, y0, _ := s.Position("a")
	tt.Key(ui.Shift, ui.KeyRight)
	if x, y, _ := s.Position("a"); x <= x0 || y != y0 {
		t.Fatalf("Shift+Right left the node at %v,%v", x, y)
	}
	tt.Key(0, ui.KeyEqual)
	if s.Zoom() < 1.19 {
		t.Fatalf("zoom %v", s.Zoom())
	}
	tt.Key(0, ui.Key0)
	if s.Zoom() != 1 {
		t.Fatalf("reset zoom %v", s.Zoom())
	}
	snaptest.Clean(t, tt)
}

func TestNetworkGraphDragNodeAndPan(t *testing.T) {
	var s NetworkGraphState
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return NetworkGraph(&s, graphNodes, graphEdges, NetworkGraphOptions{Frame: ChartFrame{Label: "House", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	// The 10×10 layout fits 240-48 DIPs, centered in the plot.
	cx, cy := b.X+b.W/2, b.Y+120
	ax, ay := cx-96, cy-96
	tt.Press(ui.Point{X: ax, Y: ay}, 0)
	tt.MoveTo(ui.Point{X: ax + 20, Y: ay})
	tt.MoveTo(ui.Point{X: ax + 48, Y: ay})
	tt.Release(ui.Point{X: ax + 48, Y: ay})
	if x, y, _ := s.Position("a"); math.Abs(x-2.5) > 0.2 || math.Abs(y) > 0.01 {
		t.Fatalf("dragged node to %v,%v", x, y)
	}
	tt.ClickAt(ui.Point{X: ax + 48, Y: ay}) // a click focuses the node
	if got := chartReadout(tt); got != "Abbot · 2 links: Prior, Cellarer" || !tt.Focused("House") {
		t.Fatalf("click readout %q", got)
	}
	tt.Press(ui.Point{X: cx, Y: cy}, 0) // the empty middle pans
	tt.MoveTo(ui.Point{X: cx + 30, Y: cy + 10})
	tt.Release(ui.Point{X: cx + 30, Y: cy + 10})
	if x, _, _ := s.Position("b"); x != 10 {
		t.Fatalf("panning moved a node: %v", x)
	}
	if got := s.panX; got != 30 {
		t.Fatalf("pan %v", got)
	}
	snaptest.Clean(t, tt)
}

func TestNetworkGraphForceLayout(t *testing.T) {
	pos := networkLayout(graphNodes, [][2]int{{0, 1}, {0, 2}, {2, 3}}, true)
	again := networkLayout(graphNodes, [][2]int{{0, 1}, {0, 2}, {2, 3}}, true)
	for id, p := range pos {
		if again[id] != p || math.IsNaN(p[0]) {
			t.Fatalf("layout not deterministic for %s", id)
		}
	}
	d := func(a, b string) float64 { return math.Hypot(pos[a][0]-pos[b][0], pos[a][1]-pos[b][1]) }
	if d("c", "d") >= d("b", "d") {
		t.Fatalf("linked nodes not closer: %v vs %v", d("c", "d"), d("b", "d"))
	}
}

func TestNetworkGraphBad(t *testing.T) {
	var s NetworkGraphState
	marketsPanic(t, func() {
		NetworkGraph(&s, graphNodes, []GraphEdge{{"a", "z"}}, NetworkGraphOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestNetworkGraphSnapshot(t *testing.T) {
	snapshot(t, "network_graph", 520, 320, func() {
		var s NetworkGraphState
		ui.Column().Style(style.Padding(16)).Children(func() {
			NetworkGraph(&s, graphNodes, append(graphEdges, GraphEdge{"b", "d"}, GraphEdge{"b", "c"}), NetworkGraphOptions{Frame: ChartFrame{Label: "House"}, Force: true})
		})
	})
}
