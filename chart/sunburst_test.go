package chart

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestSunburstReadoutAndDrill(t *testing.T) {
	path := chartPathSignal()
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return Sunburst(path, chartTree, SunburstOptions{Frame: ChartFrame{Label: "Rooms"}}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 560, 440)
	tabTo(t, tt, "Rooms")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "Library › Psalters · 30 · 34.1%" {
		t.Fatalf("readout %q", got)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if fmt.Sprint(path.Peek()) != "[Library]" || !tt.HasText("Abbey") || values != 1 {
		t.Fatalf("drill %v (%d)", path.Peek(), values)
	}
	if err := tt.Click("Abbey"); err != nil || len(path.Peek()) != 0 || values != 2 {
		t.Fatalf("breadcrumb back: %v %v (%d)", err, path.Peek(), values)
	}
	path.Set([]string{"Library"})
	tt.Frame()
	tabTo(t, tt, "Rooms")
	tt.Key(0, ui.KeyHome)
	if got := chartReadout(tt); got != "Psalters · 30 · 75.0%" || values != 2 {
		t.Fatalf("set from outside %q (%d)", got, values)
	}
	path.Set(nil)
	tt.Frame()
	b := h.box(tt)
	plotTop := b.Y + b.H - 20 - 8 - 240
	cx, cy := b.X+b.W/2, plotTop+120
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: cx + 50, Y: cy - 30}) // inner ring, upper right: Library
	if got := chartReadout(tt); got != "Library · 40 · 45.5% · Enter opens" {
		t.Fatalf("hover %q", got)
	}
	tt.MoveTo(ui.Point{X: cx - 48*0.866, Y: cy - 48*0.5}) // inner ring at 300°: Garden spans 266°–348°
	if got := chartReadout(tt); got != "Garden · 20 · 22.7% · Enter opens" {
		t.Fatalf("hover at 300° %q", got)
	}
	snaptest.Clean(t, tt)
}

func TestSunburstBad(t *testing.T) {
	twins := func() ChartNode {
		return ChartNode{Name: "r", Children: []ChartNode{{Name: "a", Value: 1}, {Name: "a", Value: 2}}}
	}
	marketsPanic(t, func() {
		Sunburst(chartPathSignal(), twins, SunburstOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestSunburstSnapshot(t *testing.T) {
	snapshot(t, "sunburst", 560, 360, func() {
		path := chartPathSignal()
		ui.Column().Style(style.Padding(16)).Children(func() {
			Sunburst(path, chartTree, SunburstOptions{Frame: ChartFrame{Label: "Rooms", Height: 260}})
		})
	})
}
