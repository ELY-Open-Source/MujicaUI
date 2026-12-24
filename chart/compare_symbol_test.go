package chart

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCompareSymbolPercentAndRemove(t *testing.T) {
	candles := sampleCandles(100)
	view := ui.NewSignal(MarketView{Count: 50})
	eth := make([]float64, 100)
	for i := range eth {
		eth[i] = 20 + float64(i)*0.1
	}
	cmp := ui.NewSignalFunc([]CompareSymbol{{Name: "ETH", Closes: eth}}, nil)
	removed := 0
	tt := ui.NewTester(used(func() {
		CompareLegend(cmp).OnChange(func() { removed++ })
		CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC"}, Compare: cmp})
	}), 800, 420)
	tt.Key(0, ui.KeyTab) // remove ETH
	tt.Key(0, ui.KeyTab) // the chart
	tt.Key(0, ui.KeyEnd)
	// Normalized from the first shown candle, index 50: (29.9/25 - 1) = 19.6%.
	want := "ETH 19.60"
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.Contains(s, want)
	}
	if !found {
		t.Fatalf("readout lacks %q: %q", want, tt.Texts())
	}
	if err := tt.Click("Remove ETH"); err != nil {
		t.Fatal(err)
	}
	if len(cmp.Peek()) != 0 || removed != 1 {
		t.Fatalf("remove: %v %d", cmp.Peek(), removed)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("short closes accepted")
		}
	}()
	bad := ui.NewSignalFunc([]CompareSymbol{{Name: "X", Closes: []float64{1}}}, nil)
	ui.NewTester(used(func() {
		CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "x"}, Compare: bad})
	}), 300, 200)
}

func TestCompareSymbolSnapshot(t *testing.T) {
	candles := sampleCandles(100)
	view := ui.NewSignal(MarketView{Count: 80})
	eth, sol := make([]float64, 100), make([]float64, 100)
	for i := range eth {
		eth[i] = 20 + float64(i)*0.08 + float64(i%7)*0.2
		sol[i] = 5 - float64(i)*0.01 + float64(i%5)*0.05
	}
	cmp := ui.NewSignalFunc([]CompareSymbol{{Name: "ETH", Closes: eth}, {Name: "SOL", Closes: sol}}, nil)
	snapshot(t, "compare_symbol", 640, 360, func() {
		ui.Column().Style(st.Padding(12), st.Gap(8)).Children(func() {
			CompareLegend(cmp)
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", Height: 240}, Type: ChartLine, Compare: cmp})
		})
	})
}
