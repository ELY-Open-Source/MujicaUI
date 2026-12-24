package chart_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExamplePieChart() {
	slices := []chart.ChartSlice{{Label: "Wax", Value: 50}, {Label: "Oil", Value: 30}, {Label: "Salt", Value: 4}, {Label: "Ash", Value: 3}}
	view := func() {
		core.Use(nil, func() {
			chart.PieChart(slices, chart.PieChartOptions{Frame: chart.ChartFrame{Label: "Stores"}, Donut: true, MinAngle: func() float64 { return 20 }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRadarChart() {
	axes := []string{"Voice", "Latin", "Chant", "Organ"}
	series := []chart.ChartSeries{{Name: "Agnès", Values: []float64{8, 6, 9, 4}}}
	view := func() {
		core.Use(nil, func() {
			chart.RadarChart(axes, series, chart.RadarChartOptions{Frame: chart.ChartFrame{Label: "Skills"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTreemap() {
	path := ui.NewSignalFunc([]string(nil), nil)
	root := func() chart.ChartNode {
		return chart.ChartNode{Name: "Abbey", Children: []chart.ChartNode{
			{Name: "Library", Children: []chart.ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}}},
			{Name: "Kitchen", Value: 25},
		}}
	}
	view := func() {
		core.Use(nil, func() {
			chart.Treemap(path, root, chart.TreemapOptions{Frame: chart.ChartFrame{Label: "Rooms"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSunburst() {
	path := ui.NewSignalFunc([]string(nil), nil)
	root := func() chart.ChartNode {
		return chart.ChartNode{Name: "Abbey", Children: []chart.ChartNode{
			{Name: "Library", Children: []chart.ChartNode{{Name: "Psalters", Value: 30}, {Name: "Maps", Value: 10}}},
			{Name: "Kitchen", Value: 25},
		}}
	}
	view := func() {
		core.Use(nil, func() {
			chart.Sunburst(path, root, chart.SunburstOptions{Frame: chart.ChartFrame{Label: "Rooms"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSankeyChart() {
	nodes := []chart.SankeyNode{{ID: "tithe", Label: "Tithes"}, {ID: "fund", Label: "Fund"}, {ID: "roof", Label: "Roof"}}
	links := []chart.SankeyLink{{From: "tithe", To: "fund", Value: 60}, {From: "fund", To: "roof", Value: 50}}
	view := func() {
		core.Use(nil, func() {
			chart.SankeyChart(nodes, links, chart.SankeyChartOptions{Frame: chart.ChartFrame{Label: "Money"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleNetworkGraph() {
	var state chart.NetworkGraphState
	nodes := []chart.GraphNode{{ID: "a", Label: "Abbot"}, {ID: "b", Label: "Prior"}, {ID: "c", Label: "Novice"}}
	edges := []chart.GraphEdge{{From: "a", To: "b"}, {From: "b", To: "c"}}
	view := func() {
		core.Use(nil, func() {
			chart.NetworkGraph(&state, nodes, edges, chart.NetworkGraphOptions{Frame: chart.ChartFrame{Label: "House"}, Force: true})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleParallelCoordinates() {
	filters := ui.NewSignalFunc(map[string][2]float64{}, nil)
	axes := []string{"Age", "Hymns", "Vigils"}
	rows := [][]float64{{20, 3, 9}, {35, 8, 2}, {50, 5, 5}}
	view := func() {
		core.Use(nil, func() {
			chart.ParallelCoordinates(filters, axes, rows, chart.ParallelCoordinatesOptions{Frame: chart.ChartFrame{Label: "Monks"}, Names: func() []string { return []string{"Agnes", "Clare", "Hild"} }})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChordDiagram() {
	names := []string{"Nave", "Choir", "Crypt"}
	matrix := [][]float64{{0, 5, 2}, {4, 0, 1}, {1, 2, 0}}
	view := func() {
		core.Use(nil, func() {
			chart.ChordDiagram(names, matrix, chart.ChordDiagramOptions{Frame: chart.ChartFrame{Label: "Paths"}})
		})
	}
	ui.Render(view, 400, 300, 1)
}
