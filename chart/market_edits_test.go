package chart

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPriceChartsReportUserEditsOnly(t *testing.T) {
	cs := sampleCandles(300)
	for _, name := range []string{"candles", "volume"} {
		view := ui.NewSignal(MarketView{Count: 100})
		changes := 0
		var m *mktCore
		tt := ui.NewTester(used(func() {
			var root ui.Element
			if name == "candles" {
				m, root = candlestickChart(func() []Candle { return cs }, view, func() ChartType { return ChartCandles },
					CandlestickOptions{Frame: ChartFrame{Label: "BTC"}})
			} else {
				m, root = volumeChart(func() []Candle { return cs }, view, VolumeChartOptions{Frame: ChartFrame{Label: "BTC"}})
			}
			root.OnChange(func() { changes++ })
		}), 900, 400)
		tt.Key(0, ui.KeyTab)
		tt.Key(ui.Shift, ui.KeyLeft)
		tt.Image()
		if changes != 1 || view.Peek().End != 290 {
			t.Fatalf("%s: user pan: %d changes, %+v", name, changes, view.Peek())
		}
		view.Set(MarketView{Count: 40})
		tt.Frame()
		tt.Image()
		if changes != 1 || m.st.drawn != 40 {
			t.Fatalf("%s: outside set: %d changes, drew %d", name, changes, m.st.drawn)
		}
	}
}

func TestDrawingToolsPendingFollowsPointer(t *testing.T) {
	cs := sampleCandles(30)
	d := DrawingTools{Tool: ToolTrendLine}
	view := ui.NewSignal(MarketView{Count: 30})
	tt := ui.NewTester(used(func() {
		CandlestickChart(cs, view, CandlestickOptions{Frame: ChartFrame{Label: "Drawing"}, Drawings: &d})
	}), 640, 340)
	tt.ClickAt(ui.Point{X: 200, Y: 120})
	if d.pending == nil {
		t.Fatal("no first anchor")
	}
	tt.MoveTo(ui.Point{X: 400, Y: 160})
	tt.Frame()
	if !d.pending.B.Time.After(d.pending.A.Time) || d.pending.B.Price >= d.pending.A.Price || len(d.Items) != 0 {
		t.Fatalf("preview %+v", *d.pending)
	}
}
