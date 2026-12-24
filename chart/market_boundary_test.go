package chart

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMarketIndicatorDomainChangesWithParams(t *testing.T) {
	cs := sampleCandles(300)
	v := ui.NewSignal(MarketView{Count: 80})
	panes := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorRSI}}}, nil)
	build := used(func() {
		IndicatorPane(cs, v, panes, IndicatorPaneOptions{Label: "BTC"})
	})
	tt := ui.NewTester(build, 640, 400)
	panes.Set(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorOBV}}})
	tt.Frame()
	fresh := ui.NewTester(build, 640, 400)
	if !bytes.Equal(encode(t, tt.Image()), encode(t, fresh.Image())) {
		t.Fatal("changed indicator retained its previous scale")
	}

}

func TestMarketRejectsInvalidLayers(t *testing.T) {
	for _, kind := range []string{"compare zero", "compare infinity", "alert infinity", "alert duplicate", "profile NaN", "depth NaN", "indicator infinity"} {
		t.Run(kind, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid data accepted")
				}
			}()
			cs := sampleCandles(2)
			v := ui.NewSignal(MarketView{})
			ui.NewTester(used(func() {
				o := CandlestickOptions{Frame: ChartFrame{Label: "Price"}}
				switch kind {
				case "compare zero":
					o.Compare = ui.NewSignalFunc([]CompareSymbol{{Name: "X", Closes: []float64{0, 1}}}, nil)
				case "compare infinity":
					o.Compare = ui.NewSignalFunc([]CompareSymbol{{Name: "X", Closes: []float64{1, math.Inf(1)}}}, nil)
				case "alert infinity":
					o.Alerts = ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: math.Inf(1)}}, nil)
				case "alert duplicate":
					o.Alerts = ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: 1}, {ID: "a", Price: 2}}, nil)
				case "profile NaN":
					VolumeProfile([]ProfileBin{{1, 2, math.NaN()}}, VolumeProfileOptions{Frame: o.Frame})
					return
				case "depth NaN":
					DepthChart([]DepthLevel{{math.NaN(), 1}}, []DepthLevel{{2, 1}}, DepthChartOptions{Frame: o.Frame})
					return
				case "indicator infinity":
					o.Overlays = func() []IndicatorOverlay {
						return []IndicatorOverlay{{Kind: IndicatorBOLL, Params: []float64{2, math.Inf(1)}}}
					}
				}
				CandlestickChart(cs, v, o)
			}), 500, 320)
		})
	}
}
