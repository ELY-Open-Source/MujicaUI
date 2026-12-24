package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var c1Abbey = chart.ChartNode{Name: "Abbey", Children: []chart.ChartNode{
	{Name: "Library", Children: []chart.ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}, {Name: "Letters", Value: 8}}},
	{Name: "Kitchen", Value: 25},
	{Name: "Garden", Children: []chart.ChartNode{{Name: "Herbs", Value: 12}, {Name: "Vines", Value: 8}}},
	{Name: "Chapel", Children: []chart.ChartNode{{Name: "Nave", Value: 18}, {Name: "Crypt", Value: 6}}},
}}

// c1Tree follows the Abbey and returns to its root while show is false.
func c1Tree(show func() bool, path *ui.Signal[[]string]) func() chart.ChartNode {
	ui.Watch(show, func(shown, _ bool) {
		if !shown {
			path.Set(nil)
		}
	})
	return func() chart.ChartNode {
		if !show() {
			return chart.ChartNode{Name: "Abbey"}
		}
		return c1Abbey
	}
}

func c1TreemapDemo(log func(string)) {
	status, path := ui.NewSignal("Ready"), ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	c1Section("Treemap", func() {}, func() {
		frame, show := c1Frame("Rooms", status)
		el := chart.Treemap(path, c1Tree(show, path), chart.TreemapOptions{Frame: c1Log(log, "Treemap", frame)})
		c1Changed(el, log, "Treemap", func() string { return "Treemap: path /" + strings.Join(path.Peek(), "/") })
	})
}

func c1SunburstDemo(log func(string)) {
	status, path := ui.NewSignal("Ready"), ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	depth := ui.NewSignal(2.0)
	c1Section("Sunburst", func() {
		ui.Text(func() string { return fmt.Sprintf("%.0f rings", depth.Get()) })
		ui.StepSlider(depth, 1, 3, 1).Style(s.Width(120))
	}, func() {
		frame, show := c1Frame("Rooms", status)
		frame.Height = 300
		el := chart.Sunburst(path, c1Tree(show, path), chart.SunburstOptions{Frame: c1Log(log, "Sunburst", frame), Depth: func() int { return int(depth.Get()) }})
		c1Changed(el, log, "Sunburst", func() string { return "Sunburst: path /" + strings.Join(path.Peek(), "/") })
	})
}

func c1SankeyDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("SankeyChart", func() {}, func() {
		frame, show := c1Frame("Money", status)
		nodes := []chart.SankeyNode{{ID: "tithe", Label: "Tithes"}, {ID: "alms", Label: "Alms"}, {ID: "fund", Label: "Fund"}, {ID: "roof", Label: "Roof"}, {ID: "bread", Label: "Bread"}, {ID: "bells", Label: "Bells"}}
		links := []chart.SankeyLink{{From: "tithe", To: "fund", Value: 60}, {From: "alms", To: "fund", Value: 30}, {From: "alms", To: "bread", Value: 10}, {From: "fund", To: "roof", Value: 50}, {From: "fund", To: "bells", Value: 40}}
		chart.SankeyChart(nodes, c1Fixed(show, links), chart.SankeyChartOptions{Frame: c1Log(log, "SankeyChart", frame)})
	})
}

func c1NetworkDemo(log func(string)) {
	status, force := ui.NewSignal("Ready"), ui.NewSignal(true)
	graph := &chart.NetworkGraphState{}
	c1Section("NetworkGraph", func() {
		ui.Checkbox(force, "Force layout")
		input.Button("Reset view", func() {
			graph.ResetView()
			log("NetworkGraph: reset view")
		}, input.ButtonOptions{Variant: c1Secondary})
	}, func() {
		frame, show := c1Frame("House", status)
		nodes := []chart.GraphNode{{ID: "a", Label: "Abbot", X: 0, Y: 0}, {ID: "b", Label: "Prior", X: 10, Y: 0}, {ID: "c", Label: "Cellarer", X: 10, Y: 10}, {ID: "d", Label: "Novice", X: 0, Y: 10}, {ID: "e", Label: "Cantor", X: 5, Y: 5}}
		edges := []chart.GraphEdge{{From: "a", To: "b"}, {From: "a", To: "c"}, {From: "c", To: "d"}, {From: "b", To: "e"}, {From: "e", To: "d"}}
		ui.DynamicOn(force.Get, func(force bool) {
			chart.NetworkGraph(graph, c1Fixed(show, nodes), c1Fixed(show, edges), chart.NetworkGraphOptions{Frame: c1Log(log, "NetworkGraph", frame), Force: force})
		})
	})
}

func c1RealtimeDemo(log func(string)) {
	c := ui.Current()
	status, feed := ui.NewSignal("Ready"), ui.NewSignal(true)
	buf := chart.NewRealtimeBuffer(600, "Bell", "Organ")
	view := ui.NewSignal(chart.RealtimeChartState{})
	var next time.Time
	tick, cancel := 0, func() {}
	// The demo appends a sample every 500 ms while feeding.
	var run func()
	run = func() {
		if !c.Now().Before(next) {
			t := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC).Add(time.Duration(tick) * 500 * time.Millisecond)
			x := float64(tick)
			buf.Append(t, 5+3*math.Sin(x/6), 4+2*math.Sin(x/4+1))
			tick++
			next = c.Now().Add(500 * time.Millisecond)
		}
		cancel = c.After(next.Sub(c.Now()), run)
	}
	cancel = c.After(0, run)
	ui.Watch(feed.Get, func(on, _ bool) {
		cancel()
		if on {
			cancel = c.After(0, run)
		}
	})
	ui.OnCleanup(func() { cancel() })
	c1Section("RealtimeChart", func() { ui.Checkbox(feed, "Feed data") }, func() {
		frame, _ := c1Frame("Sound", status)
		el := chart.RealtimeChart(view, buf, chart.RealtimeChartOptions{Frame: c1Log(log, "RealtimeChart", frame), Window: 20 * time.Second})
		c1Changed(el, log, "RealtimeChart", func() string { return fmt.Sprintf("RealtimeChart: paused=%v", view.Peek().Paused) })
	})
}
