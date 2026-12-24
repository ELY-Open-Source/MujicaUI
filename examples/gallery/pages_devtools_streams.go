package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/devtools"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func devLogStreamDemo(log func(string)) {
	dtSection("LogStream", func() {
		set := devControls("447", log, false)
		lines := ui.NewSignalFunc([]code.LogLine{{ID: "1", Level: code.LogInfo, Text: "server ready"}, {ID: "2", Level: code.LogWarn, Text: "slow query"}}, nil)
		stream := ui.NewSignal(devtools.LogStreamState{})
		input.Button("Append line", func() {
			all := lines.Peek()
			lines.Set(append(slices.Clone(all), code.LogLine{ID: fmt.Sprint(len(all) + 1), Time: ui.Current().Now(), Level: code.LogInfo, Text: fmt.Sprintf("request %d completed", len(all))}))
			log("line appended")
		}, input.ButtonOptions{})
		devPreview(set, func() {
			devtools.LogStream(devOrNone(set, lines.Get), stream, devtools.LogStreamOptions{}).OnChange(func() { log("pause or level changed") })
		})
	})
}

func devTraceWaterfallDemo(log func(string)) {
	dtSection("TraceWaterfall", func() {
		set := devControls("448", log, false)
		spans := []devtools.WaterfallSpan{{ID: "root", Name: "GET /api", Service: "gateway", Duration: 320 * time.Millisecond}, {ID: "db", Parent: "root", Name: "Query", Service: "database", Start: 40 * time.Millisecond, Duration: 90 * time.Millisecond}, {ID: "pay", Parent: "root", Name: "Charge", Service: "payments", Start: 230 * time.Millisecond, Duration: 80 * time.Millisecond, Error: true}}
		devPreview(set, func() {
			devtools.TraceWaterfall(devOrNone(set, func() []devtools.WaterfallSpan { return spans }), devtools.TraceWaterfallOptions{}).OnChange(func() { log("span selected") })
		})
	})
}

func devSystemMonitorDemo(log func(string)) {
	dtSection("SystemMonitor", func() {
		set := devControls("450", log, true)
		var first []time.Time
		start := []devtools.MonitorMetric{{ID: "cpu", Name: "CPU", Unit: "%"}, {ID: "memory", Name: "Memory", Unit: "GB"}}
		for i := range 20 {
			first = append(first, time.Date(2026, 10, 5, 9, 0, i*5, 0, time.UTC))
			start[0].Samples = append(start[0].Samples, 40+float64(i%7)*3)
			start[1].Samples = append(start[1].Samples, 3.2+float64(i)*0.02)
		}
		times, metrics := ui.NewSignalFunc(first, nil), ui.NewSignalFunc(start, nil)
		input.Button("Append sample", func() {
			at := times.Peek()
			times.Set(append(slices.Clone(at), at[len(at)-1].Add(5*time.Second)))
			all := slices.Clone(metrics.Peek())
			for i := range all {
				last := all[i].Samples[len(all[i].Samples)-1]
				all[i].Samples = append(slices.Clone(all[i].Samples), last+0.1)
			}
			metrics.Set(all)
			log("sample appended")
		}, input.ButtonOptions{})
		devPreview(set, func() {
			devtools.SystemMonitor(devOrNone(set, times.Get), devOrNone(set, metrics.Get), devtools.SystemMonitorOptions{Status: set.status.Get,
				Error:   func() string { return "Agent offline" },
				OnRetry: func() { log("retry requested") },
			})
		})
	})
}

func devRefreshIntervalSelectorDemo(log func(string)) {
	dtSection("RefreshIntervalSelector", func() {
		set := devControls("451", log, false)
		interval, refreshing := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
		devCheck(refreshing, "Refreshing", "refresh state changed", log)
		devPreview(set, func() {
			devtools.RefreshIntervalSelector(interval, func() { log("refresh requested") }, devtools.RefreshIntervalSelectorOptions{Refreshing: refreshing.Get}).
				OnChange(func() { log("interval changed") })
		})
	})
}

func devDashboardFilterBarDemo(log func(string)) {
	dtSection("DashboardFilterBar", func() {
		set := devControls("452", log, false)
		filters := ui.NewSignalFunc(devtools.DashboardFilters{}, nil)
		// An empty set of choices takes the chosen ones with it.
		ui.Watch(set.empty.Get, func(empty, _ bool) {
			if empty {
				filters.Set(devtools.DashboardFilters{})
			}
		})
		devPreview(set, func() {
			ui.DynamicOn(set.empty.Get, func(empty bool) {
				opts := devtools.DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "db", "web"}}
				if empty {
					opts.Envs, opts.Tags = nil, nil
				}
				devtools.DashboardFilterBar(filters, opts).OnChange(func() { log("filters changed") })
			})
		})
	})
}
