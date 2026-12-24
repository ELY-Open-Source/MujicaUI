package main

import (
	"fmt"
	"maps"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func c2ViolinDemo(log func(string))  { c2DistributionDemo(log, "129", "ViolinPlot") }
func c2DensityDemo(log func(string)) { c2DistributionDemo(log, "138", "DensityPlot") }

func c2DistributionDemo(log func(string), id, name string) {
	status, bandwidth, disabled := ui.NewSignal("Ready"), ui.NewSignal(0.0), ui.NewSignal(false)
	groups := []chart.BoxGroup{
		{Name: "Matins", Values: []float64{1, 2, 2, 3, 4, 5, 8, 9}},
		{Name: "Vespers", Values: []float64{3, 4, 5, 6, 6, 7, 8, 11}},
	}
	c1Section(name, func() {
		c2Number(bandwidth, "Bandwidth", 0, 5, 0.5, log)
		c2Check(disabled, "Disabled", log)
	}, func() {
		f, show := c2Frame(name, status, log)
		ui.Column().Disabled(disabled).Children(func() {
			if id == "129" {
				chart.ViolinPlot(c1Fixed(show, groups), chart.ViolinPlotOptions{Frame: c1Log(log, name, f), Bandwidth: bandwidth.Get})
			} else {
				chart.DensityPlot(c1Fixed(show, groups), chart.DensityPlotOptions{Frame: c1Log(log, name, f), Bandwidth: bandwidth.Get})
			}
		})
	})
}

func c2ParallelDemo(log func(string)) {
	status, disabled := ui.NewSignal("Ready"), ui.NewSignal(false)
	filters := ui.NewSignalFunc(map[string][2]float64{}, maps.Equal[map[string][2]float64])
	rows := [][]float64{{20, 3, 9}, {35, 8, 2}, {50, 5, 5}, {65, 1, 4}}
	c1Section("ParallelCoordinates", func() {
		c2Check(disabled, "Disabled", log)
		input.Button("Clear filters", func() {
			filters.Set(map[string][2]float64{})
			log("ParallelCoordinates: clear filters")
		}, input.ButtonOptions{}).Disabled(disabled)
	}, func() {
		f, show := c2Frame("ParallelCoordinates", status, log)
		names := c1Fixed(show, []string{"Agnes", "Clare", "Hild", "Bede"})
		ui.Column().Disabled(disabled).Children(func() {
			chart.ParallelCoordinates(filters, []string{"Age", "Hymns", "Vigils"}, c1Fixed(show, rows), chart.ParallelCoordinatesOptions{Frame: c1Log(log, "ParallelCoordinates", f), Names: names})
		})
		ui.Text(func() string { return fmt.Sprintf("Filters: %v", filters.Get()) })
	})
}

func c2ChordDemo(log func(string)) {
	status, disabled, amount := ui.NewSignal("Ready"), ui.NewSignal(false), ui.NewSignal(5.0)
	c1Section("ChordDiagram", func() {
		c2Number(amount, "Nave to Choir", 0, 20, 1, log)
		c2Check(disabled, "Disabled", log)
	}, func() {
		f, show := c2Frame("ChordDiagram", status, log)
		names := c1Fixed(show, []string{"Nave", "Choir", "Crypt"})
		matrix := c1List(show, func() [][]float64 { return [][]float64{{0, amount.Get(), 2}, {4, 0, 1}, {1, 2, 0}} })
		ui.Column().Disabled(disabled).Children(func() {
			chart.ChordDiagram(names, matrix, chart.ChordDiagramOptions{Frame: c1Log(log, "ChordDiagram", f)})
		})
	})
}
