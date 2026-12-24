package chart

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// chartBuilders builds every Charts I component with a small data set; event counts what it reports.
func chartBuilders(event func()) map[string]func(on func(int)) ui.Element {
	year := ui.NewSignal(2026)
	path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	path2 := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	sel := ui.NewSignalFunc([]ScatterKey(nil), slices.Equal[[]ScatterKey])
	var graph NetworkGraphState
	rt := ui.NewSignal(RealtimeChartState{})
	buf := NewRealtimeBuffer(10, "a")
	buf.Append(rtStart, 1)
	buf.Append(rtStart.Add(time.Second), 2)
	target := 3.0
	f := func(on func(int)) ChartFrame {
		return ChartFrame{Label: "Under test", OnPoint: on, OnRetry: event, OnToggle: func(string) { event() }}
	}
	tree := func() ChartNode { return chartTree() }
	days := func() map[core.Date]float64 { return calendarValues() }
	return map[string]func(on func(int)) ui.Element{
		"line": func(on func(int)) ui.Element { return LineChart(lineSeries(), LineChartOptions{Frame: f(on)}) },
		"area": func(on func(int)) ui.Element { return AreaChart(lineSeries(), AreaChartOptions{Frame: f(on)}) },
		"bar":  func(on func(int)) ui.Element { return BarChart(barCats, barSeries(), BarChartOptions{Frame: f(on)}) },
		"pie":  func(on func(int)) ui.Element { return PieChart(pieSlices, PieChartOptions{Frame: f(on)}) },
		"scat": func(on func(int)) ui.Element {
			return ScatterChart(sel, scatterGroups, ScatterChartOptions{Frame: f(on)})
		},
		"radar": func(on func(int)) ui.Element {
			return RadarChart(radarAxes, radarSeries(), RadarChartOptions{Frame: f(on)})
		},
		"heat": func(on func(int)) ui.Element {
			return HeatmapChart(heatRows, heatCols, heatValues(), HeatmapChartOptions{Frame: f(on)})
		},
		"cal": func(on func(int)) ui.Element {
			return CalendarHeatmap(year, days, CalendarHeatmapOptions{Frame: f(on)})
		},
		"hist": func(on func(int)) ui.Element { return Histogram([]float64{1, 2, 3}, HistogramOptions{Frame: f(on)}) },
		"box":  func(on func(int)) ui.Element { return BoxPlot(boxGroups, BoxPlotOptions{Frame: f(on)}) },
		"fall": func(on func(int)) ui.Element {
			return WaterfallChart(waterfallSteps, WaterfallChartOptions{Frame: f(on)})
		},
		"funnel": func(on func(int)) ui.Element { return FunnelChart(funnelStages, FunnelChartOptions{Frame: f(on)}) },
		"bullet": func(on func(int)) ui.Element {
			return BulletChart(2.0, BulletChartOptions{Frame: f(on), Target: &target, Bands: []float64{1, 4}})
		},
		"spark": func(on func(int)) ui.Element { return Sparkline(sparkValues, SparklineOptions{Frame: f(on)}) },
		"gauge": func(on func(int)) ui.Element {
			return Gauge(72.0, GaugeOptions{Frame: f(on), Max: 100, Segments: gaugeSegments})
		},
		"tree": func(on func(int)) ui.Element { return Treemap(path, tree, TreemapOptions{Frame: f(on)}) },
		"sun":  func(on func(int)) ui.Element { return Sunburst(path2, tree, SunburstOptions{Frame: f(on)}) },
		"sankey": func(on func(int)) ui.Element {
			return SankeyChart(sankeyNodes, sankeyLinks, SankeyChartOptions{Frame: f(on)})
		},
		"graph": func(on func(int)) ui.Element {
			return NetworkGraph(&graph, graphNodes, graphEdges, NetworkGraphOptions{Frame: f(on)})
		},
		"rt": func(on func(int)) ui.Element {
			return RealtimeChart(rt, buf, RealtimeChartOptions{Frame: f(on), Window: time.Minute})
		},
	}
}

func TestChartsIgnoreInputWhenDisabled(t *testing.T) {
	values, ran := 0, 0
	event := func() { values++ }
	for name, build := range chartBuilders(event) {
		ran++
		values = 0
		h := &chartHarness{disabled: true, build: func(on func(int)) ui.Element { return build(on).OnChange(event) }}
		tt := ui.NewTester(h.view, 560, 480)
		for range 6 {
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeySpace)
		}
		b := h.box(tt)
		tt.Click("Under test")
		tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		if h.point() != -1 || values != 0 {
			t.Errorf("%s: disabled chart took input: point %d, events %d", name, h.point(), values)
		}
	}
	if ran == 0 {
		t.Fatal("no chart ran")
	}
}

func TestChartsEnterAtFirstMark(t *testing.T) {
	ran := 0
	for name, build := range chartBuilders(func() {}) {
		ran++
		h := &chartHarness{build: build}
		tt := ui.NewTester(h.view, 560, 480)
		tabTo(t, tt, "Under test")
		tt.Key(0, ui.KeyRight)
		if h.point() != 0 || chartReadout(tt) == msg2(tt) {
			t.Errorf("%s: first arrow read point %d", name, h.point())
		}
	}
	if ran == 0 {
		t.Fatal("no chart ran")
	}
}

// msg2 is the hint line, read back to tell it from a readout.
func msg2(*ui.Tester) string { return "Focus the chart and use the arrow keys to read values" }

func TestChartsDropTheMarkAsTheyTurnOffOrLoseThePlot(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(ChartFrame) ui.Element{
		"line":  func(f ChartFrame) ui.Element { return LineChart(lineSeries(), LineChartOptions{Frame: f}) },
		"spark": func(f ChartFrame) ui.Element { return Sparkline(sparkValues, SparklineOptions{Frame: f}) },
	} {
		ran++
		off, status := ui.NewSignal(false), ui.NewSignal(data.DataReady)
		point := -1
		var el ui.Element
		tt := ui.NewTester(used(func() {
			ui.Column().Disabled(off.Get).Style(s.Padding(16), s.Width(480)).Children(func() {
				el = build(ChartFrame{Label: "Under test", Status: status.Get, OnPoint: func(i int) { point = i }})
			})
		}), 560, 480)
		hover := func() {
			tabTo(t, tt, "Under test")
			tt.Key(0, ui.KeyHome)
			if point != 0 {
				t.Fatalf("%s: home read point %d", name, point)
			}
		}
		hover()
		status.Set(data.DataLoading)
		tt.Frame()
		if point != -1 {
			t.Errorf("%s: loading chart kept point %d", name, point)
		}
		status.Set(data.DataReady)
		tt.Frame()
		tt.Frame()
		b := el.Bounds()
		tt.MoveTo(ui.Point{X: b.X + 60, Y: b.Y + b.H/2})
		tt.Frame()
		if point < 0 {
			t.Fatalf("%s: pointer read no point", name)
		}
		off.Set(true)
		tt.Frame()
		tt.Frame()
		if point != -1 {
			t.Errorf("%s: disabled chart kept point %d", name, point)
		}
		snaptest.Clean(t, tt)
	}
	if ran == 0 {
		t.Fatal("no chart ran")
	}
}

func TestChartsTakeFixedLegendAndTooltip(t *testing.T) {
	tt := ui.NewTester(used(func() {
		ChartLegend(nil, []ChartLegendItem{{Name: "Pews"}}, ChartLegendOptions{})
		ChartTooltip(func() (float32, float32) { return 10, 10 }, func() []ChartTooltipLine { return []ChartTooltipLine{{Text: "Lauds"}} })
	}), 400, 300)
	snaptest.Clean(t, tt)
}

func TestChartsNameTheNilArgument(t *testing.T) {
	f := ChartFrame{Label: "Nil"}
	path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	filters := ui.NewSignalFunc(map[string][2]float64{}, nil)
	var names func() []string
	var matrix func() [][]float64
	var graph NetworkGraphState
	ran := 0
	for want, build := range map[string]func(){
		`ChordDiagram "Nil" requires non-nil names`:  func() { ChordDiagram(names, [][]float64{}, ChordDiagramOptions{Frame: f}) },
		`ChordDiagram "Nil" requires non-nil matrix`: func() { ChordDiagram([]string{}, matrix, ChordDiagramOptions{Frame: f}) },
		`MarketHeatmap "Nil" requires non-nil root`:  func() { MarketHeatmap(path, nil, MarketHeatmapOptions{Frame: f}) },
		`NetworkGraph "Nil" requires non-nil state`:  func() { NetworkGraph(nil, graphNodes, graphEdges, NetworkGraphOptions{Frame: f}) },
		`NetworkGraph "Nil" requires non-nil nodes`: func() {
			NetworkGraph(&graph, (func() []GraphNode)(nil), graphEdges, NetworkGraphOptions{Frame: f})
		},
		`NetworkGraph "Nil" requires non-nil edges`: func() {
			NetworkGraph(&graph, graphNodes, (func() []GraphEdge)(nil), NetworkGraphOptions{Frame: f})
		},
		`ParallelCoordinates "Nil" requires non-nil rows`: func() { ParallelCoordinates(filters, []string{"a", "b"}, matrix, ParallelCoordinatesOptions{Frame: f}) },
		`PieChart "Nil" requires non-nil slices`:          func() { PieChart((func() []ChartSlice)(nil), PieChartOptions{Frame: f}) },
		`RadarChart "Nil" requires non-nil series`: func() {
			RadarChart(radarAxes, (func() []ChartSeries)(nil), RadarChartOptions{Frame: f})
		},
		`RealtimeChart "Nil" requires non-nil buf`: func() {
			RealtimeChart(ui.NewSignal(RealtimeChartState{}), nil, RealtimeChartOptions{Frame: f, Window: time.Minute})
		},
		`SankeyChart "Nil" requires non-nil nodes`: func() { SankeyChart((func() []SankeyNode)(nil), sankeyLinks, SankeyChartOptions{Frame: f}) },
		`SankeyChart "Nil" requires non-nil links`: func() { SankeyChart(sankeyNodes, (func() []SankeyLink)(nil), SankeyChartOptions{Frame: f}) },
		`Sunburst "Nil" requires non-nil root`:     func() { Sunburst(path, nil, SunburstOptions{Frame: f}) },
		`Treemap "Nil" requires non-nil root`:      func() { Treemap(path, nil, TreemapOptions{Frame: f}) },
		`BoxPlot "Nil" requires non-nil groups`:    func() { BoxPlot((func() []BoxGroup)(nil), BoxPlotOptions{Frame: f}) },
	} {
		ran++
		var got any
		func() {
			defer func() { got = recover() }()
			ui.NewTester(used(build), 200, 200)
		}()
		if !strings.Contains(fmt.Sprint(got), "mujica: "+want) {
			t.Errorf("want %q, got %v", want, got)
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
