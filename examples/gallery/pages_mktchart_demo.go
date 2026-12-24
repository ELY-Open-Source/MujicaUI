package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// mktList follows the status: Empty hides the items.
func mktList[T any](st *mktDemoState, items func() []T) func() []T {
	return c1List(func() bool { return st.status.Get() != "Empty" }, items)
}

func mktDemo(log func(string), id string) {
	st := mktInitial()
	ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
		frame := mktControls(st, log)
		trend := func() core.Trend {
			if st.redUp.Get() {
				return core.RedUp
			}
			return core.GreenUp
		}
		core.UseTrend(trend, func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Disabled(st.disabled).Children(func() { mktBody(st, frame, id, log) })
		})
	})
}

func mktBody(st *mktDemoState, frame chart.ChartFrame, id string, log func(string)) {
	candles := mktList(st, st.candles.Get)
	opts := chart.CandlestickOptions{Frame: mktLog(log, id, frame)}
	draw := func() ui.Element { return chart.CandlestickChart(candles, st.window, opts) }
	switch id {
	case "141", "152":
		chart.ChartTypeSwitcher(st.chartType).OnChange(func() { log(fmt.Sprintf("Chart type: %d", st.chartType.Peek())) })
		ui.DynamicOn(st.chartType.Get, func(kind chart.ChartType) {
			opts.Type = kind
			draw()
		})
	case "142":
		chart.OHLCChart(candles, st.window, opts)
	case "143":
		before := st.raw.Peek()
		chart.HeikinAshiChart(candles, st.window, st.raw, opts).OnChange(func() {
			if now := st.raw.Peek(); now != before {
				before = now
				log(fmt.Sprintf("Raw: %v", now))
			}
		})
	case "144":
		root, _ := input.NumberInput(st.previous, input.NumberInputOptions{Min: 80, Max: 120, Step: 0.5, Label: "Previous close"})
		root.OnChange(func() { log(fmt.Sprintf("Previous close: %.2f", st.previous.Peek())) })
		mktCheck(st.extended, "Extended sessions", "Extended sessions", log)
		type look struct {
			previous float64
			extended bool
		}
		ui.DynamicOn(func() look { return look{st.previous.Get(), st.extended.Get()} }, func(l look) {
			o := chart.LineQuoteChartOptions{Frame: mktLog(log, id, frame), PrevClose: l.previous}
			if l.extended {
				o.RegularOpen = st.points[0].Time.Add(90 * time.Minute)
				o.RegularClose = st.points[0].Time.Add(8 * time.Hour)
			}
			chart.LineQuoteChart(mktList(st, func() []chart.QuotePoint { return st.points }), o)
		})
	case "145":
		opts.Frame.Height = 150
		draw()
		volume := mktLog(log, id, frame)
		volume.Label, volume.Height = "Volume", 100
		chart.VolumeChart(candles, st.window, chart.VolumeChartOptions{Frame: volume})
	case "146":
		bids := mktList(st, func() []chart.DepthLevel { return st.bids })
		asks := mktList(st, func() []chart.DepthLevel { return st.asks })
		chart.DepthChart(bids, asks, chart.DepthChartOptions{Frame: mktLog(log, id, frame)})
	case "147":
		root, _ := input.NumberInput(st.fraction, input.NumberInputOptions{Min: 0.1, Max: 1, Step: 0.1, Label: "Value area fraction"})
		root.OnChange(func() { log(fmt.Sprintf("Value area: %.1f", st.fraction.Peek())) })
		ui.DynamicOn(st.fraction.Get, func(fraction float64) {
			chart.VolumeProfile(mktList(st, func() []chart.ProfileBin { return st.bins }), chart.VolumeProfileOptions{Frame: mktLog(log, id, frame), ValueArea: fraction})
		})
	case "148":
		chart.MultiChartLayout(st.layout, chart.MultiChartLayoutOptions{Height: 420}, func(i int, cell *ui.Signal[chart.ChartCell]) {
			mktCell(i, cell, candles, frame, log)
		}).OnChange(func() {
			l := st.layout.Peek()
			log(fmt.Sprintf("Layout: %d, active %d", l.Count, l.Active))
		})
	case "149":
		for _, chartID := range []string{"price", "other"} {
			ui.Column().Children(func() {
				st.sync.Link(chartID).OnChange(func() { log("Sync: " + chartID) })
				v := st.window
				if chartID == "other" {
					v = st.second
				}
				o := opts
				o.Frame = mktLog(log, chartID, frame)
				o.Frame.Height = 100
				o.Frame.Label = chartID
				o.Sync = &st.sync
				o.SyncID = chartID
				chart.CandlestickChart(candles, v, o)
			})
		}
	case "150":
		c := ui.Current()
		chart.TimeRangeSelector(st.rangeValue, chart.TimeRangeSelectorOptions{}).OnChange(func() { log(fmt.Sprintf("Range: %d", st.rangeValue.Peek().Preset)) })
		ui.Text(func() string {
			from, to := st.rangeValue.Get().Bounds(c.Now(), time.UTC)
			return from.Format("2006-01-02") + " — " + to.Format("2006-01-02")
		})
	case "151":
		mktIntervals(st, log)
		chart.CandleCountdown(func() string { return string(st.interval.Get()) }, chart.CandleCountdownOptions{})
	case "153", "154", "155":
		name := "Indicators changed"
		if id == "153" {
			name = "Overlays changed"
		}
		chart.IndicatorSelector(st.overlays, st.panes).OnChange(func() { log(name) })
		if id != "154" {
			opts.Overlays = st.overlays.Get
			draw()
			return
		}
		chart.IndicatorPane(candles, st.window, st.panes, chart.IndicatorPaneOptions{Label: "BTC", Height: 320, Status: frame.Status, Error: frame.Error,
			OnPoint:  func(pane, i int) { log(fmt.Sprintf("Pane %d: point %d", pane, i)) },
			OnRemove: func(i int) { log(fmt.Sprintf("Removed pane %d", i)) },
			OnResize: func() { log("Panes resized") },
		})
	case "156", "157":
		text := ui.NewSignal(st.drawings.Text)
		root, _ := input.TextInput(text, input.TextInputOptions{Label: "Annotation text"})
		root.OnChange(func() {
			st.drawings.Text = text.Peek()
			log("Annotation text changed")
		})
		chart.DrawingToolbar(&st.drawings, chart.DrawingToolbarOptions{Horizontal: true}).OnChange(func() {
			log(fmt.Sprintf("Tool: %d, locked: %v", st.drawings.Tool, st.drawings.Locked))
		})
		opts.Drawings = &st.drawings
		before := fmt.Sprint(st.drawings.Items)
		draw().OnChange(func() {
			if now := fmt.Sprint(st.drawings.Items); now != before {
				before = now
				log(fmt.Sprintf("Drawings: %d", len(st.drawings.Items)))
			}
		})
	case "158":
		chart.CompareLegend(st.compare).OnChange(func() { log("Compared symbol removed") })
		input.Button("Restore ETH", func() {
			st.compare.Set(mktCompare())
			log("Restored ETH")
		}, input.ButtonOptions{Variant: c1Secondary})
		ui.DynamicOn(func() bool { return len(candles()) > 0 }, func(has bool) {
			o := opts
			if has {
				o.Compare = st.compare
			}
			chart.CandlestickChart(candles, st.window, o)
		})
	case "159":
		mktAlerts(st, opts, candles, log)
	case "160":
		mktIntervals(st, log)
		mktCheck(st.hidden, "Hide countdown", "Hidden", log)
		ui.Show(func() bool { return !st.hidden.Get() }, func() {
			chart.CandleCountdown(func() string { return string(st.interval.Get()) }, chart.CandleCountdownOptions{})
		})
	}
}

func mktCell(i int, cell *ui.Signal[chart.ChartCell], candles func() []chart.Candle, frame chart.ChartFrame, log func(string)) {
	edit := func(change func(v *chart.ChartCell)) {
		v := cell.Peek()
		change(&v)
		cell.Set(v)
	}
	symbol := ui.NewSignal(cell.Peek().Symbol)
	root, _ := input.TextInput(symbol, input.TextInputOptions{Label: fmt.Sprintf("Symbol %d", i+1)})
	root.OnChange(func() {
		edit(func(v *chart.ChartCell) { v.Symbol = symbol.Peek() })
		log(fmt.Sprintf("Cell %d: %s", i+1, symbol.Peek()))
	})
	items := make([]input.SelectOption[chart.Interval], len(chart.Intervals))
	for j, iv := range chart.Intervals {
		items[j] = input.SelectOption[chart.Interval]{Value: iv, Label: string(iv)}
	}
	interval := ui.NewSignal(cell.Peek().Interval)
	input.Select(interval, items, input.SelectOptions{Label: fmt.Sprintf("Interval %d", i+1)}).OnChange(func() {
		edit(func(v *chart.ChartCell) { v.Interval = interval.Peek() })
		log(fmt.Sprintf("Cell %d: %s", i+1, interval.Peek()))
	})
	view := ui.NewSignal(cell.Peek().View)
	ui.Watch(view.Get, func(now, _ chart.MarketView) { edit(func(v *chart.ChartCell) { v.View = now }) })
	ui.DynamicOn(func() string { return cell.Get().Symbol }, func(label string) {
		f := mktLog(log, fmt.Sprint(i), frame)
		f.Label, f.Height = label, 70
		chart.CandlestickChart(candles, view, chart.CandlestickOptions{Frame: f})
	})
}

// mktIntervals shows the interval selector and logs what changed.
func mktIntervals(st *mktDemoState, log func(string)) {
	interval, favorites := st.interval.Peek(), slices.Clone(st.favorites.Peek())
	chart.IntervalSelector(st.interval, st.favorites).OnChange(func() {
		if now := st.interval.Peek(); now != interval {
			interval = now
			log("Interval: " + string(now))
		}
		if now := st.favorites.Peek(); !slices.Equal(now, favorites) {
			favorites = slices.Clone(now)
			log("Favorites: " + fmt.Sprint(now))
		}
	})
}

func mktAlerts(st *mktDemoState, opts chart.CandlestickOptions, candles func() []chart.Candle, log func(string)) {
	opts.Alerts = st.alerts
	opts.OnAlert = func(a chart.PriceAlertLine, last chart.Candle) {
		log(fmt.Sprintf("Alert %s crossed %.2f", a.ID, last.Close))
	}
	input.Button("Append crossing candle", func() {
		list := st.candles.Peek()
		last, target := list[len(list)-1], st.alerts.Peek()[0].Price
		next := last
		next.Time = last.Time.Add(time.Hour)
		next.Open = last.Close
		next.Close = target + 2
		if last.Close > target {
			next.Close = target - 2
		}
		next.High = max(next.Open, next.Close) + 1
		next.Low = min(next.Open, next.Close) - 1
		st.candles.Set(append(list[:len(list):len(list)], next))
		log("Appended candle")
	}, input.ButtonOptions{Variant: c1Secondary})
	before := st.alerts.Peek()[0].Price
	chart.CandlestickChart(candles, st.window, opts).OnChange(func() {
		if now := st.alerts.Peek()[0].Price; now != before {
			before = now
			log(fmt.Sprintf("Alert price: %.2f", now))
		}
	})
}
