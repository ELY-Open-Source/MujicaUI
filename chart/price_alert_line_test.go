package chart

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPriceAlertLineDragAndTrigger(t *testing.T) {
	candles := ui.NewSignalFunc(sampleCandles(60), nil)
	view := ui.NewSignal(MarketView{Count: 60})
	alerts := ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: 100, Label: "Buy"}}, nil)
	var fired []string
	var st *mktState
	tt := ui.NewTester(used(func() {
		m, _ := candlestickChart(candles.Get, view, func() ChartType { return ChartCandles }, CandlestickOptions{Frame: ChartFrame{Label: "BTC"}, Alerts: alerts,
			OnAlert: func(a PriceAlertLine, last Candle) { fired = append(fired, a.ID) }})
		st = m.st
	}), 800, 400)
	if !tt.HasText("BTC") {
		t.Fatal("not built")
	}
	// Drag the line from its own y, as painted.
	plot := st.plot
	y := st.ys.Map(100)
	tt.Press(ui.Point{X: plot.X + 100, Y: y}, 0)
	tt.MoveTo(ui.Point{X: plot.X + 100, Y: y - 40})
	tt.Release(ui.Point{X: plot.X + 100, Y: y - 40})
	if alerts.Peek()[0].Price <= 100 || view.Peek().End != 0 {
		t.Fatalf("drag did not move the alert up, or panned: %+v %+v", alerts.Peek(), view.Peek())
	}
	// A new close crossing the alert fires it once.
	last := candles.Peek()[59]
	alerts.Set([]PriceAlertLine{{ID: "a", Price: last.Close + 0.5, Label: "Buy"}})
	next := last
	next.Time = next.Time.Add(3600e9)
	next.Open, next.Close, next.High, next.Low = next.Close, next.Close+1, next.Close+1.2, next.Close-0.1
	candles.Set(append(candles.Peek(), next))
	tt.Frame()
	tt.Frame()
	if len(fired) != 1 || fired[0] != "a" {
		t.Fatalf("fired %v", fired)
	}
}

func TestPriceAlertLineSnapshot(t *testing.T) {
	candles := sampleCandles(60)
	view := ui.NewSignal(MarketView{Count: 60})
	alerts := ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: 104, Label: "Take profit"}, {ID: "b", Price: 96}}, nil)
	snapshot(t, "price_alert_line", 640, 320, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", Height: 260}, Alerts: alerts})
		})
	})
}
