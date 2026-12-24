package chart

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var sparkBarValues = []float64{3, -2, 4, 1, -3}

func TestSparkBarWidthAndColors(t *testing.T) {
	values := sparkBarValues
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return SparkBar(values, SparkBarOptions{Frame: ChartFrame{Label: "Alms", OnPoint: on}, BarWidth: 10})
	}}
	tt := ui.NewTester(h.view, 300, 200)
	r, _ := tt.Find("Alms")
	if r.W != 5*11+6 || chartReadout(tt) != "-3" {
		t.Fatalf("box %v readout %q", r, chartReadout(tt))
	}
	k := theme.Light()
	at := func(i int, below bool) color.RGBA {
		x := r.X + 3 + (r.W-6)*float32(i)/4
		y := r.Y + r.H*0.3
		if below {
			y = r.Y + r.H*0.65
		}
		return color.RGBAModel.Convert(tt.Image().At(int(x), int(y))).(color.RGBA)
	}
	if at(4, true) != toRGBA(k.Danger) || at(0, false) != toRGBA(k.TextMuted) {
		t.Fatalf("last fall %v, first rise %v", at(4, true), at(0, false))
	}
	tabTo(t, tt, "Alms")
	tt.Key(0, ui.KeyHome)
	if chartReadout(tt) != "3" || at(0, false) != toRGBA(internal.Palette(k)[0]) {
		t.Fatalf("read bar not highlighted: %q", chartReadout(tt))
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a negative width")
		}
	}()
	ui.NewTester(used(func() {
		SparkBar(values, SparkBarOptions{Frame: ChartFrame{Label: "x"}, BarWidth: -1})
	}), 100, 100)
}

func TestSparkBarSnapshot(t *testing.T) {
	snapshot(t, "spark_bar", 360, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
			SparkBar(sparkBarValues, SparkBarOptions{Frame: ChartFrame{Label: "Alms"}})
			SparkBar([]float64{1, 3, 2, 5, 4, 6, 8}, SparkBarOptions{Frame: ChartFrame{Label: "Bells"}, BarWidth: 8})
		})
	})
}

func TestSparkBarShrinkingAndDisabled(t *testing.T) {
	values := ui.NewSignalFunc([]float64{1, 2, 3, 4}, func(a, b []float64) bool { return false })
	disabled := ui.NewSignal(false)
	point := -1
	tt := ui.NewTester(used(func() {
		ui.Column().Disabled(disabled).Children(func() {
			SparkBar(values, SparkBarOptions{Frame: ChartFrame{Label: "Bars", OnPoint: func(i int) { point = i }}})
		})
	}), 320, 100)
	tabTo(t, tt, "Bars")
	tt.Key(0, ui.KeyEnd)
	values.Set([]float64{7})
	tt.Frame()
	if point != 0 || !tt.HasText("7") {
		t.Fatalf("shortened data: point %d, text %q", point, tt.Texts())
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if point != -1 {
		t.Fatalf("disabled point %d", point)
	}
}

func TestSparkBarLargeData(t *testing.T) {
	values := make([]float64, 100_000)
	for i := range values {
		values[i] = float64(i%17 - 8)
	}
	tt := ui.NewTester(used(func() { SparkBar(values, SparkBarOptions{Frame: ChartFrame{Label: "Large bars"}}) }), 320, 100)
	tt.Frame()
	r, _ := tt.Find("Large bars")
	if r.W > 320 {
		t.Fatalf("unbounded plot width %v", r.W)
	}
	tabTo(t, tt, "Large bars")
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("-3") {
		t.Fatalf("last value %q", tt.Texts())
	}
}

func TestSparkBarFiniteWidthAndStates(t *testing.T) {
	charts2MustPanicView(t, func() {
		SparkBar([]float64{1}, SparkBarOptions{Frame: ChartFrame{Label: "Bars"}, BarWidth: float32(math.Inf(1))})
	})
	status := ui.NewSignal(data.DataReady)
	retries := 0
	tt := ui.NewTester(used(func() {
		SparkBar([]float64{2, -1, 3}, SparkBarOptions{Frame: ChartFrame{Label: "Bars", Status: status.Get, Height: 40, OnRetry: func() { retries++ }}})
	}), 320, 100)
	ready, _ := tt.Find("Bars")
	status.Set(data.DataFailed)
	tt.Frame()
	if err := tt.Click("Retry"); err != nil || retries != 1 {
		t.Fatalf("retry %v count %d", err, retries)
	}
	status.Set(data.DataLoading)
	tt.Frame()
	if ready.W != 28 || ready.H != 40 {
		t.Fatalf("ready plot %v", ready)
	}
	status.Set(data.DataReady)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 319, Y: 99})
	tabTo(t, tt, "Bars")
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("3") {
		t.Fatalf("restored data %q", tt.Texts())
	}
}

func TestSparkBarMinimumHitWidth(t *testing.T) {
	for _, values := range [][]float64{nil, {1}} {
		var box ui.Element
		tt := ui.NewTester(used(func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() { box = SparkBar(values, SparkBarOptions{Frame: ChartFrame{Label: "Bars"}}) })
		}), 200, 100)
		tt.Frame()
		if box.Bounds().W < 28 {
			t.Fatalf("hit width %v", box.Bounds().W)
		}
	}
}

func charts2MustPanicView(t *testing.T, view func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("invalid options accepted")
		}
	}()
	ui.NewTester(used(view), 300, 200)
}
