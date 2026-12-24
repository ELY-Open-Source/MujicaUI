package devtools_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/devtools"
)

func ExampleLogStream() {
	view := func() {
		lines := []code.LogLine{{ID: "1", Level: code.LogInfo, Text: "server ready"}, {ID: "2", Level: code.LogWarn, Text: "slow query"}}
		state := ui.NewSignal(devtools.LogStreamState{})
		devtools.LogStream(lines, state, devtools.LogStreamOptions{}).OnChange(func() { fmt.Println("filter changed") })
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleJsonEditor() {
	view := func() {
		text := ui.NewSignal(`{"port":8080,"ready":true}`)
		devtools.JsonEditor(text, devtools.JsonEditorOptions{OnCheck: func(valid bool, line, column int) {
			fmt.Println("valid", valid)
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleAlertList() {
	alerts := []devtools.AlertItem{{ID: "cpu", Title: "CPU usage high", Level: devtools.AlertWarning, Source: "worker", At: time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)}}
	view := func() {
		devtools.AlertList(alerts, devtools.AlertListOptions{
			OnAck:     func(id string) { fmt.Println("ack", id) },
			OnSilence: func(id string) { fmt.Println("silence", id) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleIncidentCard() {
	incident := devtools.Incident{Title: "API latency", Status: devtools.IncidentMonitoring, Impact: devtools.ImpactMinor, Updates: []devtools.IncidentUpdate{{ID: "1", Status: devtools.IncidentIdentified, Text: "Slow query located"}, {ID: "2", Status: devtools.IncidentMonitoring, Text: "Recovery observed"}}}
	view := func() {
		devtools.IncidentCard(func() devtools.Incident { return incident })
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleDashboardFilterBar() {
	opts := devtools.DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "db"}}
	view := func() {
		filters := ui.NewSignalFunc(devtools.DashboardFilters{}, nil)
		devtools.DashboardFilterBar(filters, opts).OnChange(func() { fmt.Println("filters changed") })
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleJsonViewer() {
	view := func() {
		state := ui.NewSignalFunc(devtools.JsonViewerState{}, nil)
		devtools.JsonViewer(`{"server":{"port":8080},"ready":true}`, state, devtools.JsonViewerOptions{
			OnCopy: func(string) { fmt.Println("path copied") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleApiRequestBuilder() {
	view := func() {
		request := ui.NewSignalFunc(devtools.ApiRequest{Method: "POST", URL: "https://example.com/api", Headers: []devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}}, nil)
		devtools.ApiRequestBuilder(request, devtools.ApiRequestBuilderOptions{
			OnSend: func() { fmt.Println("send", request.Peek().Method) },
		}).OnChange(func() { fmt.Println("request changed") })
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}

func ExampleKeyValueInput() {
	view := func() {
		rows := ui.NewSignalFunc([]devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}, nil)
		devtools.KeyValueInput(rows, devtools.KeyValueInputOptions{}).OnChange(func() { fmt.Println("rows", len(rows.Peek())) })
	}
	ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
}
