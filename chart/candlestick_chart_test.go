package chart

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// priced makes a price chart and hands back its state.
func priced(candles []Candle, view *ui.Signal[MarketView], opts CandlestickOptions) (*mktState, ui.Element) {
	kind := opts.Type
	m, root := candlestickChart(func() []Candle { return candles }, view, func() ChartType { return kind }, opts)
	return m.st, root
}

func TestCandlestickChartDrawsOnlyVisible(t *testing.T) {
	candles := sampleCandles(100000)
	view := ui.NewSignal(MarketView{})
	var st *mktState
	tt := ui.NewTester(used(func() {
		st, _ = priced(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC"}})
	}), 900, 400)
	tt.Frame()
	if st.drawn != 120 {
		t.Fatalf("drew %d candles of 100000", st.drawn)
	}
	tt.Key(0, ui.KeyTab)
	for range 40 {
		tt.Key(0, ui.KeyMinus)
	}
	if st.drawn > 900/3 || view.Peek().Count > 900/3 {
		t.Fatalf("zoomed out: drew %d, view %+v", st.drawn, view.Peek())
	}
}

func TestCandlestickChartKeyboardPanZoomReadout(t *testing.T) {
	candles := sampleCandles(500)
	view := ui.NewSignal(MarketView{Count: 50})
	point := -1
	tt := ui.NewTester(used(func() {
		CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", OnPoint: func(i int) { point = i }}})
	}), 900, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 499 || !tt.HasText("2026-01-21 19:00") {
		t.Fatalf("End: point %d texts %q", point, tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if view.Peek().End != 495 || view.Peek().Count != 50 {
		t.Fatalf("Shift+Left: %+v", view.Peek())
	}
	tt.Key(0, ui.KeyEqual)
	if view.Peek().Count != 40 {
		t.Fatalf("zoom in: %+v", view.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if f, _ := marketWindow(view.Peek(), 500, 300); f != 0 {
		t.Fatalf("Home did not bring the first candle into view: %+v", view.Peek())
	}
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.Contains(s, "O 100.00") && strings.Contains(s, "Vol 1,000")
	}
	if !found {
		t.Fatalf("readout %q", tt.Texts())
	}
}

func TestCandlestickChartDragPansAndRejects(t *testing.T) {
	candles := sampleCandles(300)
	view := ui.NewSignal(MarketView{Count: 100})
	tt := ui.NewTester(used(func() {
		CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC"}}).Style(st.Width(860))
	}), 900, 400)
	tt.Frame()
	tt.Press(ui.Point{X: 400, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 560, Y: 150}) // about 20 candles of 8 DIPs
	tt.Release(ui.Point{X: 560, Y: 150})
	if view.Peek().End < 275 || view.Peek().End > 285 {
		t.Fatalf("drag right shows older candles: %+v", view.Peek())
	}
	for name, f := range map[string]func(){
		"type": func() {
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "x"}, Type: 9})
		},
		"order": func() {
			bad := []Candle{candles[1], candles[0]}
			CandlestickChart(bad, view, CandlestickOptions{Frame: ChartFrame{Label: "x"}})
		},
		"prices": func() {
			bad := []Candle{{Time: candles[0].Time, Open: 5, High: 4, Low: 3, Close: 4}}
			CandlestickChart(bad, view, CandlestickOptions{Frame: ChartFrame{Label: "x"}})
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.NewTester(used(f), 300, 200)
		}()
	}
}

func TestCandlestickChartTrendColors(t *testing.T) {
	candles := sampleCandles(30)
	view := ui.NewSignal(MarketView{Count: 30})
	point := -1
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
			core.UseTrend(func() core.Trend { return core.RedUp }, func() {
				CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "沪深300", OnPoint: func(i int) { point = i }}})
			})
		})
	}, 600, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if point != 0 || !tt.HasText("开 100.00") {
		t.Fatalf("zh readout %q", tt.Texts())
	}
}

func TestCandlestickChartSnapshot(t *testing.T) {
	candles := sampleCandles(80)
	view := ui.NewSignal(MarketView{Count: 60})
	snapshot(t, "candlestick_chart", 640, 320, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", Height: 260}})
		})
	})
}
