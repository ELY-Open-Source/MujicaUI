package chart

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

var sparkValues = []float64{3, 5, 4, math.NaN(), 7, 6, 9}

func TestSparklineEndValueAndKeys(t *testing.T) {
	kind := ui.NewSignal(SparklineLine)
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return Sparkline(sparkValues, SparklineOptions{Frame: ChartFrame{Label: "Bells", OnPoint: on}, Kind: kind.Get})
	}}
	tt := ui.NewTester(h.view, 300, 200)
	if got := chartReadout(tt); got != "9" {
		t.Fatalf("end value %q", got)
	}
	r, _ := tt.Find("Bells")
	if r.H < 28 || r.W != 96 {
		t.Fatalf("sparkline box %v", r)
	}
	tabTo(t, tt, "Bells")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "5" || h.point() != 1 {
		t.Fatalf("read %q at %d", got, h.point())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "no value" {
		t.Fatalf("missing %q", got)
	}
	for _, k := range []SparklineKind{SparklineBar, SparklineArea} {
		kind.Set(k)
		tt.Frame()
		tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
		if got := chartReadout(tt); got != "9" || h.point() != 6 {
			t.Fatalf("kind %d hover %q", k, got)
		}
	}
}

func TestSparklineStates(t *testing.T) {
	status := ui.NewSignal(data.DataLoading)
	var vals []float64
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return Sparkline(vals, SparklineOptions{Frame: ChartFrame{Label: "Bells", OnPoint: on, Status: status.Get}})
	}}
	tt := ui.NewTester(h.view, 300, 200)
	status.Set(data.DataFailed)
	tt.Frame()
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	status.Set(data.DataReady)
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatalf("empty %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic without a label")
		}
	}()
	ui.NewTester(used(func() { Sparkline(vals, SparklineOptions{}) }), 100, 100)
}

func TestSparklineSnapshot(t *testing.T) {
	snapshot(t, "sparkline", 420, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
			for _, k := range []SparklineKind{SparklineLine, SparklineBar, SparklineArea} {
				Sparkline(sparkValues, SparklineOptions{Frame: ChartFrame{Label: "Bells"}, Kind: func() SparklineKind { return k }})
			}
		})
	})
}
