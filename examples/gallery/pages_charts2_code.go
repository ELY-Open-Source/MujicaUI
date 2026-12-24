package main

const c2ChartLegendCode = `hidden := ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return false })
view := func() {
	k := core.Tokens()
	items := []chart.ChartLegendItem{{Name: "Pews", Color: k.Info}, {Name: "Candles", Color: k.Success, Shape: 1}}
	chart.ChartLegend(hidden, items, chart.ChartLegendOptions{MaxItems: 1})
}
ui.Render(func() { core.Use(nil, view) }, 400, 200, 1)`

const c2ChartTooltipCode = `view := func() {
	k := core.Tokens()
	chart.ChartTooltip(func() (float32, float32) { return 40, 40 }, func() []chart.ChartTooltipLine {
		return []chart.ChartTooltipLine{{Text: "Lauds"}, {Text: "Pews 5", Color: k.Info}, {Text: "Candles 2", Color: k.Success, Shape: 1}}
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 200, 1)`

const c2ChartCrosshairCode = `view := func() {
	x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
	y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
	hair := chart.ChartCrosshair(chart.ChartCrosshairOptions{X: &x, Y: &y})
	ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
		x.Draw(p, plot)
		y.Draw(p, plot)
		hair.Draw(p, plot, x.Map(plot, 5), y.Map(plot, 70))
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const c2ChartAxisCode = `view := func() {
	axis := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Kind: chart.AxisLog, Min: 1, Max: 1000})
	ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		axis.Draw(p, ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const c2ChartGridCode = `view := func() {
	x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
	y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
	grid := chart.ChartGrid(chart.ChartGridOptions{X: &x, Y: &y, Minor: 2})
	ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
		grid.Draw(p, plot)
		x.Draw(p, plot)
		y.Draw(p, plot)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const c2ChartBrushCode = `value := ui.NewSignal([2]float64{20, 60})
view := func() {
	chart.ChartBrush(value, chart.ChartBrushOptions{Label: "Months", Max: 100, Step: 1, Values: []float64{2, 4, 3, 8, 5}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 160, 1)`

const c2ChartAnnotationCode = `notes := ui.NewSignalFunc([]chart.ChartNote{{Kind: chart.NoteHLine, Value: 50, Text: "Goal", Draggable: true}, {Kind: chart.NoteBand, Value: 6, End: 8, Text: "Lent"}}, slices.Equal[[]chart.ChartNote])
inset := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60} }
view := func() {
	x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
	y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
	annotation := chart.ChartAnnotation(notes, chart.ChartAnnotationOptions{X: &x, Y: &y})
	box := ui.Box()
	box.Style(s.Size(s.Fill, s.Fill)).Focusable().Label("Annotations").Draw(func(p *ui.Painter, r ui.Rect) {
		plot := inset(r)
		x.Draw(p, plot)
		y.Draw(p, plot)
		annotation.Draw(p, plot)
	})
	annotation.Drag(box, inset)
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const c2ChartExportCode = `view := func() {
	saved := ui.NewSignal(0)
	ui.ButtonBase().Label("Export").OnClick(func() {
		data, err := chart.ChartExport(func() {
			chart.SparkBar([]float64{3, -2, 5}, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}})
		}, chart.ChartExportOptions{Width: 300, Height: 100, Scale: 2})
		if err != nil {
			panic(err)
		}
		saved.Set(len(data))
	}).Children(func() { ui.Text("Export") })
	ui.Textf("%d bytes", saved)
}
ui.Render(func() { core.Use(nil, view) }, 400, 160, 1)`

const c2SparkBarCode = `values := []float64{3, -2, 4, 1, -3}
view := func() {
	chart.SparkBar(values, chart.SparkBarOptions{Frame: chart.ChartFrame{Label: "Alms"}, BarWidth: 10})
}
ui.Render(func() { core.Use(nil, view) }, 400, 100, 1)`

const c2TrendIndicatorCode = `view := func() {
	core.Use(nil, func() {
		chart.TrendIndicator(12.5, chart.TrendIndicatorOptions{Precision: 1, Unit: "%", Note: "vs Lent"})
	})
}
ui.Render(view, 400, 100, 1)`

const c2ChartEmptyStateCode = `view := func() {
	chart.ChartEmptyState(func() data.DataStatus { return data.DataFailed }, chart.ChartEmptyStateOptions{Height: 180, Error: func() string { return "The archive did not answer" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 240, 1)`

const c2ViolinPlotCode = `groups := []chart.BoxGroup{{Name: "Choir", Values: []float64{1, 2, 3, 4, 7, 9}}, {Name: "Nave", Values: []float64{2, 4, 5, 6, 8}}}
view := func() {
	core.Use(func() core.Settings { return core.Settings{} }, func() {
		chart.ViolinPlot(groups, chart.ViolinPlotOptions{Frame: chart.ChartFrame{Label: "Hymns"}, Bandwidth: func() float64 { return 1 }})
	})
}
ui.Render(view, 400, 300, 1)`

const c2ParallelCoordinatesCode = `filters := ui.NewSignalFunc(map[string][2]float64{}, nil)
axes := []string{"Age", "Hymns", "Vigils"}
rows := [][]float64{{20, 3, 9}, {35, 8, 2}, {50, 5, 5}}
view := func() {
	core.Use(nil, func() {
		chart.ParallelCoordinates(filters, axes, rows, chart.ParallelCoordinatesOptions{Frame: chart.ChartFrame{Label: "Monks"}, Names: func() []string { return []string{"Agnes", "Clare", "Hild"} }})
	})
}
ui.Render(view, 400, 300, 1)`

const c2ChordDiagramCode = `names := []string{"Nave", "Choir", "Crypt"}
matrix := [][]float64{{0, 5, 2}, {4, 0, 1}, {1, 2, 0}}
view := func() {
	core.Use(nil, func() {
		chart.ChordDiagram(names, matrix, chart.ChordDiagramOptions{Frame: chart.ChartFrame{Label: "Paths"}})
	})
}
ui.Render(view, 400, 300, 1)`

const c2DensityPlotCode = `groups := []chart.BoxGroup{{Name: "Matins", Values: []float64{1, 2, 2, 3, 7}}, {Name: "Vespers", Values: []float64{3, 4, 5, 6, 6}}}
view := func() {
	core.Use(func() core.Settings { return core.Settings{} }, func() {
		chart.DensityPlot(groups, chart.DensityPlotOptions{Frame: chart.ChartFrame{Label: "Ages"}, Bandwidth: func() float64 { return 1 }, Points: 128})
	})
}
ui.Render(view, 400, 300, 1)`
