package finance

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestMarketsAncestorDisabled(t *testing.T) {
	read := ui.NewSignalFunc(map[string]bool{}, maps.Equal[map[string]bool, map[string]bool])
	disabled := ui.NewSignal(false)
	opened := ""
	items := []NewsItem{{ID: "a", Title: "Alpha", Source: "Wire", Time: mktNow}, {ID: "b", Title: "Beta", Source: "Wire", Time: mktNow}}
	tt := chatTester(t, 640, 400, func() {
		ui.Column().Style(s.Height(360)).Disabled(disabled).Children(func() {
			NewsFeed(read, items, NewsFeedOptions{Today: core.DateOf(mktNow), OnOpen: func(id string) { opened = id }})
		})
	})
	_ = tt.Click("Alpha")
	opened = ""
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if read.Peek()["b"] || opened != "" {
		t.Fatal("ancestor-disabled feed changed reads")
	}
}

func TestSymbolSearchLarge(t *testing.T) {
	rows := make([]MarketSymbol, 100000)
	for i := range rows {
		rows[i] = MarketSymbol{ID: fmt.Sprint(i), Code: data.StatisticFormat(float64(i), 0), Name: "Company"}
	}
	tt := chatTester(t, 640, 400, func() {
		SymbolSearch(ui.NewSignal("company"), rows, func(MarketSymbol) {}, SymbolSearchOptions{})
	})
	if n := len(tt.Texts()); n == 0 || n > 200 {
		t.Fatalf("built %d texts", n)
	}
}

func TestMarketsLargeViews(t *testing.T) {
	const n = 100000
	ran := 0
	news := make([]NewsItem, n)
	econ := make([]EconomicEvent, n)
	earn := make([]EarningsEvent, n)
	rows := make([]ScreenerRow, n)
	strikes := make([]OptionStrike, n)
	for i := range n {
		id := fmt.Sprint(i)
		news[i] = NewsItem{ID: id, Title: "Headline " + id, Time: mktNow}
		econ[i] = EconomicEvent{ID: id, Country: "US", Title: "Event " + id, Importance: 3}
		earn[i] = EarningsEvent{ID: id, Symbol: "S" + id}
		rows[i] = ScreenerRow{ID: id, Symbol: "S" + id, Values: map[string]float64{"pe": 10}}
		strikes[i] = OptionStrike{Strike: float64(i)}
	}
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"news", func() {
			NewsFeed(ui.NewSignalFunc(map[string]bool{}, maps.Equal[map[string]bool, map[string]bool]), news, NewsFeedOptions{}).Style(s.Height(350))
		}},
		{"economic", func() {
			EconomicCalendar(ui.NewSignalFunc([]string(nil), slices.Equal[[]string]), ui.NewSignal(0), ui.NewSignal(""), econ, EconomicCalendarOptions{}).Style(s.Height(350))
		}},
		{"earnings", func() {
			EarningsCalendar(ui.NewSignal(""), earn, EarningsCalendarOptions{}).Style(s.Height(350))
		}},
		{"screener", func() {
			Screener(ui.NewSignalFunc([]ScreenerCondition(nil), slices.Equal[[]ScreenerCondition]), []ScreenerField{{ID: "pe", Label: "P/E"}}, rows, ScreenerOptions{}).Style(s.Height(350))
		}},
		{"chain", func() {
			OptionChain(ui.NewSignal(OptionChainState{}), []string{"Oct"}, strikes, OptionChainOptions{Spot: func() float64 { return 50000 }}).Style(s.Height(350))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := chatTester(t, 960, 400, tc.view)
			tt.Frame()
			if count := len(tt.Texts()); count == 0 || count > 300 {
				t.Fatalf("built %d texts", count)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestMarketHeatmapLargeGeometry(t *testing.T) {
	m := chart.MarketHeatMemo{}
	for i := range 100000 {
		m.Tiles = append(m.Tiles, chart.MarketHeatTile{Name: fmt.Sprint(i), Cap: 1, Change: 1})
		m.Caps = append(m.Caps, 1)
	}
	m.Layout(m.Caps, ui.Rect{W: 640, H: 240})
	if count := len(m.Visible) + len(m.Small); count > 640*240/16+640/4+240/4 {
		t.Fatalf("built %d marks", count)
	}
	if len(m.Rects) != 100000 {
		t.Fatalf("keyboard points %d", len(m.Rects))
	}
	first := &m.Rects[0]
	m.Layout(m.Caps, ui.Rect{W: 640, H: 240})
	if first != &m.Rects[0] {
		t.Fatal("idle layout recomputed")
	}
}
func TestMarketsPaletteContrast(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		for i, col := range internal.Palette(k) {
			if ratio := theme.Contrast(col, k.Surface); ratio < 3 {
				t.Fatalf("color %d ratio %v", i, ratio)
			}
		}
	}
}
func TestMarketsChartStatesAndDisabled(t *testing.T) {
	ran := 0
	for _, name := range []string{"payoff", "heatmap", "allocation", "performance"} {
		t.Run(name, func(t *testing.T) {
			ran++
			for _, status := range []data.DataStatus{data.DataLoading, data.DataFailed} {
				retry := false
				frame := chart.ChartFrame{Label: "Chart", Height: 180, Status: func() data.DataStatus { return status },
					Error: func() string { return "Caller failed" }, OnRetry: func() { retry = true }}
				tt := chatTester(t, 960, 420, func() {
					switch name {
					case "payoff":
						PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: frame})
					case "heatmap":
						chart.MarketHeatmap(ui.NewSignalFunc([]string(nil), slices.Equal[[]string]), mktHeat, chart.MarketHeatmapOptions{Frame: frame})
					case "allocation":
						AssetAllocationChart([]AllocationItem{{ID: "s", Name: "Stocks", Value: 1, Target: 100}}, AssetAllocationChartOptions{Frame: frame})
					case "performance":
						PerformanceChart([]float64{100, 110}, PerformanceChartOptions{Frame: frame, Times: func() []time.Time { return mktTimes(2) }})
					}
				})
				if status == data.DataFailed {
					_ = tt.Click("Retry")
					if !retry {
						t.Fatal("retry missing")
					}
				} else if !strings.Contains(strings.Join(tt.Texts(), "|"), "Loading") {
					t.Fatalf("loading %q", tt.Texts())
				}
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestMarketsLargeChartGeometry(t *testing.T) {
	values := mktSeries(100000, 0)
	times := make([]time.Time, 100000)
	items := make([]AllocationItem, 100000)
	for i := range times {
		times[i] = mktNow.Add(time.Duration(i) * time.Minute)
		items[i] = AllocationItem{ID: fmt.Sprint(i), Name: fmt.Sprint("Asset ", i), Value: 1}
	}
	ran := 0
	for _, name := range []string{"payoff", "performance", "allocation"} {
		t.Run(name, func(t *testing.T) {
			ran++
			frame := chart.ChartFrame{Label: "Large"}
			tt := chatTester(t, 960, 600, func() {
				switch name {
				case "payoff":
					PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: frame, Points: 100000})
				case "performance":
					PerformanceChart(values, PerformanceChartOptions{Frame: frame, Times: func() []time.Time { return times }})
				case "allocation":
					AssetAllocationChart(items, AssetAllocationChartOptions{Frame: frame})
				}
			})
			tt.Frame()
			if count := len(tt.Texts()); count == 0 || count > 300 {
				t.Fatalf("built %d texts", count)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
