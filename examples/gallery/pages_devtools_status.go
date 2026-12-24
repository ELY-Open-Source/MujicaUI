package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/devtools"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

type devDemoSettings struct {
	disabled *ui.Signal[bool]
	status   *ui.Signal[data.DataStatus]
	empty    *ui.Signal[bool]
}

func devControls(id string, log func(string), states bool) devDemoSettings {
	set := devDemoSettings{ui.NewSignal(false), ui.NewSignal(data.DataReady), ui.NewSignal(false)}
	dtControls(func() {
		devCheck(set.disabled, "Disabled", "disabled changed", log)
		switch id {
		case "451", "454", "456", "458":
		default:
			devCheck(set.empty, "Empty data", "data state changed", log)
		}
		if states {
			options := []input.SelectOption[data.DataStatus]{{Value: data.DataReady, Label: "Ready"}, {Value: data.DataLoading, Label: "Loading"}, {Value: data.DataFailed, Label: "Failed"}}
			input.Select(set.status, options, input.SelectOptions{Label: "Status"}).OnChange(func() { log("status changed") })
		}
	})
	return set
}

func devPreview(set devDemoSettings, build func()) {
	ui.Column().Disabled(set.disabled).Style(s.Gap(8)).Children(build)
}

// devOrNone gives all, or nothing while the empty switch is on.
func devOrNone[T any](set devDemoSettings, all func() []T) func() []T {
	return func() []T {
		if set.empty.Get() {
			return nil
		}
		return all()
	}
}

func devStatCardDemo(log func(string)) {
	dtSection("StatCard", func() {
		set := devControls("442", log, true)
		lower := ui.NewSignal(false)
		devCheck(lower, "Lower is better", "change direction updated", log)
		devPreview(set, func() {
			value := func() string {
				if set.empty.Get() {
					return "—"
				}
				return "12,480"
			}
			trend := devOrNone(set, func() []float64 { return []float64{3, 5, 4, 8, 7, 9} })
			ui.DynamicOn(lower.Get, func(less bool) {
				devtools.StatCard(value, devtools.StatCardOptions{Label: "Requests", LowerIsBetter: less, Trend: trend,
					Change:    func() float64 { return 0.12 },
					HasChange: func() bool { return true },
					Status:    set.status.Get,
					Error:     func() string { return "Source unreachable" },
					OnRetry:   func() { log("retry requested") },
				})
			})
		})
	})
}

func devAlertListDemo(log func(string)) {
	dtSection("AlertList", func() {
		set := devControls("443", log, false)
		now := ui.Current().Now()
		alerts := ui.NewSignalFunc([]devtools.AlertItem{{ID: "cpu", Title: "CPU usage high", Level: devtools.AlertWarning, Source: "worker", At: now}, {ID: "api", Title: "API unavailable", Level: devtools.AlertCritical, Source: "gateway", At: now}}, nil)
		edit := func(id string, change func(*devtools.AlertItem)) {
			all := slices.Clone(alerts.Peek())
			for i := range all {
				if all[i].ID == id {
					change(&all[i])
				}
			}
			alerts.Set(all)
		}
		devPreview(set, func() {
			devtools.AlertList(devOrNone(set, alerts.Get), devtools.AlertListOptions{
				OnAck: func(id string) {
					edit(id, func(a *devtools.AlertItem) { a.Acked = true })
					log("acknowledged " + id)
				},
				OnSilence: func(id string) {
					until := ui.Current().Now().Add(time.Hour)
					edit(id, func(a *devtools.AlertItem) { a.Silence = until })
					log("silenced " + id)
				},
			})
		})
	})
}

func devIncidentCardDemo(log func(string)) {
	dtSection("IncidentCard", func() {
		set := devControls("444", log, false)
		status := ui.NewSignal(devtools.IncidentMonitoring)
		choices := []input.SelectOption[devtools.IncidentStatus]{{Value: devtools.IncidentInvestigating, Label: "Investigating"}, {Value: devtools.IncidentIdentified, Label: "Identified"}, {Value: devtools.IncidentMonitoring, Label: "Monitoring"}, {Value: devtools.IncidentResolved, Label: "Resolved"}}
		input.Select(status, choices, input.SelectOptions{Label: "Incident status"}).OnChange(func() { log("incident status changed") })
		devPreview(set, func() {
			updates := devOrNone(set, func() []devtools.IncidentUpdate {
				return []devtools.IncidentUpdate{{ID: "1", Status: devtools.IncidentIdentified, Text: "Slow query located"}, {ID: "2", Status: devtools.IncidentMonitoring, Text: "Recovery observed"}}
			})
			devtools.IncidentCard(func() devtools.Incident {
				return devtools.Incident{Title: "API latency", Status: status.Get(), Impact: devtools.ImpactMinor, Updates: updates()}
			})
		})
	})
}

func devUptimeBarDemo(log func(string)) {
	dtSection("UptimeBar", func() {
		set := devControls("445", log, true)
		days := make([]devtools.UptimeDay, 30)
		start := core.Date{Year: 2026, Month: 10, Day: 1}
		for i := range days {
			days[i] = devtools.UptimeDay{Date: start.AddDays(i), Uptime: 1}
		}
		days[7].Uptime, days[7].Note = 0.91, "2 h outage"
		days[12].Uptime = 0.98
		devPreview(set, func() {
			devtools.UptimeBar(devOrNone(set, func() []devtools.UptimeDay { return days }), devtools.UptimeBarOptions{Frame: chart.ChartFrame{
				Label: "API uptime", Status: set.status.Get,
				Error:   func() string { return "Source unreachable" },
				OnPoint: func(i int) { log(fmt.Sprintf("day %d", i)) },
				OnRetry: func() { log("retry requested") },
			}})
		})
	})
}

func devServiceStatusDemo(log func(string)) {
	dtSection("ServiceStatus", func() {
		set := devControls("446", log, false)
		health := ui.NewSignal(devtools.ServiceDegraded)
		choices := []input.SelectOption[devtools.ServiceHealth]{{Value: devtools.ServiceOperational, Label: "Operational"}, {Value: devtools.ServiceDegraded, Label: "Degraded"}, {Value: devtools.ServiceOutage, Label: "Outage"}}
		input.Select(health, choices, input.SelectOptions{Label: "Search health"}).OnChange(func() { log("service health changed") })
		devPreview(set, func() {
			services := devOrNone(set, func() []devtools.ServiceItem {
				return []devtools.ServiceItem{{ID: "api", Name: "API", Health: devtools.ServiceOperational}, {ID: "search", Name: "Search", Health: health.Get(), Note: "Search cluster"}}
			})
			devtools.ServiceStatus(services, devtools.ServiceStatusOptions{})
		})
	})
}

func devResourceGaugeDemo(log func(string)) {
	dtSection("ResourceGauge", func() {
		set := devControls("449", log, true)
		used := ui.NewSignal(45.0)
		number, _ := input.NumberInput(used, input.NumberInputOptions{Min: 0, Max: 100, Step: 5, Label: "CPU usage"})
		number.OnChange(func() { log("resource reading changed") })
		devPreview(set, func() {
			readings := devOrNone(set, func() []devtools.ResourceReading {
				return []devtools.ResourceReading{{ID: "cpu", Name: "CPU", Used: used.Get(), Total: 100}, {ID: "memory", Name: "Memory", Used: 6.4, Total: 8, Unit: "GB"}, {ID: "disk", Name: "Disk", Used: 470, Total: 500, Unit: "GB"}}
			})
			devtools.ResourceGauge(readings, devtools.ResourceGaugeOptions{Status: set.status.Get,
				Error:   func() string { return "Source unreachable" },
				OnRetry: func() { log("retry requested") },
			})
		})
	})
}
