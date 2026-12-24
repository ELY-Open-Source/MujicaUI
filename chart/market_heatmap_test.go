package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func heatPath() *ui.Signal[[]string] {
	return ui.NewSignalFunc([]string(nil), func(a, b []string) bool { return false })
}

func TestMarketHeatmapAreaDrillAndKeys(t *testing.T) {
	root := mktHeat()
	path := heatPath()
	changes := 0
	var el ui.Element
	tt := snaptest.Open(t, 640, 400, core.Settings{}, ui.TesterOptions{}, func() {
		el = MarketHeatmap(path, func() HeatNode { return root }, MarketHeatmapOptions{Frame: ChartFrame{Label: "Market"}}).
			OnChange(func() { changes++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if !tt.HasText("Technology · up +1.18% · 8,000 · Enter opens") {
		t.Fatalf("readout %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if got := path.Peek(); len(got) != 1 || got[0] != "Technology" || changes != 1 {
		t.Fatalf("path %v changes %d", got, changes)
	}
	tt.Key(0, ui.KeyBackspace)
	if len(path.Peek()) != 0 || changes != 2 {
		t.Fatalf("back %v changes %d", path.Peek(), changes)
	}
	if !el.Valid() {
		t.Fatal("element missing")
	}
	if root.total() != 9830 {
		t.Fatalf("cap %v", root.total())
	}
	path.Set([]string{"Energy"})
	tt.Frame()
	if !tt.HasText("Energy") || changes != 2 {
		t.Fatalf("set from outside: %q changes %d", tt.Texts(), changes)
	}
	marketsPanic(t, func() {
		MarketHeatmap(heatPath(), func() HeatNode { return HeatNode{Name: "Bad", Cap: -1} }, MarketHeatmapOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestMarketHeatmapSnapshot(t *testing.T) {
	path := heatPath()
	snapshot(t, "market_heatmap", 640, 400, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			MarketHeatmap(path, mktHeat, MarketHeatmapOptions{Frame: ChartFrame{Label: "S&P 500", Height: 280}})
		})
	})
}
