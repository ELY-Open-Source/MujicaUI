package chart

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

type chartHarness struct {
	el            ui.Element
	last, changes int
	disabled      bool
	build         func(on func(int)) ui.Element
}

// on is the frame's OnPoint.
func (h *chartHarness) on(i int) { h.last, h.changes = i, h.changes+1 }

// point is the mark read now, -1 for none.
func (h *chartHarness) point() int {
	if h.changes == 0 {
		return -1
	}
	return h.last
}

// box is the chart's committed bounds.
func (h *chartHarness) box(tt *ui.Tester) ui.Rect {
	tt.Frame()
	return h.el.Bounds()
}

func (h *chartHarness) view() {
	core.Use(func() core.Settings { return core.Settings{Mode: core.Light} }, func() {
		ui.Column().Style(s.Padding(16), s.Width(480)).Disabled(h.disabled).Children(func() { h.el = h.build(h.on) })
	})
}

// chartReadout returns the readout line, the text after the plot.
func chartReadout(tt *ui.Tester) string {
	texts := tt.Texts()
	return texts[len(texts)-1]
}

func lineSeries() []ChartSeries {
	return []ChartSeries{
		{Name: "Pews", Values: []float64{3, 5, math.NaN(), 4, 8}},
		{Name: "Candles", Values: []float64{5, 2, 6, 7, 1}},
	}
}

func TestLineChartKeyboardReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return LineChart(lineSeries(), LineChartOptions{Frame: ChartFrame{Label: "Chapel", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	if !strings.Contains(chartReadout(tt), "arrow keys") {
		t.Fatalf("hint %q", chartReadout(tt))
	}
	tabTo(t, tt, "Chapel")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "1 · Pews 5 · Candles 2" || h.point() != 1 || h.changes != 2 {
		t.Fatalf("readout %q point %d changes %d", got, h.point(), h.changes)
	}
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "2 · Pews no value · Candles 6" {
		t.Fatalf("gap readout %q", got)
	}
	if a := tt.Announcements(); len(a) == 0 || a[len(a)-1] != "2 · Pews no value · Candles 6" {
		t.Fatalf("announcements %q", a)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if h.point() != 4 {
		t.Fatalf("End then Right: %d", h.point())
	}
	tt.Key(0, ui.KeyEscape)
	if h.point() != -1 {
		t.Fatalf("Escape kept point %d", h.point())
	}
}

func TestLineChartHoverAndToggle(t *testing.T) {
	var toggled string
	h := &chartHarness{build: func(on func(int)) ui.Element {
		frame := ChartFrame{Label: "Chapel", OnPoint: on, OnToggle: func(name string) { toggled = name }}
		return LineChart(lineSeries(), LineChartOptions{Frame: frame, X: func() []float64 { return []float64{0, 10, 20, 30, 40} }})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	// The plot spans 52..W-12; x 30 is three quarters across.
	px := b.X + 52 + (b.W-64)*0.75
	tt.MoveTo(ui.Point{X: px, Y: b.Y + b.H/2})
	if got := chartReadout(tt); got != "30 · Pews 4 · Candles 7" {
		t.Fatalf("hover readout %q", got)
	}
	if err := tt.Click("Candles"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: px, Y: b.Y + b.H/2})
	if got := chartReadout(tt); got != "30 · Pews 4" || toggled != "Candles" {
		t.Fatalf("hidden series still read: %q toggled %q", got, toggled)
	}
}

func TestLineChartTimeAxisAndStates(t *testing.T) {
	t0 := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	times := []time.Time{t0, t0.Add(time.Hour), t0.Add(2 * time.Hour), t0.Add(3 * time.Hour), t0.Add(4 * time.Hour)}
	status := ui.NewSignal(data.DataReady)
	series := ui.NewSignalFunc(lineSeries(), func(a, b []ChartSeries) bool { return false })
	var heights []float32
	h := &chartHarness{build: func(on func(int)) ui.Element {
		frame := ChartFrame{Label: "Chapel", OnPoint: on, Status: status.Get}
		return LineChart(series, LineChartOptions{Frame: frame, Times: func() []time.Time { return times[:len(series.Get()[0].Values)] }})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Chapel")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); !strings.HasPrefix(got, "2026-10-05 10:00:00 · ") {
		t.Fatalf("time readout %q", got)
	}
	heights = append(heights, h.box(tt).H)
	for _, st := range []data.DataStatus{data.DataLoading, data.DataFailed} {
		status.Set(st)
		tt.Frame()
		heights = append(heights, h.box(tt).H)
	}
	if !tt.HasText("Retry") || heights[0] != heights[1] || heights[1] != heights[2] {
		t.Fatalf("states changed size: %v", heights)
	}
	status.Set(data.DataReady)
	series.Set([]ChartSeries{{Name: "A", Values: []float64{math.NaN()}}})
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatalf("all-missing chart: %q", tt.Texts())
	}
}

func TestLineChartDisabledIgnoresKeys(t *testing.T) {
	h := &chartHarness{disabled: true, build: func(on func(int)) ui.Element {
		return LineChart(lineSeries(), LineChartOptions{Frame: ChartFrame{Label: "Chapel", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	for range 4 {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
	}
	if h.point() != -1 {
		t.Fatalf("disabled chart moved to %d", h.point())
	}
}

func TestLineChartBadOptions(t *testing.T) {
	for name, build := range map[string]func(){
		"lengths": func() {
			LineChart([]ChartSeries{{Name: "a", Values: []float64{1}}, {Name: "b"}}, LineChartOptions{Frame: ChartFrame{Label: "x"}})
		},
		"order": func() {
			LineChart(lineSeries(), LineChartOptions{Frame: ChartFrame{Label: "x"}, X: func() []float64 { return []float64{0, 2, 1, 3, 4} }})
		},
		"no label": func() { LineChart(lineSeries(), LineChartOptions{}) },
		"duplicate": func() {
			LineChart([]ChartSeries{{Name: "a"}, {Name: "a"}}, LineChartOptions{Frame: ChartFrame{Label: "x"}})
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.NewTester(used(build), 300, 300)
		}()
	}
}

func TestLineChartLarge(t *testing.T) {
	vals := make([]float64, 100_000)
	for i := range vals {
		vals[i] = math.Sin(float64(i) / 500)
	}
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return LineChart([]ChartSeries{{Name: "Wave", Values: vals}}, LineChartOptions{Frame: ChartFrame{Label: "Tide", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Tide")
	tt.Key(0, ui.KeyEnd)
	if h.point() != 99_999 || !strings.HasPrefix(chartReadout(tt), "99999 · Wave ") {
		t.Fatalf("End: %d %q", h.point(), chartReadout(tt))
	}
}

func TestLineChartSnapshot(t *testing.T) {
	snapshot(t, "line_chart", 520, 340, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			LineChart(lineSeries(), LineChartOptions{Frame: ChartFrame{Label: "Chapel", Height: 240}})
		})
	})
}
