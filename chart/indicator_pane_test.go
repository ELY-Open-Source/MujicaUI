package chart

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIndicatorPaneStackReadAndRemove(t *testing.T) {
	candles := sampleCandles(300)
	view := ui.NewSignal(MarketView{Count: 80})
	panes := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorMACD}, {Kind: IndicatorRSI, Params: []float64{6}}}}, nil)
	removed, changes := -1, 0
	tt := ui.NewTester(used(func() {
		IndicatorPane(candles, view, panes, IndicatorPaneOptions{Label: "BTC", OnRemove: func(i int) { removed = i }}).OnChange(func() { changes++ })
	}), 800, 500)
	tt.Frame()
	if !tt.HasText("MACD(12,26,9)") || !tt.HasText("RSI(6)") || len(panes.Peek().Sizes) != 2 {
		t.Fatalf("texts %q sizes %v", tt.Texts(), panes.Peek().Sizes)
	}
	tt.Key(0, ui.KeyTab) // remove MACD
	tt.Key(0, ui.KeyTab) // MACD plot
	tt.Key(0, ui.KeyEnd)
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.Contains(s, "DIF ") && strings.Contains(s, "DEA ")
	}
	if !found {
		t.Fatalf("MACD readout missing: %q", tt.Texts())
	}
	if err := tt.Click("Remove MACD(12,26,9)"); err != nil {
		t.Fatal(err)
	}
	if len(panes.Peek().Panes) != 1 || panes.Peek().Panes[0].Kind != IndicatorRSI || removed != 0 || changes == 0 {
		t.Fatalf("after remove %+v (%d, %d changes)", panes.Peek().Panes, removed, changes)
	}
	for name, p := range map[string]IndicatorPanes{
		"overlay kind": {Panes: []IndicatorPaneSpec{{Kind: IndicatorMA}}},
		"bad params":   {Panes: []IndicatorPaneSpec{{Kind: IndicatorRSI, Params: []float64{1, 2}}}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.NewTester(used(func() {
				IndicatorPane(candles, view, ui.NewSignalFunc(p, nil), IndicatorPaneOptions{})
			}), 300, 200)
		}()
	}
}

func TestIndicatorPaneSnapshot(t *testing.T) {
	candles := sampleCandles(120)
	view := ui.NewSignal(MarketView{Count: 80})
	panes := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorMACD}, {Kind: IndicatorKDJ}}}, nil)
	snapshot(t, "indicator_pane", 640, 340, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			IndicatorPane(candles, view, panes, IndicatorPaneOptions{Height: 316})
		})
	})
}
