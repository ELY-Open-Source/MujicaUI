package main

import (
	"fmt"
	"maps"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

func c2LegendDemo(log func(string)) {
	hidden := ui.NewSignalFunc(map[string]bool{}, maps.Equal[map[string]bool])
	vertical, disabled, most := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(3.0)
	c1Section("ChartLegend", func() {
		c2Check(vertical, "Vertical", log)
		c2Check(disabled, "Disabled", log)
		c2Number(most, "Max items", 0, 6, 1, log)
	}, func() {
		names := []string{"Matins", "Lauds", "Prime", "Terce", "Sext", "None"}
		items := func() []chart.ChartLegendItem {
			pal := internal.Palette(core.Resolved())
			out := make([]chart.ChartLegendItem, len(names))
			for i, n := range names {
				out[i] = chart.ChartLegendItem{Name: n, Color: pal[i], Shape: i % 5}
			}
			return out
		}
		ui.Column().Disabled(disabled).Children(func() {
			type look struct {
				vertical bool
				most     int
			}
			ui.DynamicOn(func() look { return look{vertical.Get(), int(most.Get())} }, func(l look) {
				chart.ChartLegend(hidden, items, chart.ChartLegendOptions{Vertical: l.vertical, MaxItems: l.most,
					OnExpand: func(open bool) { log(fmt.Sprintf("ChartLegend: expanded %v", open)) },
					OnToggle: func(n string) { log("ChartLegend: toggled " + n) }})
			})
		})
		ui.Text(func() string { return fmt.Sprintf("Hidden: %v", hidden.Get()) })
	})
}

func c2BrushDemo(log func(string)) {
	value, disabled, step := ui.NewSignal([2]float64{20, 60}), ui.NewSignal(false), ui.NewSignal(1.0)
	c1Section("ChartBrush", func() {
		c2Check(disabled, "Disabled", log)
		c2Number(step, "Step", 1, 10, 1, log)
	}, func() {
		vals := []float64{1, 4, 2, 7, 3, 8, 4, 9}
		ui.DynamicOn(step.Get, func(step float64) {
			el := chart.ChartBrush(value, chart.ChartBrushOptions{Label: "Months", Max: 100, Step: step, Values: vals}).Disabled(disabled)
			el.OnChange(func() { log(fmt.Sprintf("ChartBrush: range %g–%g", value.Peek()[0], value.Peek()[1])) })
		})
		ui.DynamicOn(value.Get, func(v [2]float64) { c2BrushPreview(v, vals, log) })
	})
}

// c2BrushPreview charts the points inside the brushed range.
func c2BrushPreview(value [2]float64, vals []float64, log func(string)) {
	x := chart.ChartAxis(chart.ChartAxisOptions{Min: value[0], Max: value[1]})
	y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 10})
	xs := []float64{0, 15, 30, 45, 60, 75, 90, 100}
	var visible []int
	for i, v := range xs {
		if v >= value[0] && v <= value[1] {
			visible = append(visible, i)
		}
	}
	plotOf := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + 40, Y: r.Y + 8, W: max(1, r.W-60), H: max(1, r.H-40)} }
	at := func(r ui.Rect, i int) (float32, float32) {
		plot := plotOf(r)
		return x.Map(plot, xs[visible[i]]), y.Map(plot, vals[visible[i]])
	}
	mark := core.Tokens().AccentText
	spec := chart.ChartSpec{
		Marks: len(visible), Anchor: at,
		Pick: func(r ui.Rect, px, py float32) int {
			return internal.Nearest(len(visible), func(i int) (float32, float32) { return at(r, i) }, px, py, 24, false)
		},
		Readout: func(i int) string { return fmt.Sprintf("x %g · y %g", xs[visible[i]], vals[visible[i]]) },
		Draw: func(p *ui.Painter, r ui.Rect, active int) {
			plot := plotOf(r)
			x.Draw(p, plot)
			y.Draw(p, plot)
			for i := range visible {
				px, py := at(r, i)
				internal.Marker(p, 0, px, py, 8, mark)
			}
		},
	}
	chart.Chart(c1Log(log, "Zoom preview", chart.ChartFrame{Label: "Zoom preview", Height: 140}), func() chart.ChartSpec { return spec })
}

func c2ExportDemo(log func(string)) {
	width, height, scale := ui.NewSignal(400.0), ui.NewSignal(240.0), ui.NewSignal(2.0)
	disabled := ui.NewSignal(false)
	bitmap := ui.NewSignal[*ui.Bitmap](nil)
	size, failure := ui.NewSignal(0), ui.NewSignal("")
	c1Section("ChartExport", func() {
		c2Number(width, "Width", 200, 600, 50, log)
		c2Number(height, "Height", 160, 400, 40, log)
		c2Number(scale, "Scale", 1, 3, 0.5, log)
		c2Check(disabled, "Disabled", log)
	}, func() {
		input.Button("Export PNG", func() {
			tall := float32(height.Peek()) - 80
			data, err := chart.ChartExport(func() {
				chart.BarChart([]string{"Nave", "Choir", "Crypt"}, []chart.ChartSeries{{Name: "Pews", Values: []float64{3, 5, 2}}}, chart.BarChartOptions{Frame: chart.ChartFrame{Label: "Exported chart", Height: tall}})
			}, chart.ChartExportOptions{Width: int(width.Peek()), Height: int(height.Peek()), Scale: float32(scale.Peek())})
			var decoded *ui.Bitmap
			if err == nil {
				decoded, err = ui.DecodeBitmap(data)
			}
			if err != nil {
				failure.Set(err.Error())
				log("ChartExport: " + err.Error())
				return
			}
			failure.Set("")
			bitmap.Set(decoded)
			size.Set(len(data))
			log(fmt.Sprintf("ChartExport: %d bytes", len(data)))
		}, input.ButtonOptions{}).Disabled(disabled)
		ui.Show(func() bool { return failure.Get() != "" }, func() {
			ui.Text(failure).Style(s.TextColor(core.Tokens().Danger)).Role(ui.RoleStatus)
		})
		ui.Show(func() bool { return bitmap.Get() != nil }, func() {
			ui.DynamicOn(bitmap.Get, func(b *ui.Bitmap) {
				ui.Image(b).Style(s.Width(func() float32 { return float32(width.Get()) }), s.Height(func() float32 { return float32(height.Get()) }))
			})
			ui.Text(func() string { return fmt.Sprintf("PNG: %d bytes", size.Get()) })
		})
	})
}

func c2SparkBarDemo(log func(string)) {
	status, width, disabled := ui.NewSignal("Ready"), ui.NewSignal(10.0), ui.NewSignal(false)
	c1Section("SparkBar", func() {
		c2Number(width, "Bar width", 2, 20, 1, log)
		c2Check(disabled, "Disabled", log)
	}, func() {
		f, show := c2Frame("Alms", status, log)
		vals := []float64{3, -2, 4, 1, -3}
		ui.Column().Disabled(disabled).Children(func() {
			ui.DynamicOn(width.Get, func(width float64) {
				chart.SparkBar(c1Fixed(show, vals), chart.SparkBarOptions{Frame: c1Log(log, "SparkBar", f), BarWidth: float32(width)})
			})
		})
	})
}

func c2TrendDemo(log func(string)) {
	change, precision, invert := ui.NewSignal(12.5), ui.NewSignal(1.0), ui.NewSignal(false)
	c1Section("TrendIndicator", func() {
		c2Number(change, "Change", -100, 100, 0.5, log)
		c2Number(precision, "Precision", 0, 3, 1, log)
		c2Check(invert, "Invert", log)
	}, func() {
		type look struct {
			precision int
			invert    bool
		}
		ui.DynamicOn(func() look { return look{int(precision.Get()), invert.Get()} }, func(l look) {
			chart.TrendIndicator(change, chart.TrendIndicatorOptions{Precision: l.precision, Unit: "%", Note: "vs Lent", Invert: l.invert})
		})
		ui.Row().Style(s.Gap(24)).Children(func() {
			chart.TrendIndicator(3.0, chart.TrendIndicatorOptions{})
			chart.TrendIndicator(-3.0, chart.TrendIndicatorOptions{})
			chart.TrendIndicator(0.0, chart.TrendIndicatorOptions{})
		})
	})
}

func c2EmptyDemo(log func(string)) {
	status, height, disabled := ui.NewSignal("Failed"), ui.NewSignal(180.0), ui.NewSignal(false)
	c1Section("ChartEmptyState", func() {
		c2Number(height, "Height", 160, 320, 40, log)
		c2Check(disabled, "Disabled", log)
	}, func() {
		f, _ := c2Frame("ChartEmptyState", status, log)
		ui.Column().Style(s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Disabled(disabled).Children(func() {
			ui.DynamicOn(height.Get, func(height float64) {
				chart.ChartEmptyState(f.Status, chart.ChartEmptyStateOptions{Height: float32(height), Error: f.Error, OnRetry: func() {
					log("ChartEmptyState: retry")
					status.Set("Loading")
				}})
			})
		})
	})
}
