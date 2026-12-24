//go:build mujica_old

package devtools_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/devtools"
)

func ExampleStatCard() {
	value := "12,480"
	opts := devtools.StatCardOptions{Label: "Requests", Change: 0.12, HasChange: true, Trend: []float64{3, 5, 4, 8}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if devtools.StatCard(c, value, opts).Changed() {
			fmt.Println("retry")
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleAlertList() {
	alerts := []devtools.AlertItem{{ID: "cpu", Title: "CPU usage high", Level: devtools.AlertWarning, Source: "worker", At: time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := devtools.AlertList(c, alerts, devtools.AlertListOptions{})
		if r.Ack != "" {
			fmt.Println("ack", r.Ack)
		}
		if r.Silence != "" {
			fmt.Println("silence", r.Silence)
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleIncidentCard() {
	incident := devtools.Incident{Title: "API latency", Status: devtools.IncidentMonitoring, Impact: devtools.ImpactMinor, Updates: []devtools.IncidentUpdate{{Status: devtools.IncidentIdentified, Text: "Slow query located"}, {Status: devtools.IncidentMonitoring, Text: "Recovery observed"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		devtools.IncidentCard(c, incident)
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleServiceStatus() {
	services := []devtools.ServiceItem{{Name: "API", Health: devtools.ServiceOperational}, {Name: "Search", Health: devtools.ServiceDegraded, Note: "Slow queries"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		devtools.ServiceStatus(c, services, devtools.ServiceStatusOptions{})
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleDashboardFilterBar() {
	var filters devtools.DashboardFilters
	opts := devtools.DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "db"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if devtools.DashboardFilterBar(c, &filters, opts).Changed() {
			fmt.Println("filters changed")
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleJsonViewer() {
	data := `{"server":{"port":8080},"ready":true}`
	var state devtools.JsonViewerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := devtools.JsonViewer(c, data, &state, devtools.JsonViewerOptions{})
		if r.Copied != "" {
			fmt.Println("path copied")
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleApiRequestBuilder() {
	request := devtools.ApiRequest{Method: "POST", URL: "https://example.com/api", Headers: []devtools.KeyValue{{Key: "Accept", Value: "application/json", Enabled: true}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := devtools.ApiRequestBuilder(c, &request, devtools.ApiRequestBuilderOptions{})
		if r.Send {
			fmt.Println("send", request.Method)
		}
		if r.Changed {
			fmt.Println("request changed")
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleResponseViewer() {
	response := &devtools.ApiResponse{Status: 200, Duration: 182 * time.Millisecond, Size: 32, Body: `{"ready":true}`, Headers: []devtools.KeyValue{{Key: "Content-Type", Value: "application/json"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if devtools.ResponseViewer(c, response, devtools.ResponseViewerOptions{}).Changed() {
			fmt.Println("retry")
		}
	}
	ui.Render(view, 720, 480, 1)
}

func ExampleKeyValueInput() {
	rows := []devtools.KeyValue{{Key: "Accept", Value: "application/json", Enabled: true}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if devtools.KeyValueInput(c, &rows, devtools.KeyValueInputOptions{}).Changed() {
			fmt.Println("rows", len(rows))
		}
	}
	ui.Render(view, 720, 480, 1)
}
