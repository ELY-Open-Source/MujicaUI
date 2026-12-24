package devtools_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/devtools"
)

func ExampleUptimeBar() {
	days := []devtools.UptimeDay{{Date: core.Date{Year: 2026, Month: 10, Day: 1}, Uptime: 1}, {Date: core.Date{Year: 2026, Month: 10, Day: 2}, Uptime: 0.91, Note: "Recovery"}}
	view := func() {
		core.Use(nil, func() {
			devtools.UptimeBar(days, devtools.UptimeBarOptions{Frame: chart.ChartFrame{
				Label:   "API uptime",
				OnPoint: func(i int) { fmt.Println("day", i) },
				OnRetry: func() { fmt.Println("retry") },
			}})
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleTraceWaterfall() {
	spans := []devtools.WaterfallSpan{{ID: "root", Name: "GET /api", Service: "gateway", Duration: 200 * time.Millisecond}, {ID: "db", Parent: "root", Name: "Query", Service: "database", Start: 20 * time.Millisecond, Duration: 80 * time.Millisecond}}
	view := func() {
		core.Use(nil, func() {
			devtools.TraceWaterfall(spans, devtools.TraceWaterfallOptions{}).OnChange(func() { fmt.Println("span selected") })
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleResourceGauge() {
	readings := []devtools.ResourceReading{{ID: "cpu", Name: "CPU", Used: 45, Total: 100}, {ID: "memory", Name: "Memory", Used: 6.4, Total: 8, Unit: "GB"}, {ID: "disk", Name: "Disk", Used: 470, Total: 500, Unit: "GB"}}
	view := func() {
		core.Use(nil, func() {
			devtools.ResourceGauge(readings, devtools.ResourceGaugeOptions{OnRetry: func() { fmt.Println("retry") }})
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleSystemMonitor() {
	times := []time.Time{time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC), time.Date(2026, 10, 5, 9, 0, 5, 0, time.UTC)}
	metrics := []devtools.MonitorMetric{{ID: "cpu", Name: "CPU", Unit: "%", Samples: []float64{42, 51}}, {ID: "memory", Name: "Memory", Unit: "GB", Samples: []float64{3.2, 3.4}}}
	view := func() {
		core.Use(nil, func() {
			devtools.SystemMonitor(times, metrics, devtools.SystemMonitorOptions{OnRetry: func() { fmt.Println("retry") }})
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleRefreshIntervalSelector() {
	interval := ui.NewSignal(30 * time.Second)
	view := func() {
		core.Use(nil, func() {
			devtools.RefreshIntervalSelector(interval, func() { fmt.Println("refresh") }, devtools.RefreshIntervalSelectorOptions{}).
				OnChange(func() { fmt.Println("interval", interval.Peek()) })
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleSchemaTree() {
	roots := []devtools.SchemaNode{{Name: "app", Children: []devtools.SchemaNode{{Name: "users", Kind: devtools.SchemaTable, Children: []devtools.SchemaNode{{Name: "id", Kind: devtools.SchemaColumn, Detail: "bigint"}, {Name: "users_pk", Kind: devtools.SchemaIndex, Detail: "(id)"}}}}}}
	state := ui.NewSignal(devtools.SchemaTreeState{})
	view := func() {
		core.Use(nil, func() {
			devtools.SchemaTree(state, roots, devtools.SchemaTreeOptions{}).OnChange(func() {
				path, _ := state.Peek().Selected()
				fmt.Println("selected", path)
			})
		})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleStatCard() {
	value := "12,480"
	opts := devtools.StatCardOptions{
		Label:     "Requests",
		Change:    func() float64 { return 0.12 },
		HasChange: func() bool { return true },
		Trend:     func() []float64 { return []float64{3, 5, 4, 8} },
		OnRetry:   func() { fmt.Println("retry") },
	}
	view := func() {
		core.Use(nil, func() { devtools.StatCard(value, opts) })
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleServiceStatus() {
	services := []devtools.ServiceItem{{ID: "api", Name: "API", Health: devtools.ServiceOperational}, {ID: "search", Name: "Search", Health: devtools.ServiceDegraded, Note: "Slow queries"}}
	view := func() {
		core.Use(nil, func() { devtools.ServiceStatus(services, devtools.ServiceStatusOptions{}) })
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleResponseViewer() {
	response := &devtools.ApiResponse{Status: 200, Duration: 182 * time.Millisecond, Size: 32, Body: `{"ready":true}`, Headers: []devtools.KeyValue{{Key: "Content-Type", Value: "application/json"}}}
	view := func() {
		core.Use(nil, func() {
			devtools.ResponseViewer(func() *devtools.ApiResponse { return response }, devtools.ResponseViewerOptions{OnRetry: func() { fmt.Println("retry") }})
		})
	}
	ui.Render(view, 720, 480, 1)
}
