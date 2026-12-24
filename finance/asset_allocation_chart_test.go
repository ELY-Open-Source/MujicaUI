package finance

import (
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func allocationFrame(label string) AssetAllocationChartOptions {
	return AssetAllocationChartOptions{Frame: chart.ChartFrame{Label: label}}
}

func TestAssetAllocationChartWeightsDriftAndKeys(t *testing.T) {
	items := ui.NewSignalFunc([]AllocationItem{{"s", "Stocks", 60, 50}, {"b", "Bonds", 30, 40}, {"c", "Cash", 10, 10}}, nil)
	point := -1
	tt := chatTester(t, 960, 420, func() {
		opts := allocationFrame("Allocation")
		opts.Frame.OnPoint = func(i int) { point = i }
		AssetAllocationChart(items, opts)
	})
	if !tt.HasText("60.0%") || !tt.HasText("+10.0 pt") || !tt.HasText("−10.0 pt") || !tt.HasText("Over") || !tt.HasText("Under") {
		t.Fatalf("weights %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if point != 0 {
		t.Fatalf("point %d", point)
	}
	tt.Key(0, ui.KeyEnd)
	if point != 2 {
		t.Fatalf("point %d", point)
	}
	items.Set([]AllocationItem{{"s", "Stocks", 50, 50}, {"b", "Bonds", 40, 40}, {"c", "Cash", 10, 10}})
	tt.Frame()
	if !tt.HasText("50.0%") || tt.HasText("Over") || tt.HasText("Under") || !tt.HasText("+0.0 pt") && !tt.HasText("0.0 pt") {
		t.Fatalf("followed %q", tt.Texts())
	}
	marketsPanic(t, func() { AssetAllocationChart([]AllocationItem{{"x", "Bad", 1, 101}}, allocationFrame("x")) })
}

func TestAssetAllocationChartSnapshot(t *testing.T) {
	snapshot(t, "asset_allocation_chart", 760, 380, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			AssetAllocationChart([]AllocationItem{{"s", "Stocks", 62000, 55}, {"b", "Bonds", 25000, 30}, {"c", "Cash", 8000, 10}, {"g", "Gold", 5000, 5}}, allocationFrame("Allocation"))
		})
	})
}

func TestAssetAllocationChartMergedMarkers(t *testing.T) {
	items := []AllocationItem{{"a", "Tiny A", 0.1, 0}, {"b", "Tiny B", 0.1, 0}, {"s", "Stocks", 99.8, 0}}
	tt := chatTester(t, 960, 420, func() { AssetAllocationChart(items, allocationFrame("Allocation")) })
	r, _ := tt.Find("99.8%")
	asset, _ := tt.Find("Asset")
	want := internal.Palette(theme.Light())[0]
	found := false
	img := tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(asset.X); x < int(r.X); x++ {
			pixel := img.RGBAAt(x, y)
			if pixel.R == want.R && pixel.G == want.G && pixel.B == want.B {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("Stocks list marker differs from its donut marker")
	}
}

func TestAssetAllocationChartStates(t *testing.T) {
	for _, status := range []data.DataStatus{data.DataLoading, data.DataFailed} {
		retried := false
		opts := allocationFrame("Chart")
		opts.Frame.Height = 180
		opts.Frame.Status = func() data.DataStatus { return status }
		opts.Frame.Error = func() string { return "Caller failed" }
		opts.Frame.OnRetry = func() { retried = true }
		tt := chatTester(t, 960, 420, func() { AssetAllocationChart([]AllocationItem{{"s", "Stocks", 1, 100}}, opts) })
		if status == data.DataFailed {
			_ = tt.Click("Retry")
			if !retried {
				t.Fatal("retry missing")
			}
		} else if !strings.Contains(strings.Join(tt.Texts(), "|"), "Loading") {
			t.Fatalf("loading %q", tt.Texts())
		}
	}
}

func TestAssetAllocationChartLarge(t *testing.T) {
	items := make([]AllocationItem, 100000)
	for i := range items {
		items[i] = AllocationItem{ID: strconv.Itoa(i), Name: "Asset " + strconv.Itoa(i), Value: 1}
	}
	tt := chatTester(t, 960, 600, func() { AssetAllocationChart(items, allocationFrame("Large")) })
	if len(tt.Texts()) > 300 {
		t.Fatalf("built %d texts", len(tt.Texts()))
	}
}
