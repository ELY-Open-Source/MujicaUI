package chart

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestIndicatorOverlayValuesInReadoutAndMemo(t *testing.T) {
	candles := sampleCandles(200)
	view := ui.NewSignal(MarketView{Count: 60})
	overlays := ui.NewSignalFunc([]IndicatorOverlay{{Kind: IndicatorMA, Params: []float64{5}}, {Kind: IndicatorBOLL}}, nil)
	tt := ui.NewTester(used(func() {
		CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC"}, Overlays: overlays.Get})
	}), 800, 400)
	if !tt.HasText("MA(5)") || !tt.HasText("BOLL(20,2) ↑") {
		t.Fatalf("legend %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	ma := SMA(closesOf(candles), 5)
	want := "MA(5) " + core.PriceUngrouped(ma[199], 2)
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.Contains(s, want)
	}
	if !found {
		t.Fatalf("readout lacks %q: %q", want, tt.Texts())
	}
	// Caller values replace the computation.
	own := make([]float64, 200)
	for i := range own {
		own[i] = 42
	}
	overlays.Set([]IndicatorOverlay{{Kind: IndicatorEMA, Values: own}})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("EMA(20) 42.00") {
		t.Fatalf("own values %q", tt.Texts())
	}
	for name, o := range map[string]IndicatorOverlay{
		"pane kind":   {Kind: IndicatorMACD},
		"params":      {Kind: IndicatorMA, Params: []float64{0}},
		"values size": {Kind: IndicatorMA, Values: []float64{1}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.NewTester(used(func() {
				CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "x"}, Overlays: func() []IndicatorOverlay { return []IndicatorOverlay{o} }})
			}), 300, 200)
		}()
	}
}

func closesOf(cs []Candle) []float64 {
	out := make([]float64, len(cs))
	for i, c := range cs {
		out[i] = c.Close
	}
	return out
}

func TestIndicatorParamsField(t *testing.T) {
	params := ui.NewSignalFunc[[]float64](nil, nil)
	changes := 0
	tt := ui.NewTester(used(func() {
		IndicatorParamsField(IndicatorMACD, params).OnChange(func() { changes++ })
	}), 500, 100)
	if len(params.Peek()) != 3 || params.Peek()[0] != 12 {
		t.Fatalf("defaults %v", params.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if params.Peek()[0] != 13 || changes != 1 {
		t.Fatalf("Up on fast %v, %d changes", params.Peek(), changes)
	}
	params.Set([]float64{5, 30, 7})
	tt.Frame()
	if !tt.HasText("30") || changes != 1 {
		t.Fatalf("outside set: %q, %d changes", tt.Texts(), changes)
	}
}

func TestIndicatorOverlaySnapshot(t *testing.T) {
	candles := sampleCandles(120)
	view := ui.NewSignal(MarketView{Count: 90})
	snapshot(t, "indicator_overlay", 640, 340, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", Height: 250},
				Overlays: func() []IndicatorOverlay {
					return []IndicatorOverlay{{Kind: IndicatorMA, Params: []float64{10}}, {Kind: IndicatorBOLL}}
				}})
		})
	})
}
