package chart

import (
	"bytes"
	"maps"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func legendItems() []ChartLegendItem {
	pal := internal.Palette(theme.Light())
	var out []ChartLegendItem
	for i, n := range []string{"Matins", "Lauds", "Prime", "Terce", "Sext"} {
		out = append(out, ChartLegendItem{Name: n, Color: pal[i], Shape: i})
	}
	return out
}

func hiddenSignal(m map[string]bool) *ui.Signal[map[string]bool] {
	return ui.NewSignalFunc(m, maps.Equal[map[string]bool, map[string]bool])
}

func TestChartLegendToggleKeyboard(t *testing.T) {
	hidden := hiddenSignal(map[string]bool{})
	var toggled []string
	changes := 0
	tt := ui.NewTester(used(func() {
		o := ChartLegendOptions{OnToggle: func(name string) { toggled = append(toggled, name) }}
		ChartLegend(hidden, legendItems(), o).OnChange(func() { changes++ })
	}), 500, 200)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Matins") {
		t.Fatal("Tab did not enter the legend")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if !hidden.Peek()["Prime"] || len(toggled) != 1 || toggled[0] != "Prime" || changes != 1 {
		t.Fatalf("arrows and Space: hidden %v toggled %v changes %d", hidden.Peek(), toggled, changes)
	}
	if err := tt.Click("Prime"); err != nil || hidden.Peek()["Prime"] {
		t.Fatalf("click did not show Prime again: %v", hidden.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Lauds") || tt.Focused("Sext") {
		t.Fatal("legend entries are more than one Tab stop")
	}
	before := encode(t, tt.Image())
	hidden.Set(map[string]bool{"Lauds": true})
	tt.Frame()
	tt.Advance(time.Second)
	if bytes.Equal(before, encode(t, tt.Image())) || changes != 2 {
		t.Fatalf("outside set not shown, or reported: %d", changes)
	}
}

func TestChartLegendFoldAndStatic(t *testing.T) {
	tt := ui.NewTester(used(func() {
		ChartLegend(nil, legendItems(), ChartLegendOptions{Vertical: true, MaxItems: 2})
	}), 500, 400)
	if tt.HasText("Prime") || !tt.HasText("+3 more") {
		t.Fatalf("fold: %q", tt.Texts())
	}
	a, _ := tt.Find("Matins")
	b, _ := tt.Find("Lauds")
	if b.Y <= a.Y || b.X != a.X {
		t.Fatalf("vertical layout %v %v", a, b)
	}
	if err := tt.Click("+3 more"); err != nil || !tt.HasText("Sext") || !tt.HasText("Show fewer") {
		t.Fatalf("unfold: %v %q", err, tt.Texts())
	}
	if _, ok := tt.Find("Matins"); !ok || tt.Focused("Matins") {
		t.Fatal("static legend took focus")
	}
}

func TestChartLegendBad(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for duplicate names")
		}
	}()
	ui.NewTester(used(func() {
		ChartLegend(nil, []ChartLegendItem{{Name: "a"}, {Name: "a"}}, ChartLegendOptions{})
	}), 100, 100)
}

func TestChartLegendSnapshot(t *testing.T) {
	snapshot(t, "chart_legend", 520, 120, func() {
		hidden := hiddenSignal(map[string]bool{"Lauds": true})
		items := func() []ChartLegendItem {
			out, pal := legendItems(), internal.Palette(core.Resolved())
			for i := range out {
				out[i].Color = pal[i]
			}
			return out
		}
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ChartLegend(hidden, items, ChartLegendOptions{})
			ChartLegend(nil, items, ChartLegendOptions{MaxItems: 3})
		})
	})
}

func TestChartLegendDisabledAndExpansionEvents(t *testing.T) {
	hidden := hiddenSignal(map[string]bool{})
	disabled := ui.NewSignal(false)
	events := 0
	tt := ui.NewTester(used(func() {
		ui.Column().Disabled(disabled).Children(func() {
			ChartLegend(hidden, legendItems(), ChartLegendOptions{MaxItems: 2, OnExpand: func(bool) { events++ }})
		})
	}), 500, 200)
	if err := tt.Click("+3 more"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if events != 1 || !tt.HasText("Sext") {
		t.Fatalf("expansion events %d", events)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Matins")
	_ = tt.Click("Show fewer")
	tt.Key(0, ui.KeySpace)
	if hidden.Peek()["Matins"] || events != 1 || !tt.HasText("Sext") {
		t.Fatalf("disabled legend %v events %d", hidden.Peek(), events)
	}
}
