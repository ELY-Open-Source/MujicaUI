package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func c1CalendarDemo(log func(string)) {
	status, start, year := ui.NewSignal("Ready"), ui.NewSignal("Monday"), ui.NewSignal(2026)
	c1Section("CalendarHeatmap", func() { ui.Select(start, []string{"Locale", "Sunday", "Monday", "Saturday"}) }, func() {
		frame, show := c1Frame("Prayers", status)
		frame.Height = 160
		values := func() map[core.Date]float64 {
			out := map[core.Date]float64{}
			if show() {
				d := core.Date{Year: year.Get(), Month: time.January, Day: 1}
				for i := range 366 {
					if (i*37)%5 != 0 {
						out[d.AddDays(i)] = float64((i * 13) % 9)
					}
				}
			}
			return out
		}
		starts := map[string]datetime.WeekStart{"Locale": datetime.WeekStartLocale, "Sunday": datetime.WeekStartSunday, "Monday": datetime.WeekStartMonday, "Saturday": datetime.WeekStartSaturday}
		ui.DynamicOn(start.Get, func(start string) {
			el := chart.CalendarHeatmap(year, values, chart.CalendarHeatmapOptions{Frame: c1Log(log, "CalendarHeatmap", frame), WeekStart: starts[start]})
			c1Changed(el, log, "CalendarHeatmap", func() string { return "CalendarHeatmap: year " + strconv.Itoa(year.Peek()) })
		})
	})
}

func c1HistogramDemo(log func(string)) {
	status, bins, cumulative := ui.NewSignal("Ready"), ui.NewSignal(10.0), ui.NewSignal(false)
	sample := make([]float64, 500)
	for i := range sample {
		sample[i] = 50 + 12*math.Sin(float64(i)*1.7)*math.Cos(float64(i)*0.31)
	}
	c1Section("Histogram", func() {
		ui.Text(func() string { return fmt.Sprintf("%.0f bins", bins.Get()) })
		ui.StepSlider(bins, 3, 30, 1).Style(s.Width(140))
		ui.Checkbox(cumulative, "Cumulative")
	}, func() {
		frame, show := c1Frame("Ages", status)
		ui.DynamicOn(cumulative.Get, func(cumulative bool) {
			chart.Histogram(c1Fixed(show, sample), chart.HistogramOptions{Frame: c1Log(log, "Histogram", frame), Bins: func() int { return int(bins.Get()) }, Cumulative: cumulative})
		})
	})
}

func c1BoxDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("BoxPlot", func() {}, func() {
		frame, show := c1Frame("Hymns", status)
		groups := []chart.BoxGroup{
			{Name: "Choir", Values: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 24}},
			{Name: "Nave", Values: []float64{4, 5, 5, 6, 7, 8}},
			{Name: "Crypt", Values: []float64{12, 14, 15, 18, 22, 25}},
		}
		chart.BoxPlot(c1Fixed(show, groups), chart.BoxPlotOptions{Frame: c1Log(log, "BoxPlot", frame)})
	})
}

func c1WaterfallDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("WaterfallChart", func() {}, func() {
		frame, show := c1Frame("Ledger", status)
		steps := []chart.WaterfallStep{
			{Label: "Tithes", Value: 12}, {Label: "Repairs", Value: -5}, {Label: "Q1", Kind: chart.WaterfallSubtotal},
			{Label: "Alms", Value: 4}, {Label: "Bread", Value: -2}, {Label: "Year", Kind: chart.WaterfallTotal},
		}
		chart.WaterfallChart(c1Fixed(show, steps), chart.WaterfallChartOptions{Frame: c1Log(log, "WaterfallChart", frame)})
	})
}

func c1FunnelDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("FunnelChart", func() {}, func() {
		frame, show := c1Frame("Order", status)
		stages := []chart.ChartSlice{{Label: "Visitors", Value: 1000}, {Label: "Novices", Value: 400}, {Label: "Vows", Value: 100}, {Label: "Priors", Value: 12}}
		chart.FunnelChart(c1Fixed(show, stages), chart.FunnelChartOptions{Frame: c1Log(log, "FunnelChart", frame)})
	})
}

func c1BulletDemo(log func(string)) {
	status, value, vertical := ui.NewSignal("Ready"), ui.NewSignal(270.0), ui.NewSignal(false)
	target := 250.0
	c1Section("BulletChart", func() {
		ui.Text(func() string { return fmt.Sprintf("Value %.0f", value.Get()) })
		ui.StepSlider(value, 0, 300, 10).Style(s.Width(140))
		ui.Checkbox(vertical, "Vertical")
	}, func() {
		frame, _ := c1Frame("Alms", status)
		ui.DynamicOn(vertical.Get, func(vertical bool) {
			f := c1Log(log, "BulletChart", frame)
			if vertical {
				f.Height = 200
			}
			chart.BulletChart(value, chart.BulletChartOptions{Frame: f, Target: &target, Bands: []float64{150, 225, 300}, Vertical: vertical})
		})
	})
}

func c1SparkDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("Sparkline", func() {}, func() {
		frame, show := c1Frame("Bells", status)
		values := []float64{3, 5, 4, math.NaN(), 7, 6, 9, 8, 11}
		ui.Row().Style(s.Gap(24), s.Wrap(true)).Children(func() {
			for _, k := range []chart.SparklineKind{chart.SparklineLine, chart.SparklineBar, chart.SparklineArea} {
				f := frame
				f.Label = fmt.Sprintf("Bells %d", k+1)
				chart.Sparkline(c1Fixed(show, values), chart.SparklineOptions{Frame: c1Log(log, f.Label, f), Kind: func() chart.SparklineKind { return k }})
			}
		})
	})
}

func c1GaugeDemo(log func(string)) {
	status, value, full := ui.NewSignal("Ready"), ui.NewSignal(72.0), ui.NewSignal(false)
	c1Section("Gauge", func() {
		ui.Text(func() string { return fmt.Sprintf("Value %.0f", value.Get()) })
		ui.StepSlider(value, 0, 100, 1).Style(s.Width(140))
		ui.Checkbox(full, "Full circle")
	}, func() {
		frame, _ := c1Frame("Nave", status)
		segments := []chart.GaugeSegment{{To: 60, Label: "Calm", Tone: chart.GaugeGood}, {To: 85, Label: "Busy", Tone: chart.GaugeWarning}, {To: 100, Label: "Crowded", Tone: chart.GaugeDanger}}
		ui.DynamicOn(full.Get, func(full bool) {
			chart.Gauge(value, chart.GaugeOptions{Frame: c1Log(log, "Gauge", frame), Max: 100, Unit: "%", Segments: segments, Full: full})
		})
	})
}
