package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBulletChartReadout(t *testing.T) {
	target := 250.0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return BulletChart(270, BulletChartOptions{Frame: ChartFrame{Label: "Alms", OnPoint: on}, Target: &target, Bands: []float64{150, 225, 300}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Alms")
	want := []string{"Actual 270", "Target 250", "Range 1: 0–150", "Range 2: 150–225", "Range 3: 225–300"}
	for i, w := range want {
		tt.Key(0, ui.KeyRight)
		if got := chartReadout(tt); got != w {
			t.Fatalf("mark %d %q, want %q", i, got, w)
		}
	}
	tt.Key(0, ui.KeyEscape)
	b := h.box(tt)
	plotW := b.W - 24
	tt.MoveTo(ui.Point{X: b.X + 8 + plotW*0.1, Y: b.Y + 6 + 21}) // band 1, inside the value bar
	if got := chartReadout(tt); got != "Actual 270" {
		t.Fatalf("hover bar %q", got)
	}
	tt.MoveTo(ui.Point{X: b.X + 8 + plotW*0.1, Y: b.Y + 8}) // band 1, above the bar
	if got := chartReadout(tt); got != "Range 1: 0–150" {
		t.Fatalf("hover band %q", got)
	}
}

func TestBulletChartVerticalAndBad(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return BulletChart(40, BulletChartOptions{Frame: ChartFrame{Label: "Alms", Height: 200}, Vertical: true, Max: 100})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + 8 + 184*0.8}) // low on the scale: inside the bar
	if got := chartReadout(tt); got != "Actual 40" {
		t.Fatalf("vertical hover %q", got)
	}
	marketsPanic(t, func() {
		BulletChart(1, BulletChartOptions{Frame: ChartFrame{Label: "x"}, Bands: []float64{5, 2}})
	})
}

func TestBulletChartSnapshot(t *testing.T) {
	target := 250.0
	snapshot(t, "bullet_chart", 520, 300, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Width(360)).Children(func() {
				BulletChart(270, BulletChartOptions{Frame: ChartFrame{Label: "Alms"}, Target: &target, Bands: []float64{150, 225, 300}})
			})
			ui.Column().Style(s.Width(100)).Children(func() {
				BulletChart(40, BulletChartOptions{Frame: ChartFrame{Label: "Oil", Height: 200}, Vertical: true, Target: &[]float64{70}[0], Bands: []float64{50, 80, 100}})
			})
		})
	})
}

func TestBulletChartFollowsValue(t *testing.T) {
	value := ui.NewSignal(40.0)
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return BulletChart(value, BulletChartOptions{Frame: ChartFrame{Label: "Alms", OnPoint: on}, Max: 100})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Alms")
	tt.Key(0, ui.KeyRight)
	value.Set(70)
	tt.Frame()
	if got := chartReadout(tt); got != "Actual 70" {
		t.Fatalf("readout %q", got)
	}
}
