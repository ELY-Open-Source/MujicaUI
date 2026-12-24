package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var gaugeSegments = []GaugeSegment{{60, "Calm", GaugeGood}, {85, "Busy", GaugeWarning}, {100, "Crowded", GaugeDanger}}

func TestGaugeReadoutNamesSegment(t *testing.T) {
	gauge := func(full bool) *chartHarness {
		return &chartHarness{build: func(on func(int)) ui.Element {
			return Gauge(72, GaugeOptions{Frame: ChartFrame{Label: "Nave", OnPoint: on}, Max: 100, Unit: "%", Segments: gaugeSegments, Full: full})
		}}
	}
	h := gauge(false)
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Nave")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "72 % · Busy" {
		t.Fatalf("value %q", got)
	}
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "Crowded: 85–100" {
		t.Fatalf("last segment %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	for _, full := range []bool{false, true} {
		h := gauge(full)
		tt := ui.NewTester(h.view, 520, 420)
		b := h.box(tt)
		cx := b.X + b.W/2
		var cy, rad float32
		if full {
			rad = 200/2 - 12
			cy = b.Y + 100
		} else {
			rad = min(b.W/2-12, 200-36)
			cy = b.Y + 8 + rad
		}
		tt.MoveTo(ui.Point{X: cx - rad*0.7, Y: cy - rad*0.6}) // the left of the dial: the first segment
		if got := chartReadout(tt); got != "Calm: 0–60" {
			t.Fatalf("full=%v hover %q", full, got)
		}
	}
}

func TestGaugeBad(t *testing.T) {
	for _, o := range []GaugeOptions{
		{Max: 0},
		{Max: 100, Segments: []GaugeSegment{{50, "a", 0}, {40, "b", 0}}},
		{Max: 100, Segments: []GaugeSegment{{50, "a", 0}}},
	} {
		o.Frame.Label = "x"
		marketsPanic(t, func() { Gauge(0.0, o) })
	}
	marketsPanic(t, func() { Gauge(101.0, GaugeOptions{Frame: ChartFrame{Label: "x"}, Max: 100}) })
}

func TestGaugeFollowsValue(t *testing.T) {
	value := ui.NewSignal(72.0)
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return Gauge(value, GaugeOptions{Frame: ChartFrame{Label: "Nave", OnPoint: on}, Max: 100, Unit: "%", Segments: gaugeSegments})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Nave")
	tt.Key(0, ui.KeyRight)
	value.Set(90)
	tt.Frame()
	if got := chartReadout(tt); got != "90 % · Crowded" {
		t.Fatalf("readout %q", got)
	}
}

func TestGaugeSnapshot(t *testing.T) {
	snapshot(t, "gauge", 560, 300, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Width(256)).Children(func() {
				Gauge(72, GaugeOptions{Frame: ChartFrame{Label: "Half"}, Max: 100, Unit: "%", Segments: gaugeSegments})
			})
			ui.Column().Style(s.Width(256)).Children(func() {
				Gauge(30, GaugeOptions{Frame: ChartFrame{Label: "Full"}, Max: 100, Unit: "%", Segments: gaugeSegments, Full: true})
			})
		})
	})
}
