package devtools

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

// ResourceReading is one resource's current use.
type ResourceReading struct {
	// ID lasts as long as the resource.
	ID string
	// Name is required, as "CPU".
	Name        string
	Used, Total float64
	// Unit follows the amounts, as "GB"; empty shows percent only.
	Unit string
}

// ResourceGaugeOptions configure a ResourceGauge; thresholds are fractions of Total.
type ResourceGaugeOptions struct {
	// Warn and Critical default to 0.7 and 0.9.
	Warn, Critical float64
	// Height of each dial; zero means 150.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

// resourceDial is what remakes a dial; its amounts are read by ID.
type resourceDial struct{ id, name, unit string }

// ResourceGauge shows resource usage with named threshold bands.
func ResourceGauge[V ui.ListValue[ResourceReading]](readings V, opts ResourceGaugeOptions) ui.Element {
	warn, crit := opts.Warn, opts.Critical
	if warn == 0 {
		warn = 0.7
	}
	if crit == 0 {
		crit = 0.9
	}
	if !(0 < warn && warn < crit && crit < 1) || opts.Height < 0 {
		panic("mujica: ResourceGauge needs 0 < Warn < Critical < 1 and Height >= 0")
	}
	read := core.List[ResourceReading](readings)
	if read == nil {
		panic("mujica: ResourceGauge requires non-nil readings")
	}
	var status func() data.DataStatus
	if opts.Status != nil {
		status = func() data.DataStatus {
			st := opts.Status()
			if st != data.DataReady && st != data.DataLoading && st != data.DataFailed {
				panic("mujica: ResourceGauge needs a known status")
			}
			return st
		}
		ui.Effect(func() { status() })
	}
	h := opts.Height
	if h == 0 {
		h = 150
	}
	all := ui.NewMemoFunc(func() map[string]ResourceReading {
		list := read()
		byID := make(map[string]ResourceReading, len(list))
		for i, r := range list {
			if r.Name == "" || !(r.Total > 0) || r.Used < 0 || r.Used > r.Total || math.IsNaN(r.Used) || math.IsInf(r.Used, 0) || math.IsInf(r.Total, 0) {
				panic(fmt.Sprintf("mujica: ResourceGauge reading %d needs a Name and 0 <= Used <= Total", i))
			}
			byID[r.ID] = r
		}
		core.Unique(list, func(r ResourceReading) string { return r.ID }, "mujica: ResourceGauge")
		return byID
	}, nil)
	dials := ui.NewMemoFunc(func() []resourceDial {
		all.Get()
		var out []resourceDial
		for _, r := range read() {
			out = append(out, resourceDial{r.ID, r.Name, r.Unit})
		}
		return out
	}, slices.Equal[[]resourceDial])
	retry := func() {
		slog.Debug("mujica: resource_gauge retry")
		if opts.OnRetry != nil {
			opts.OnRetry()
		}
	}
	u := core.Density().Unit()
	row := ui.Row().Style(s.Wrap(true), s.Gap(u*4), s.NoShrink(true))
	return row.Children(func() {
		ui.Show(func() bool { return len(dials.Get()) == 0 }, func() {
			ui.Column().Style(s.Height(h)).Children(func() {
				data.DataPlaceholder(status, opts.Error, nil, core.Msg("resource_gauge.empty"), retry)
			})
		}, func() {
			ui.For(dials, func(d resourceDial) string { return d.id }, func(d resourceDial) {
				ui.Column().Style(s.Width(200), s.Gap(u), s.Align(s.Center)).Children(func() {
					ui.Text(d.name).Style(s.FontWeight(600))
					percent := func() float64 {
						// A dial on its way out has no reading left.
						r, ok := all.Get()[d.id]
						if !ok {
							return 0
						}
						return r.Used / r.Total * 100
					}
					chart.Gauge(percent, chart.GaugeOptions{
						Frame: chart.ChartFrame{Label: d.name, Height: h, Status: status, Error: opts.Error, OnRetry: retry}, Min: 0, Max: 100, Unit: "%",
						Format: func(v float64) string { return fmt.Sprintf("%.0f", v) },
						Segments: []chart.GaugeSegment{
							{To: warn * 100, Label: core.Msg("resource_gauge.normal"), Tone: chart.GaugeGood},
							{To: crit * 100, Label: core.Msg("resource_gauge.high"), Tone: chart.GaugeWarning},
							{To: 100, Label: core.Msg("resource_gauge.critical"), Tone: chart.GaugeDanger},
						},
					})
					if d.unit != "" {
						agent.AgentCaption(func() string {
							r := all.Get()[d.id]
							return fmt.Sprintf("%s / %s %s", agent.SandboxNum(r.Used), agent.SandboxNum(r.Total), d.unit)
						})
					}
				})
			})
		})
	})
}
