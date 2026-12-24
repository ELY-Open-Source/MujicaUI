package devtools

import (
	"fmt"
	"log/slog"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MonitorMetric holds samples aligned with the shared timestamps.
type MonitorMetric struct {
	// ID lasts as long as the metric.
	ID      string
	Name    string
	Unit    string
	Samples []float64
}

// SystemMonitorOptions configure a SystemMonitor.
type SystemMonitorOptions struct {
	// Height of each chart; zero means 110.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

// monitorPanel is what remakes a panel; its samples are read by ID.
type monitorPanel struct{ id, name, unit string }

type monitorData struct {
	times  []time.Time
	panels []monitorPanel
	byID   map[string][]float64
}

// SystemMonitor combines resource charts sampled by the caller.
func SystemMonitor[T ui.ListValue[time.Time], M ui.ListValue[MonitorMetric]](times T, metrics M, opts SystemMonitorOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: SystemMonitor Height is negative")
	}
	readTimes := core.List[time.Time](times)
	if readTimes == nil {
		panic("mujica: SystemMonitor requires non-nil times")
	}
	readMetrics := core.List[MonitorMetric](metrics)
	if readMetrics == nil {
		panic("mujica: SystemMonitor requires non-nil metrics")
	}
	status := ui.NewMemo(func() data.DataStatus {
		st := data.DataReady
		if opts.Status != nil {
			st = opts.Status()
		}
		if st != data.DataReady && st != data.DataLoading && st != data.DataFailed {
			panic("mujica: SystemMonitor Height is negative")
		}
		return st
	})
	all := ui.NewMemoFunc(func() monitorData {
		at, list := readTimes(), readMetrics()
		d := monitorData{times: at, byID: make(map[string][]float64, len(list))}
		for i, m := range list {
			if m.Name == "" || len(m.Samples) != len(at) {
				panic(fmt.Sprintf("mujica: SystemMonitor metric %d needs a Name and one sample per time", i))
			}
			d.panels = append(d.panels, monitorPanel{m.ID, m.Name, m.Unit})
			d.byID[m.ID] = m.Samples
		}
		core.Unique(list, func(m MonitorMetric) string { return m.ID }, "mujica: SystemMonitor")
		return d
	}, nil)
	ui.Effect(func() {
		status.Get()
		all.Get()
	})
	panels := ui.NewMemoFunc(func() []monitorPanel { return all.Get().panels }, slices.Equal[[]monitorPanel])
	h := opts.Height
	if h == 0 {
		h = 110
	}
	retry := func() {
		slog.Debug("mujica: system_monitor retry")
		if opts.OnRetry != nil {
			opts.OnRetry()
		}
	}
	u := core.Density().Unit()
	root := ui.Column().Style(s.NoShrink(true), s.Gap(u*3))
	return root.Children(func() {
		ui.Show(func() bool { return len(panels.Get()) == 0 }, func() {
			ui.Column().Style(s.Height(h)).Children(func() {
				data.DataPlaceholder(status.Get, opts.Error, nil, core.Msg("system_monitor.empty"), retry)
			})
		}, func() {
			ui.For(panels, func(p monitorPanel) string { return p.id }, func(p monitorPanel) {
				monitorChart(p, all, status.Get, h, opts.Error, retry)
			})
		})
	})
}

// monitorChart shows one metric's latest sample and history.
func monitorChart(p monitorPanel, all *ui.Memo[monitorData], status func() data.DataStatus, h float32, errText func() string, retry func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	last := func() float64 {
		if v := all.Get().byID[p.id]; len(v) > 0 {
			return v[len(v)-1]
		}
		return math.NaN()
	}
	ui.Column().Style(s.Gap(u)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(p.name).Style(s.FontWeight(600), s.Grow(1))
			ui.Show(func() bool { return !math.IsNaN(last()) && status() == data.DataReady }, func() {
				ui.Text(func() string { return fmt.Sprintf("%s %s", agent.SandboxNum(last()), p.unit) }).
					Style(s.FontFeatures("tnum"), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.TextColor(k.Text)).Role(ui.RoleStatus)
			})
		})
		series := func() []chart.ChartSeries { return []chart.ChartSeries{{Name: p.name, Values: all.Get().byID[p.id]}} }
		chart.LineChart(series, chart.LineChartOptions{
			Frame:  chart.ChartFrame{Label: p.name, Height: h, Status: status, Error: errText, OnRetry: retry},
			Times:  func() []time.Time { return all.Get().times },
			Format: func(v float64) string { return agent.SandboxNum(v) + " " + p.unit },
		})
	})
}
