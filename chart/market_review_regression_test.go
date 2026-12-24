package chart

import (
	"image"
	"math"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestMarketSyncRange(t *testing.T) {
	cs := sampleCandles(300)
	short := cs[:200]
	s := ChartSync{Count: 40, End: cs[249].Time}
	a, b := ui.NewSignal(MarketView{}), ui.NewSignal(MarketView{})
	ui.NewTester(used(func() {
		ui.Column().Children(func() {
			CandlestickChart(cs, a, CandlestickOptions{Frame: ChartFrame{Label: "A", Height: 100}, Sync: &s, SyncID: "a"})
			CandlestickChart(short, b, CandlestickOptions{Frame: ChartFrame{Label: "B", Height: 100}, Sync: &s, SyncID: "b"})
		})
	}), 640, 400)
	t.Logf("A=%+v B=%+v sync.End=%v", a.Peek(), b.Peek(), s.End)
	if a.Peek().End != 250 || s.End != cs[249].Time {
		t.Error("B erased A's explicit historical range")
	}
}
func TestMarketPaneKeyboardGeometry(t *testing.T) {
	cs := sampleCandles(300)
	v := ui.NewSignal(MarketView{Count: 40})
	panes := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorOBV}}}, nil)
	point := -1
	tt := ui.NewTester(used(func() {
		IndicatorPane(cs, v, panes, IndicatorPaneOptions{Label: "BTC", Height: 220, OnPoint: func(_, i int) { point = i }})
	}), 640, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	from, to := marketWindow(v.Peek(), 300, 192)
	t.Logf("Point=%d visible=%d..%d view=%+v", point, from, to, v.Peek())
	if point < from || point >= to {
		t.Error("focused readout has no visible crosshair")
	}
}
func TestMarketAlertsWithDrawingTools(t *testing.T) {
	cs := sampleCandles(30)
	v := ui.NewSignal(MarketView{})
	a := ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: 100}}, nil)
	d := DrawingTools{}
	tt := ui.NewTester(used(func() {
		CandlestickChart(cs, v, CandlestickOptions{Frame: ChartFrame{Label: "A"}, Alerts: a, Drawings: &d})
	}), 640, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyPageDown)
	tt.Key(ui.Alt, ui.KeyUp)
	t.Logf("alert=%v", a.Peek()[0].Price)
	if a.Peek()[0].Price != 100.01 {
		t.Error("alert keyboard adjustment inaccessible with idle drawing tools")
	}
}
func TestMarketDrawingSwitchCancelsPending(t *testing.T) {
	cs := sampleCandles(30)
	v := ui.NewSignal(MarketView{})
	d := DrawingTools{Tool: ToolTrendLine}
	tt := ui.NewTester(used(func() {
		ui.Row().Children(func() {
			DrawingToolbar(&d, DrawingToolbarOptions{})
			CandlestickChart(cs, v, CandlestickOptions{Frame: ChartFrame{Label: "A"}, Drawings: &d}).Style(st.Grow(1))
		})
	}), 640, 450)
	tt.ClickAt(ui.Point{X: 250, Y: 100})
	if d.pending == nil {
		t.Fatal("setup missing pending point")
	}
	tt.Key(ui.Alt, ui.Key1)
	t.Logf("Tool=%d pending=%+v", d.Tool, d.pending)
	before := v.Peek()
	tt.Press(ui.Point{X: 300, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 400, Y: 150})
	tt.Release(ui.Point{X: 400, Y: 150})
	t.Logf("before=%+v after=%+v pending=%+v", before, v.Peek(), d.pending)
	if d.Tool == ToolSelect && d.pending != nil {
		t.Error("Select retains previous tool preview and captures pan input")
	}
}
func TestMarketCountdownDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 8, 23, 30, 0, 0, loc)
	close := Interval("1h").Close(now, loc)
	t.Logf("now=%s closes=%s", now, close)
	if close.Hour() != 0 {
		t.Error("hourly candle closes off the wall-clock hour")
	}
}
func TestMarketPaneResizeGeometry(t *testing.T) {
	cs := sampleCandles(300)
	v := ui.NewSignal(MarketView{Count: 40})
	p := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorMACD}, {Kind: IndicatorRSI}}}, nil)
	tt := ui.NewTester(used(func() {
		IndicatorPane(cs, v, p, IndicatorPaneOptions{Label: "BTC", Height: 320})
	}), 640, 400)
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Resize MACD(12,26,9) and RSI(14)") {
			break
		}
	}
	t.Logf("texts=%q", tt.Texts())
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	top, _ := tt.Find("MACD(12,26,9)")
	plot, _ := tt.Find("BTC MACD(12,26,9)")
	t.Logf("sizes=%v top=%+v plot=%+v", p.Peek().Sizes, top, plot)
	if plot.H == 0 {
		t.Error("resizing to advertised minimum completely hides the chart")
	}
}
func TestMarketMissingComparisonCache(t *testing.T) {
	cs := sampleCandles(100000)
	v := ui.NewSignal(MarketView{})
	closes := make([]float64, len(cs))
	for i := range closes {
		closes[i] = math.NaN()
	}
	s := ui.NewSignalFunc([]CompareSymbol{{Name: "missing", Closes: closes}}, nil)
	var ch *chart
	tt := ui.NewTester(used(func() {
		m, _ := candlestickChart(func() []Candle { return cs }, v, func() ChartType { return ChartCandles }, CandlestickOptions{Frame: ChartFrame{Label: "A"}, Compare: s})
		ch = m.ch
	}), 640, 320)
	before := ChartID(ch.memo["compare.missing"].Val.([]float64))
	tt.Frame()
	after := ChartID(ch.memo["compare.missing"].Val.([]float64))
	t.Logf("before=%s after=%s", before, after)
	if before != after {
		t.Error("unchanged missing comparison allocated and recomputed 100000 values")
	}
}

func TestMarketDailyAxisLocale(t *testing.T) {
	candles := sampleCandles(30)
	for i := range candles {
		candles[i].Time = candles[0].Time.AddDate(0, 0, i)
	}
	render := func(locale core.Locale) *image.RGBA {
		view := ui.NewSignal(MarketView{})
		return ui.Render(func() {
			core.Use(func() core.Settings { return core.Settings{Locale: locale} }, func() {
				CandlestickChart(candles, view, CandlestickOptions{Frame: ChartFrame{Label: "BTC", Height: 240}})
			})
		}, 640, 320, 1)
	}
	en, zh := render(core.EnUS), render(core.ZhCN)
	for y := 214; y < 240; y++ {
		for x := 60; x < 620; x++ {
			if en.RGBAAt(x, y) != zh.RGBAAt(x, y) {
				return
			}
		}
	}
	t.Fatal("Chinese daily time axis retained English labels")
}

func TestMarketSyncDifferentIntervals(t *testing.T) {
	cs := sampleCandles(300)
	var slower []Candle
	for i := 0; i < len(cs); i += 2 {
		slower = append(slower, cs[i])
	}
	s := ChartSync{Count: 40, End: cs[199].Time}
	a, b := ui.NewSignal(MarketView{}), ui.NewSignal(MarketView{})
	tt := ui.NewTester(used(func() {
		ui.Column().Children(func() {
			CandlestickChart(cs, a, CandlestickOptions{Frame: ChartFrame{Label: "A", Height: 100}, Sync: &s, SyncID: "a"})
			CandlestickChart(slower, b, CandlestickOptions{Frame: ChartFrame{Label: "B", Height: 100}, Sync: &s, SyncID: "b"})
		})
	}), 640, 400)
	tt.Frame()
	from, to := marketWindow(b.Peek(), len(slower), 200)
	if b.Peek().Count != 20 || slower[from].Time != cs[160].Time || slower[to-1].Time != cs[198].Time || s.End != cs[199].Time {
		t.Fatalf("intervals drifted: a=%+v b=%+v sync=%+v", a.Peek(), b.Peek(), s)
	}
}
