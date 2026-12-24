package chart

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestChartCrosshairSnapsAndFollowsKeys(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element { return partsChart(noteSignal(), true, on) }}
	tt := ui.NewTester(h.view, 520, 420)
	b := h.box(tt)
	plot := ChartInset(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: 240}, 52, 26)
	// Point 1 is ten DIPs from the pointer.
	px, py := plot.X+plot.W/2, plot.Y+plot.H*0.2
	tt.MoveTo(ui.Point{X: px + 10, Y: py - 6})
	if h.point() != 1 || chartReadout(tt) != "x 5 · y 80" {
		t.Fatalf("snap: point %d %q", h.point(), chartReadout(tt))
	}
	if !crosshairAt(tt, int(px), int(plot.Y+plot.H-2)) {
		t.Fatal("vertical line does not pass through the snapped point")
	}
	tt.MoveTo(ui.Point{X: px + 60, Y: py + 60})
	if h.point() != -1 {
		t.Fatalf("snapped from too far: %d", h.point())
	}
	tabTo(t, tt, "Parts")
	tt.Key(0, ui.KeyEnd)
	if !crosshairAt(tt, int(plot.X+plot.W*0.8), int(plot.Y+plot.H-2)) {
		t.Fatal("keyboard point has no crosshair")
	}
}

// crosshairAt checks a crosshair pixel.
func crosshairAt(tt *ui.Tester, x, y int) bool {
	want := toRGBA(theme.Light().TextMuted)
	for dx := -1; dx <= 1; dx++ {
		if color.RGBAModel.Convert(tt.Image().At(x+dx, y)).(color.RGBA) == want {
			return true
		}
	}
	return false
}

func TestChartCrosshairBad(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic without axes")
		}
	}()
	ui.NewTester(used(func() { ChartCrosshair(ChartCrosshairOptions{}) }), 100, 100)
}

func TestChartCrosshairSnapshot(t *testing.T) {
	snapshot(t, "chart_crosshair", 420, 240, func() {
		x := ChartAxis(ChartAxisOptions{Min: 0, Max: 10})
		y := ChartAxis(ChartAxisOptions{Side: SideLeft, Min: 0, Max: 100})
		hair := ChartCrosshair(ChartCrosshairOptions{X: &x, Y: &y})
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			plot := ui.Rect{X: r.X + 48, Y: r.Y + 16, W: r.W - 64, H: r.H - 48}
			x.Draw(p, plot)
			y.Draw(p, plot)
			hair.Draw(p, plot, x.Map(plot, 6.5), y.Map(plot, 42))
		})
	})
}

func TestChartCrosshairDisablesFocusedReadout(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element { return partsChart(noteSignal(), true, on) }}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Parts")
	tt.Key(0, ui.KeyRight)
	h.el.Disabled(true)
	tt.Frame()
	if h.point() != -1 {
		t.Fatalf("disabled readout %d", h.point())
	}
}

func TestChartCrosshairFiniteReach(t *testing.T) {
	charts2MustPanic(t, func() {
		a := ChartAxis(ChartAxisOptions{Max: 1})
		ChartCrosshair(ChartCrosshairOptions{X: &a, Reach: float32(math.NaN())})
	})
}
