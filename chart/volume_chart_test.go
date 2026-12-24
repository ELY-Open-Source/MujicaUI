package chart

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestVolumeChartSharesViewAndReads(t *testing.T) {
	candles := sampleCandles(100000)
	view := ui.NewSignal(MarketView{Count: 60})
	vol := -1
	var volSt *mktState
	tt := ui.NewTester(used(func() {
		ui.Column().Style(st.Width(800)).Children(func() {
			CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "Price"}})
			m, _ := volumeChart(func() []Candle { return candles }, view, VolumeChartOptions{Frame: ChartFrame{Label: "Volume", OnPoint: func(i int) { vol = i }}})
			volSt = m.st
		})
	}), 820, 600)
	tt.Frame()
	if d := volSt.drawn; d != 60 {
		t.Fatalf("volume drew %d bars", d)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.HasPrefix(s, candles[99999].Time.Format("2006-01-02 15:04")+" · Vol ")
	}
	if !found || vol != 99999 {
		t.Fatalf("readout %q point %d", tt.Texts(), vol)
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if view.Peek().End == 0 {
		t.Fatal("Shift+Left on volume did not pan the shared view")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("nil view accepted")
		}
	}()
	ui.NewTester(used(func() { VolumeChart(candles, nil, VolumeChartOptions{}) }), 200, 100)
}

func TestVolumeChartSnapshot(t *testing.T) {
	candles := sampleCandles(80)
	view := ui.NewSignal(MarketView{Count: 60})
	snapshot(t, "volume_chart", 640, 180, func() {
		ui.Column().Style(st.Padding(12)).Children(func() {
			VolumeChart(candles, view, VolumeChartOptions{Frame: ChartFrame{Label: "Volume"}})
		})
	})
}
