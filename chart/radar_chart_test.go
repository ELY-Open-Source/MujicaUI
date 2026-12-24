package chart

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var radarAxes = []string{"Voice", "Latin", "Chant", "Organ", "Bells"}

func radarSeries() []ChartSeries {
	return []ChartSeries{
		{Name: "Agnès", Values: []float64{8, 6, 9, 4, 7}},
		{Name: "Clare", Values: []float64{5, 9, 6, 8, 3}},
	}
}

func TestRadarChartReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return RadarChart(radarAxes, radarSeries(), RadarChartOptions{Frame: ChartFrame{Label: "Skills", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Skills")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Latin · Agnès 6 · Clare 9" {
		t.Fatalf("readout %q", got)
	}
	b := h.box(tt)
	cx, cy := b.X+b.W/2, b.Y+38+120+4
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: cx, Y: cy - 60}) // straight up: the first axis
	if got := chartReadout(tt); got != "Voice · Agnès 8 · Clare 5" {
		t.Fatalf("hover %q", got)
	}
	if err := tt.Click("Clare"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: cx, Y: cy - 60})
	if got := chartReadout(tt); got != "Voice · Agnès 8" {
		t.Fatalf("hidden series read: %q", got)
	}
	snaptest.Clean(t, tt)
}

func TestRadarChartBad(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(){
		"two axes": func() {
			RadarChart(radarAxes[:2], []ChartSeries(nil), RadarChartOptions{Frame: ChartFrame{Label: "x"}})
		},
		"negative": func() {
			RadarChart(radarAxes[:3], []ChartSeries{{Name: "a", Values: []float64{1, -1, 2}}}, RadarChartOptions{Frame: ChartFrame{Label: "x"}})
		},
	} {
		t.Run(name, func(t *testing.T) { marketsPanic(t, build) })
		ran++
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestRadarChartSnapshot(t *testing.T) {
	snapshot(t, "radar_chart", 520, 340, func() {
		ui.Column().Style(style.Padding(16)).Children(func() {
			RadarChart(radarAxes, radarSeries(), RadarChartOptions{Frame: ChartFrame{Label: "Skills"}})
		})
	})
}
