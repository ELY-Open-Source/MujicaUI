package chart

import (
	"bytes"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOHLCChartSharesDataAndDiffersInLook(t *testing.T) {
	candles := sampleCandles(60)
	view := ui.NewSignal(MarketView{Count: 40})
	ohlc := ui.NewSignal(true)
	point := -1
	var st *mktState
	tt := ui.NewTester(used(func() {
		opts := CandlestickOptions{Frame: ChartFrame{Label: "Bars", OnPoint: func(i int) { point = i }}}
		ui.DynamicOn(ohlc.Get, func(bars bool) {
			if bars {
				opts.Type = ChartOHLC
			} else {
				opts.Type = ChartCandles
			}
			st, _ = priced(candles, view, opts)
		})
	}), 600, 320)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 59 || st.drawn != 40 {
		t.Fatalf("point %d drawn %d", point, st.drawn)
	}
	a := encode(t, tt.Image())
	ohlc.Set(false)
	tt.Frame()
	if bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("OHLC bars look the same as candles")
	}
}

func TestOHLCChartSnapshot(t *testing.T) {
	candles := sampleCandles(60)
	view := ui.NewSignal(MarketView{Count: 50})
	snapshot(t, "ohlc_chart", 640, 300, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			OHLCChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "Bars", Height: 240}})
		})
	})
}
