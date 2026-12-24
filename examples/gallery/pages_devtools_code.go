package main

const devStatCardCode = `value := "12,480"
opts := devtools.StatCardOptions{
	Label:     "Requests",
	Change:    func() float64 { return 0.12 },
	HasChange: func() bool { return true },
	Trend:     func() []float64 { return []float64{3, 5, 4, 8} },
	OnRetry:   func() { fmt.Println("retry") },
}
view := func() {
	devtools.StatCard(value, opts)
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devAlertListCode = `alerts := []devtools.AlertItem{{ID: "cpu", Title: "CPU usage high", Level: devtools.AlertWarning, Source: "worker", At: time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)}}
view := func() {
	devtools.AlertList(alerts, devtools.AlertListOptions{
		OnAck:     func(id string) { fmt.Println("ack", id) },
		OnSilence: func(id string) { fmt.Println("silence", id) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devIncidentCardCode = `incident := devtools.Incident{Title: "API latency", Status: devtools.IncidentMonitoring, Impact: devtools.ImpactMinor, Updates: []devtools.IncidentUpdate{{ID: "1", Status: devtools.IncidentIdentified, Text: "Slow query located"}, {ID: "2", Status: devtools.IncidentMonitoring, Text: "Recovery observed"}}}
view := func() {
	devtools.IncidentCard(func() devtools.Incident { return incident })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devUptimeBarCode = `days := []devtools.UptimeDay{{Date: core.Date{Year: 2026, Month: 10, Day: 1}, Uptime: 1}, {Date: core.Date{Year: 2026, Month: 10, Day: 2}, Uptime: 0.91, Note: "Recovery"}}
view := func() {
	devtools.UptimeBar(days, devtools.UptimeBarOptions{Frame: chart.ChartFrame{
		Label:   "API uptime",
		OnPoint: func(i int) { fmt.Println("day", i) },
		OnRetry: func() { fmt.Println("retry") },
	}})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devServiceStatusCode = `services := []devtools.ServiceItem{{ID: "api", Name: "API", Health: devtools.ServiceOperational}, {ID: "search", Name: "Search", Health: devtools.ServiceDegraded, Note: "Slow queries"}}
view := func() {
	devtools.ServiceStatus(services, devtools.ServiceStatusOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devLogStreamCode = `lines := []code.LogLine{{ID: "1", Level: code.LogInfo, Text: "server ready"}, {ID: "2", Level: code.LogWarn, Text: "slow query"}}
state := ui.NewSignal(devtools.LogStreamState{})
view := func() {
	devtools.LogStream(lines, state, devtools.LogStreamOptions{}).OnChange(func() { fmt.Println("filter changed") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devTraceWaterfallCode = `spans := []devtools.WaterfallSpan{{ID: "root", Name: "GET /api", Service: "gateway", Duration: 200 * time.Millisecond}, {ID: "db", Parent: "root", Name: "Query", Service: "database", Start: 20 * time.Millisecond, Duration: 80 * time.Millisecond}}
view := func() {
	devtools.TraceWaterfall(spans, devtools.TraceWaterfallOptions{}).OnChange(func() { fmt.Println("span selected") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devResourceGaugeCode = `readings := []devtools.ResourceReading{{ID: "cpu", Name: "CPU", Used: 45, Total: 100}, {ID: "memory", Name: "Memory", Used: 6.4, Total: 8, Unit: "GB"}, {ID: "disk", Name: "Disk", Used: 470, Total: 500, Unit: "GB"}}
view := func() {
	devtools.ResourceGauge(readings, devtools.ResourceGaugeOptions{OnRetry: func() { fmt.Println("retry") }})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devSystemMonitorCode = `times := []time.Time{time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC), time.Date(2026, 10, 5, 9, 0, 5, 0, time.UTC)}
metrics := []devtools.MonitorMetric{{ID: "cpu", Name: "CPU", Unit: "%", Samples: []float64{42, 51}}, {ID: "memory", Name: "Memory", Unit: "GB", Samples: []float64{3.2, 3.4}}}
view := func() {
	devtools.SystemMonitor(times, metrics, devtools.SystemMonitorOptions{OnRetry: func() { fmt.Println("retry") }})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devRefreshIntervalSelectorCode = `interval := ui.NewSignal(30 * time.Second)
view := func() {
	devtools.RefreshIntervalSelector(interval, func() { fmt.Println("refresh") }, devtools.RefreshIntervalSelectorOptions{}).
		OnChange(func() { fmt.Println("interval", interval.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devDashboardFilterBarCode = `filters := ui.NewSignalFunc(devtools.DashboardFilters{}, nil)
opts := devtools.DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "db"}}
view := func() {
	devtools.DashboardFilterBar(filters, opts).OnChange(func() { fmt.Println("filters changed") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devJsonViewerCode = `data := ` + "`" + `{"server":{"port":8080},"ready":true}` + "`" + `
state := ui.NewSignalFunc(devtools.JsonViewerState{}, nil)
view := func() {
	devtools.JsonViewer(data, state, devtools.JsonViewerOptions{
		OnCopy: func(string) { fmt.Println("path copied") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devJsonEditorCode = `text := ui.NewSignal(` + "`" + `{"port":8080,"ready":true}` + "`" + `)
view := func() {
	devtools.JsonEditor(text, devtools.JsonEditorOptions{OnCheck: func(valid bool, line, column int) {
		fmt.Println("valid", valid)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devSchemaTreeCode = `roots := []devtools.SchemaNode{{Name: "app", Children: []devtools.SchemaNode{{Name: "users", Kind: devtools.SchemaTable, Children: []devtools.SchemaNode{{Name: "id", Kind: devtools.SchemaColumn, Detail: "bigint"}, {Name: "users_pk", Kind: devtools.SchemaIndex, Detail: "(id)"}}}}}}
state := ui.NewSignal(devtools.SchemaTreeState{})
view := func() {
	devtools.SchemaTree(state, roots, devtools.SchemaTreeOptions{}).OnChange(func() {
		path, _ := state.Peek().Selected()
		fmt.Println("selected", path)
	})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devApiRequestBuilderCode = `request := ui.NewSignalFunc(devtools.ApiRequest{Method: "POST", URL: "https://example.com/api", Headers: []devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}}, nil)
view := func() {
	devtools.ApiRequestBuilder(request, devtools.ApiRequestBuilderOptions{
		OnSend: func() { fmt.Println("send", request.Peek().Method) },
	}).OnChange(func() { fmt.Println("request changed") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devResponseViewerCode = `response := &devtools.ApiResponse{Status: 200, Duration: 182 * time.Millisecond, Size: 32, Body: ` + "`" + `{"ready":true}` + "`" + `, Headers: []devtools.KeyValue{{Key: "Content-Type", Value: "application/json"}}}
view := func() {
	devtools.ResponseViewer(func() *devtools.ApiResponse { return response }, devtools.ResponseViewerOptions{OnRetry: func() { fmt.Println("retry") }})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`

const devKeyValueInputCode = `rows := ui.NewSignalFunc([]devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}, nil)
view := func() {
	devtools.KeyValueInput(rows, devtools.KeyValueInputOptions{}).OnChange(func() { fmt.Println("rows", len(rows.Peek())) })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)`
