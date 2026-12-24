package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
)

func c1Series(gap bool) []chart.ChartSeries {
	a := []float64{3, 5, 4, 6, 8, 7, 9, 11}
	if gap {
		a = []float64{3, 5, math.NaN(), 6, 8, 7, 9, 11}
	}
	return []chart.ChartSeries{
		{Name: "Matins", Values: a},
		{Name: "Vespers", Values: []float64{2, 3, 5, 4, 6, 9, 8, 7}},
		{Name: "Compline", Values: []float64{1, 2, 2, 3, 2, 4, 5, 4}},
	}
}

func c1LineDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	gap, timed, big := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	c1Section("LineChart", func() {
		ui.Checkbox(gap, "Missing value")
		ui.Checkbox(timed, "Time axis")
		ui.Checkbox(big, "100,000 points")
	}, func() {
		frame, show := c1Frame("Attendance", status)
		series := c1List(show, func() []chart.ChartSeries {
			if big.Get() {
				return []chart.ChartSeries{{Name: "Wave", Values: c1Wave()}}
			}
			return c1Series(gap.Get())
		})
		times := func() []time.Time {
			list := series()
			if !timed.Get() || len(list) == 0 {
				return nil
			}
			t0 := time.Date(2026, 10, 5, 6, 0, 0, 0, time.UTC)
			out := make([]time.Time, len(list[0].Values))
			for i := range out {
				out[i] = t0.Add(time.Duration(i) * time.Hour)
			}
			return out
		}
		chart.LineChart(series, chart.LineChartOptions{Frame: c1Log(log, "LineChart", frame), Times: times})
	})
}

var c1WaveData []float64

// c1Wave is 100,000 points, made once.
func c1Wave() []float64 {
	if c1WaveData == nil {
		c1WaveData = make([]float64, 100_000)
		for i := range c1WaveData {
			c1WaveData[i] = math.Sin(float64(i)/900) + 0.3*math.Sin(float64(i)/37)
		}
	}
	return c1WaveData
}

func c1AreaDemo(log func(string)) {
	status, stacked, base := ui.NewSignal("Ready"), ui.NewSignal(true), ui.NewSignal(0.0)
	c1Section("AreaChart", func() {
		ui.Checkbox(stacked, "Stacked")
		ui.Text(func() string { return fmt.Sprintf("Baseline %.0f", base.Get()) })
		ui.StepSlider(base, -4, 4, 1).Style(s.Width(140))
	}, func() {
		frame, show := c1Frame("Attendance", status)
		type look struct {
			stacked bool
			base    float64
		}
		ui.DynamicOn(func() look { return look{stacked.Get(), base.Get()} }, func(l look) {
			chart.AreaChart(c1Fixed(show, c1Series(false)), chart.AreaChartOptions{Frame: c1Log(log, "AreaChart", frame), Stacked: l.stacked, Baseline: l.base})
		})
	})
}

func c1BarDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	horizontal, stacked, labels := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	c1Section("BarChart", func() {
		ui.Checkbox(horizontal, "Horizontal")
		ui.Checkbox(stacked, "Stacked")
		ui.Checkbox(labels, "Labels")
	}, func() {
		frame, show := c1Frame("Tithes", status)
		cats := []string{"Nave", "Choir", "Crypt", "Bells"}
		series := []chart.ChartSeries{{Name: "Gold", Values: []float64{4, -2, 3, 5}}, {Name: "Silver", Values: []float64{2, 5, 1, -1}}}
		type look struct{ horizontal, stacked, labels bool }
		ui.DynamicOn(func() look { return look{horizontal.Get(), stacked.Get(), labels.Get()} }, func(l look) {
			chart.BarChart(cats, c1Fixed(show, series), chart.BarChartOptions{Frame: c1Log(log, "BarChart", frame), Horizontal: l.horizontal, Stacked: l.stacked, Labels: l.labels})
		})
	})
}

func c1PieDemo(log func(string)) {
	status, donut, least := ui.NewSignal("Ready"), ui.NewSignal(true), ui.NewSignal(20.0)
	c1Section("PieChart", func() {
		ui.Checkbox(donut, "Donut")
		ui.Text(func() string { return fmt.Sprintf("Merge under %.0f°", least.Get()) })
		ui.StepSlider(least, 0, 40, 5).Style(s.Width(140))
	}, func() {
		frame, show := c1Frame("Stores", status)
		parts := []chart.ChartSlice{{Label: "Wax", Value: 50}, {Label: "Oil", Value: 30}, {Label: "Myrrh", Value: 12}, {Label: "Salt", Value: 4}, {Label: "Ash", Value: 4}}
		ui.DynamicOn(donut.Get, func(donut bool) {
			chart.PieChart(c1Fixed(show, parts), chart.PieChartOptions{Frame: c1Log(log, "PieChart", frame), Donut: donut, MinAngle: least.Get})
		})
	})
}

func c1ScatterDemo(log func(string)) {
	status, bubbles := ui.NewSignal("Ready"), ui.NewSignal(true)
	selected := ui.NewSignalFunc([]chart.ScatterKey(nil), slices.Equal[[]chart.ScatterKey])
	c1Section("ScatterChart", func() {
		ui.Checkbox(bubbles, "Bubbles")
		ui.Text(func() string { return fmt.Sprintf("%d selected", len(selected.Get())) })
	}, func() {
		frame, show := c1Frame("Choir", status)
		groups := []chart.ScatterGroup{
			{Name: "Monks", Points: []chart.ScatterPoint{{X: 1, Y: 2, Size: 4}, {X: 3, Y: 5, Size: 9}, {X: 6, Y: 4, Size: 1}, {X: 7, Y: 8, Size: 6}}},
			{Name: "Nuns", Points: []chart.ScatterPoint{{X: 2, Y: 7, Size: 16}, {X: 8, Y: 9, Size: 2}, {X: 5, Y: 2, Size: 8}}},
		}
		ui.DynamicOn(bubbles.Get, func(bubbles bool) {
			el := chart.ScatterChart(selected, c1Fixed(show, groups), chart.ScatterChartOptions{Frame: c1Log(log, "ScatterChart", frame), Bubbles: bubbles})
			c1Changed(el, log, "ScatterChart", func() string { return fmt.Sprintf("ScatterChart: %d selected", len(selected.Peek())) })
		})
	})
}

func c1RadarDemo(log func(string)) {
	status := ui.NewSignal("Ready")
	c1Section("RadarChart", func() {}, func() {
		frame, show := c1Frame("Skills", status)
		series := []chart.ChartSeries{{Name: "Agnès", Values: []float64{8, 6, 9, 4, 7}}, {Name: "Clare", Values: []float64{5, 9, 6, 8, 3}}}
		chart.RadarChart([]string{"Voice", "Latin", "Chant", "Organ", "Bells"}, c1Fixed(show, series), chart.RadarChartOptions{Frame: c1Log(log, "RadarChart", frame)})
	})
}

func c1HeatDemo(log func(string)) {
	status, gaps := ui.NewSignal("Ready"), ui.NewSignal(true)
	c1Section("HeatmapChart", func() { ui.Checkbox(gaps, "Empty cells") }, func() {
		frame, show := c1Frame("Hours", status)
		rows, cols := []string{"Mon", "Tue", "Wed", "Thu"}, []string{"Matins", "Lauds", "Terce", "Vespers", "Compline"}
		values := c1List(show, func() [][]float64 {
			values := make([][]float64, len(rows))
			for r := range rows {
				values[r] = make([]float64, len(cols))
				for col := range cols {
					values[r][col] = float64((r*7 + col*5) % 11)
					if gaps.Get() && (r+col)%6 == 1 {
						values[r][col] = math.NaN()
					}
				}
			}
			return values
		})
		chart.HeatmapChart(c1Fixed(show, rows), cols, values, chart.HeatmapChartOptions{Frame: c1Log(log, "HeatmapChart", frame)})
	})
}
