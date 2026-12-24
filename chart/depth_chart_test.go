package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func sampleBook() ([]DepthLevel, []DepthLevel) {
	var bids, asks []DepthLevel
	for i := range 12 {
		bids = append(bids, DepthLevel{Price: 99.9 - float64(i)*0.1, Size: float64(10 + i*3)})
		asks = append(asks, DepthLevel{Price: 100.1 + float64(i)*0.1, Size: float64(8 + i*4)})
	}
	return bids, asks
}

func TestDepthChartCumulativeAndKeyboard(t *testing.T) {
	bids, asks := sampleBook()
	d := depthBuild(bids, asks)
	if d.mid != 100 || d.total[0] != 10 || d.total[1] != 23 || d.total[12] != 8 || d.total[13] != 20 {
		t.Fatalf("cumulative %+v", d.total[:14])
	}
	point := -1
	tt := snaptest.Open(t, 700, 360, core.Settings{}, ui.TesterOptions{}, func() {
		DepthChart(bids, asks, DepthChartOptions{Frame: ChartFrame{Label: "Depth", OnPoint: func(i int) { point = i }}})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight) // the best bid first
	if point != 0 || !tt.HasText("Bid 99.90 · cumulative 10 · Mid 100.00") {
		t.Fatalf("first level %d %q", point, tt.Texts())
	}
	tt.Key(0, ui.KeyLeft) // outward to lower bids
	if point != 1 || !tt.HasText("Bid 99.80 · cumulative 23") {
		t.Fatalf("lower bid %d %q", point, tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if point != 12 || !tt.HasText("Ask 100.10 · cumulative 8") {
		t.Fatalf("crossing to asks %d %q", point, tt.Texts())
	}
	for name, book := range map[string][2][]DepthLevel{
		"bid order": {{{Price: 1, Size: 1}, {Price: 2, Size: 1}}, nil},
		"crossed":   {{{Price: 5, Size: 1}}, {{Price: 4, Size: 1}}},
		"size":      {nil, {{Price: 4, Size: 0}}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			depthBuild(book[0], book[1])
		}()
	}
}

func TestDepthChartSnapshot(t *testing.T) {
	bids, asks := sampleBook()
	snapshot(t, "depth_chart", 640, 320, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			DepthChart(bids, asks, DepthChartOptions{Frame: ChartFrame{Label: "Depth", Height: 240}})
		})
	})
}

func TestDepthChartFollowsBook(t *testing.T) {
	bids, asks := sampleBook()
	list := ui.NewSignalFunc(bids, func(a, b []DepthLevel) bool { return false })
	tt := snaptest.Open(t, 700, 360, core.Settings{}, ui.TesterOptions{}, func() {
		DepthChart(list, asks, DepthChartOptions{Frame: ChartFrame{Label: "Depth"}})
	})
	list.Set(nil)
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatalf("emptied book %q", tt.Texts())
	}
}

func TestDepthChartLargeDataBounded(t *testing.T) {
	bids, asks := make([]DepthLevel, 100000), make([]DepthLevel, 100000)
	for i := range bids {
		bids[i] = DepthLevel{100 - float64(i)*0.0001, 1}
		asks[i] = DepthLevel{101 + float64(i)*0.0001, 2}
	}
	drawn, point := 0, -1
	tt := snaptest.Open(t, 640, 340, core.Settings{}, ui.TesterOptions{}, func() {
		ch := NewChart(ChartFrame{Label: "Depth", OnPoint: func(i int) { point = i }})
		ch.Build(depthSpec(ch, func() []DepthLevel { return bids }, func() []DepthLevel { return asks }, 2, &drawn))
	})
	tt.Image()
	if drawn <= 0 || drawn > 4*640+8 {
		t.Fatalf("painted %d depth vertices", drawn)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 199999 {
		t.Fatalf("last point %d", point)
	}
}
