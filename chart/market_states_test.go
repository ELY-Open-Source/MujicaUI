package chart

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestMarketChartsStatesDisabledAndBoundaries(t *testing.T) {
	for _, name := range []string{"Candlestick", "OHLC", "HeikinAshi", "Quote", "Volume", "Depth", "Profile", "Overlay", "Compare", "Alerts", "Drawings"} {
		t.Run(name, func(t *testing.T) {
			cs := sampleCandles(30)
			candles := ui.NewSignalFunc(cs, nil)
			v := ui.NewSignal(MarketView{Count: 30})
			raw := ui.NewSignal(false)
			bids, asks := sampleBook()
			bins := VolumeProfileOf(cs, 12)
			quotes, _, _ := samplePoints()
			symbols := ui.NewSignalFunc([]CompareSymbol{{Name: "Other", Closes: closesOf(cs)}}, nil)
			alerts := ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: 100}}, nil)
			drawings := DrawingTools{}
			status := ui.NewSignal(data.DataReady)
			disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
			point := -1
			var box ui.Element
			held := func() []Candle {
				if empty.Get() {
					return nil
				}
				return candles.Get()
			}
			tt := ui.NewTester(func() {
				core.Use(func() core.Settings { return core.Settings{Density: theme.Compact} }, func() {
					ui.Column().Disabled(disabled.Get).Style(st.Width(600)).Children(func() {
						frame := ChartFrame{Label: "Market", Height: 180, Status: status.Get, Error: func() string { return "Archive unavailable" },
							OnPoint: func(i int) { point = i }}
						opts := CandlestickOptions{Frame: frame}
						switch name {
						case "OHLC":
							box = OHLCChart(held, v, opts)
						case "HeikinAshi":
							box = HeikinAshiChart(held, v, raw, opts)
						case "Quote":
							box = LineQuoteChart(func() []QuotePoint {
								if empty.Get() {
									return nil
								}
								return quotes
							}, LineQuoteChartOptions{Frame: frame, PrevClose: 100})
						case "Volume":
							box = VolumeChart(held, v, VolumeChartOptions{Frame: frame})
						case "Depth":
							side := func(levels []DepthLevel) func() []DepthLevel {
								return func() []DepthLevel {
									if empty.Get() {
										return nil
									}
									return levels
								}
							}
							box = DepthChart(side(bids), side(asks), DepthChartOptions{Frame: frame})
						case "Profile":
							box = VolumeProfile(func() []ProfileBin {
								if empty.Get() {
									return nil
								}
								return bins
							}, VolumeProfileOptions{Frame: frame})
						default:
							if name == "Overlay" {
								opts.Overlays = func() []IndicatorOverlay { return []IndicatorOverlay{{Kind: IndicatorMA}} }
							}
							if name == "Compare" {
								// The compared closes follow the candles as they empty.
								opts.Compare = symbols
							}
							if name == "Alerts" {
								opts.Alerts = alerts
							}
							if name == "Drawings" {
								opts.Drawings = &drawings
							}
							box = CandlestickChart(held, v, opts)
						}
					})
				})
			}, 620, 350)
			for range 10 {
				if tt.Focused("Market") {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			if point < 0 || len(tt.Announcements()) == 0 {
				t.Fatalf("keyboard path point %d", point)
			}
			tt.Key(0, ui.KeyHome)
			first := point
			tt.Key(0, ui.KeyLeft)
			if name != "Depth" && name != "Profile" && point != first {
				t.Fatalf("left boundary %d", point)
			}
			disabled.Set(true)
			before := v.Peek()
			tt.Frame()
			tt.Key(0, ui.KeyEqual)
			tt.Scroll(ui.Point{X: 200, Y: 120}, 0, 20)
			tt.ClickAt(ui.Point{X: 200, Y: 120})
			if v.Peek() != before {
				t.Fatalf("disabled window changed: %+v", v.Peek())
			}
			disabled.Set(false)
			tt.Frame()
			tt.Frame() // Bounds reads the previous frame
			height := box.Bounds().H
			for _, state := range []data.DataStatus{data.DataLoading, data.DataFailed, data.DataReady} {
				status.Set(state)
				empty.Set(state == data.DataReady)
				tt.Frame()
				tt.Frame()
				if point != -1 || box.Bounds().H != height {
					t.Fatalf("state %v: point %d height %v want %v", state, point, box.Bounds().H, height)
				}
			}
		})
	}
}
