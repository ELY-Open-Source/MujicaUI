package chart

import (
	"bytes"
	"image/png"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// ChartExportOptions configure a ChartExport.
type ChartExportOptions struct {
	// Width and Height are the image size in DIPs; required.
	Width, Height int
	// Scale is device pixels per DIP; 0 means 2.
	Scale float32
}

// ChartExport returns a PNG rendered in the current theme; call it while a window's view is made or in its handlers.
func ChartExport(chart func(), opts ChartExportOptions) ([]byte, error) {
	if chart == nil || opts.Width <= 0 || opts.Height <= 0 || opts.Scale < 0 || math.IsNaN(float64(opts.Scale)) || math.IsInf(float64(opts.Scale), 0) {
		panic("mujica: ChartExport needs a chart, a positive size and Scale ≥ 0")
	}
	scale := opts.Scale
	if scale == 0 {
		scale = 2
	}
	settings := core.CurrentSettings()
	view := func() {
		core.Use(func() core.Settings { return settings }, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(core.Tokens().Surface), s.Padding(core.Density().Unit()*4)).Children(chart)
		})
	}
	tester := ui.NewTesterWith(view, float32(opts.Width), float32(opts.Height), ui.TesterOptions{Preferences: ui.Current().Preferences()})
	tester.SetScale(scale)
	var buf bytes.Buffer
	if err := png.Encode(&buf, tester.Image()); err != nil {
		return nil, err
	}
	slog.Debug("mujica: chart_export png", "bytes", buf.Len(), "width", opts.Width, "height", opts.Height)
	return buf.Bytes(), nil
}
