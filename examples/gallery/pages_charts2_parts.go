package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

type c2PartsState struct {
	status, kind                          *ui.Signal[string]
	disabled, crosshair, draggable, fixed *ui.Signal[bool]
	minor                                 *ui.Signal[float64]
	notes                                 *ui.Signal[[]chart.ChartNote]
}

func c2TooltipDemo(log func(string))    { c2PartsDemo(log, "122", "ChartTooltip") }
func c2CrosshairDemo(log func(string))  { c2PartsDemo(log, "123", "ChartCrosshair") }
func c2AxisDemo(log func(string))       { c2PartsDemo(log, "124", "ChartAxis") }
func c2GridDemo(log func(string))       { c2PartsDemo(log, "125", "ChartGrid") }
func c2AnnotationDemo(log func(string)) { c2PartsDemo(log, "127", "ChartAnnotation") }

func c2PartsDemo(log func(string), id, name string) {
	notes := []chart.ChartNote{}
	if id == "127" {
		notes = []chart.ChartNote{
			{Kind: chart.NoteHLine, Value: 50, Text: "Goal", Draggable: true},
			{Kind: chart.NoteVLine, Value: 3, Text: "Advent", Draggable: true},
			{Kind: chart.NoteBand, Value: 6, End: 8, Text: "Lent", Draggable: true},
			{Kind: chart.NoteText, Value: 1, End: 90, Text: "Feast", Draggable: true},
		}
	}
	st := c2PartsState{status: ui.NewSignal("Ready"), kind: ui.NewSignal("Linear"), disabled: ui.NewSignal(false), crosshair: ui.NewSignal(true),
		draggable: ui.NewSignal(true), fixed: ui.NewSignal(false), minor: ui.NewSignal(2.0), notes: ui.NewSignalFunc(notes, slices.Equal[[]chart.ChartNote])}
	c1Section(name, func() {
		c2Check(st.disabled, "Disabled", log)
		switch id {
		case "123":
			c2Check(st.crosshair, "Crosshair", log)
		case "124":
			c2Select(st.kind, "Axis kind", []string{"Linear", "Log", "Time", "Category"}, log)
			c2Check(st.fixed, "Fixed ticks", log)
		case "125":
			c2Number(st.minor, "Minor", 0, 8, 1, log)
		case "127":
			c2Check(st.draggable, "Draggable", log).OnChange(func() {
				next := slices.Clone(st.notes.Peek())
				for i := range next {
					next[i].Draggable = st.draggable.Peek()
				}
				st.notes.Set(next)
			})
		}
	}, func() {
		f, show := c2Frame(name, st.status, log)
		ui.Column().Disabled(st.disabled).Children(func() {
			type look struct {
				kind  string
				fixed bool
				minor int
			}
			ui.DynamicOn(func() look { return look{st.kind.Get(), st.fixed.Get(), int(st.minor.Get())} }, func(l look) {
				c2PartsChart(c1Log(log, name, f), show, st, id, l.kind, l.fixed, l.minor, log)
			})
		})
		if id == "127" {
			ui.Text(func() string {
				n := st.notes.Get()
				return fmt.Sprintf("Goal %.1f · Advent %.1f · Lent %.1f–%.1f · Feast %.1f, %.1f", n[0].Value, n[1].Value, n[2].Value, n[2].End, n[3].Value, n[3].End)
			})
		}
	})
}

func c2PartsChart(frame chart.ChartFrame, show func() bool, st c2PartsState, id, kind string, fixed bool, minor int, log func(string)) {
	xo := chart.ChartAxisOptions{Max: 10}
	yo := chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100}
	pts := [][2]float64{{2, 30}, {5, 80}, {8, 55}}
	if id == "124" {
		switch kind {
		case "Log":
			yo.Kind, yo.Min = chart.AxisLog, 1
		case "Time":
			xo.Kind = chart.AxisTime
			xo.From = time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
			xo.To = xo.From.Add(10 * time.Hour)
			for i := range pts {
				pts[i][0] = float64(xo.From.Unix()) + pts[i][0]*3600
			}
		case "Category":
			xo.Kind, xo.Categories = chart.AxisCategory, []string{"Nave", "Choir", "Crypt"}
			for i := range pts {
				pts[i][0] = float64(i)
			}
		}
		if fixed {
			yo.Ticks = []float64{10, 50, 90}
		}
	}
	x, y := chart.ChartAxis(xo), chart.ChartAxis(yo)
	grid := chart.ChartGrid(chart.ChartGridOptions{Y: &y, Minor: minor})
	hair := chart.ChartCrosshair(chart.ChartCrosshairOptions{X: &x, Y: &y})
	annotation := chart.ChartAnnotation(st.notes, chart.ChartAnnotationOptions{X: &x, Y: &y})
	plotOf := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + 64, Y: r.Y + 16, W: max(1, r.W-100), H: max(1, r.H-56)}
	}
	at := func(r ui.Rect, i int) (float32, float32) {
		plot := plotOf(r)
		return x.Map(plot, pts[i][0]), y.Map(plot, pts[i][1])
	}
	colors := func() []s.Color { return internal.Palette(core.Resolved()) }
	spec := chart.ChartSpec{
		Pick: func(r ui.Rect, px, py float32) int {
			return hair.Snap(len(pts), func(i int) (float32, float32) { return at(r, i) }, px, py)
		},
		Anchor:  at,
		Readout: func(i int) string { return fmt.Sprintf("x %s · y %s", x.Label(pts[i][0]), y.Label(pts[i][1])) },
		Tooltip: func(i int) []chart.ChartTooltipLine {
			pal := colors()
			return []chart.ChartTooltipLine{{Text: x.Label(pts[i][0])}, {Text: "Pews " + y.Label(pts[i][1]), Color: pal[0]}, {Text: "Candles " + y.Label(pts[i][1]/2), Color: pal[1], Shape: 1}}
		},
		Input: func(plot ui.Element) {
			annotation.Drag(plot, plotOf)
			plot.OnChange(func() { log("ChartAnnotation: moved") })
			ui.Effect(func() {
				st.crosshair.Get()
				plot.Repaint()
			})
		},
		Draw: func(p *ui.Painter, r ui.Rect, active int) {
			plot := plotOf(r)
			grid.Draw(p, plot)
			x.Draw(p, plot)
			y.Draw(p, plot)
			annotation.Draw(p, plot)
			pal := colors()
			for i := range pts {
				px, py := at(r, i)
				internal.Marker(p, i, px, py, 10, pal[i])
			}
			if id == "123" && st.crosshair.Peek() && active >= 0 {
				px, py := at(r, active)
				hair.Draw(p, plot, px, py)
			}
		},
	}
	chart.Chart(frame, func() chart.ChartSpec {
		now := spec
		if show() {
			now.Marks = len(pts)
		}
		return now
	})
}
