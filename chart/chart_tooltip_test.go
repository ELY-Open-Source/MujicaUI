package chart

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tooltipBox spans the pixels of the panel's edge color, the only thing the view draws.
func tooltipBox(tt *ui.Tester) ui.Rect {
	tt.Advance(time.Second)
	img := tt.Image()
	want := toRGBA(theme.Light().Border)
	box := image.Rectangle{}
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if color.RGBAModel.Convert(img.At(x, y)).(color.RGBA) == want {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return ui.Rect{X: float32(box.Min.X), Y: float32(box.Min.Y), W: float32(box.Dx()), H: float32(box.Dy())}
}

func TestChartTooltipFlipsAtEdges(t *testing.T) {
	at := ui.NewSignal([2]float32{50, 50})
	tt := ui.NewTester(used(func() {
		ChartTooltip(func() (float32, float32) { p := at.Get(); return p[0], p[1] }, func() []ChartTooltipLine {
			return []ChartTooltipLine{{Text: "Lauds"}, {Text: "Pews 5", Color: theme.Light().Info, Shape: 1}}
		})
	}), 400, 300)
	if tip := tooltipBox(tt); tip.X != 62 || tip.Y != 62 || tip.W < 40 {
		t.Fatalf("tooltip at %v", tip)
	}
	at.Set([2]float32{395, 295})
	tt.Frame()
	if tip := tooltipBox(tt); tip.W < 40 || tip.X+tip.W > 395-12+0.5 || tip.Y+tip.H > 295-12+0.5 {
		t.Fatalf("tooltip did not flip: %v", tip)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic without lines")
		}
	}()
	ui.NewTester(used(func() { ChartTooltip(func() (float32, float32) { return 0, 0 }, nil) }), 100, 100)
}

func TestChartTooltipFollowsFocusAndPointer(t *testing.T) {
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return LineChart(lineSeries(), LineChartOptions{Frame: ChartFrame{Label: "Chapel", OnPoint: on}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tabTo(t, tt, "Chapel")
	tt.Key(0, ui.KeyEnd)
	if !tooltipShown(tt) {
		t.Fatal("no tooltip for the keyboard point")
	}
	tt.Key(0, ui.KeyEscape)
	if tooltipShown(tt) {
		t.Fatal("tooltip stayed after Escape")
	}
	b := h.box(tt)
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tooltipShown(tt) {
		t.Fatal("no tooltip under the pointer")
	}
}

// tooltipShown finds Surface runs longer than marker rings.
func tooltipShown(tt *ui.Tester) bool {
	img := tt.Image()
	want := toRGBA(theme.Light().Surface)
	r := img.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		run := 0
		for x := r.Min.X; x < r.Max.X; x++ {
			if color.RGBAModel.Convert(img.At(x, y)).(color.RGBA) == want {
				if run++; run >= 30 {
					return true
				}
			} else {
				run = 0
			}
		}
	}
	return false
}

func TestChartTooltipSnapshot(t *testing.T) {
	snapshot(t, "chart_tooltip", 320, 140, func() {
		ChartTooltip(func() (float32, float32) { return 20, 20 }, func() []ChartTooltipLine {
			pal := internal.Palette(core.Resolved())
			return []ChartTooltipLine{{Text: "Lauds"}, {Text: "Pews 5", Color: pal[0]}, {Text: "Candles 2", Color: pal[1], Shape: 1}}
		})
	})
}

func TestChartTooltipFitsLongContent(t *testing.T) {
	lines := make([]ChartTooltipLine, 40)
	for i := range lines {
		lines[i].Text = "A very long series name that wraps across the tooltip panel"
	}
	tt := ui.NewTester(used(func() {
		ChartTooltip(func() (float32, float32) { return 159, 99 }, func() []ChartTooltipLine { return lines })
	}), 160, 100)
	if b := tooltipBox(tt); b.W == 0 || b.X < 4 || b.Y < 4 || b.X+b.W > 156 || b.Y+b.H > 96 {
		t.Fatalf("tooltip outside window: %v", b)
	}
}
