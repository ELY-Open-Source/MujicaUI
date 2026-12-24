package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/devtools"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// devCheck is a checkbox that logs one event as the user changes it.
func devCheck(v *ui.Signal[bool], label, event string, log func(string)) {
	input.Checkbox(v, label, input.CheckboxOptions{}).OnChange(func() { log(event) })
}

func devJsonViewerDemo(log func(string)) {
	dtSection("JsonViewer", func() {
		s := devControls("453", log, false)
		tree, invalid := ui.NewSignalFunc(devtools.JsonViewerState{}, nil), ui.NewSignal(false)
		devCheck(invalid, "Invalid JSON", "JSON validity changed", log)
		devPreview(s, func() {
			data := func() string {
				switch {
				case s.empty.Get():
					return `{}`
				case invalid.Get():
					return `{"port":}`
				}
				return `{"server":{"port":8080,"hosts":["east","west"]},"ready":true}`
			}
			devtools.JsonViewer(data, tree, devtools.JsonViewerOptions{OnCopy: func(string) { log("path copied") }})
		})
	})
}

func devJsonEditorDemo(log func(string)) {
	dtSection("JsonEditor", func() {
		s := devControls("454", log, false)
		text := ui.NewSignal(`{"port":8080,"ready":true}`)
		input.Button("Invalid sample", func() {
			text.Set("{\n  \"port\": [1,2,]\n}")
			log("invalid sample loaded")
		}, input.ButtonOptions{})
		devPreview(s, func() {
			devtools.JsonEditor(text, devtools.JsonEditorOptions{}).OnChange(func() {
				log(fmt.Sprintf("JSON edited; valid=%t", json.Valid([]byte(text.Peek()))))
			})
		})
	})
}

func devSchemaTreeDemo(log func(string)) {
	dtSection("SchemaTree", func() {
		s := devControls("455", log, false)
		tree := ui.NewSignal(devtools.SchemaTreeState{})
		all := []devtools.SchemaNode{{Name: "app", Children: []devtools.SchemaNode{{Name: "users", Kind: devtools.SchemaTable, Children: []devtools.SchemaNode{{Name: "id", Kind: devtools.SchemaColumn, Detail: "bigint"}, {Name: "name", Kind: devtools.SchemaColumn, Detail: "text"}, {Name: "users_pk", Kind: devtools.SchemaIndex, Detail: "(id)"}}}, {Name: "active_users", Kind: devtools.SchemaView}}}}
		devPreview(s, func() {
			roots := func() []devtools.SchemaNode {
				if s.empty.Get() {
					return nil
				}
				return all
			}
			devtools.SchemaTree(tree, roots, devtools.SchemaTreeOptions{}).OnChange(func() { log("schema node selected") })
		})
	})
}

func devApiRequestBuilderDemo(log func(string)) {
	dtSection("ApiRequestBuilder", func() {
		s := devControls("456", log, false)
		request := ui.NewSignalFunc(devtools.ApiRequest{URL: "https://example.com/api", Headers: []devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}}, nil)
		sending := ui.NewSignal(false)
		devCheck(sending, "Sending", "send state changed", log)
		devPreview(s, func() {
			devtools.ApiRequestBuilder(request, devtools.ApiRequestBuilderOptions{Sending: sending.Get,
				OnSend: func() { log("send requested") },
			}).OnChange(func() { log("request edited") })
		})
	})
}

func devResponseViewerDemo(log func(string)) {
	dtSection("ResponseViewer", func() {
		s := devControls("457", log, true)
		text := ui.NewSignal(false)
		devCheck(text, "Text body", "response format changed", log)
		devPreview(s, func() {
			resp := func() *devtools.ApiResponse {
				if s.empty.Get() {
					return nil
				}
				r := &devtools.ApiResponse{Status: 200, Duration: 182 * time.Millisecond, Size: 2048, Body: `{"ready":true,"requests":1248}`, Headers: []devtools.KeyValue{{Key: "Content-Type", Value: "application/json"}, {Key: "X-Trace", Value: "demo"}}}
				if text.Get() {
					r.Body = "Response received successfully."
				}
				return r
			}
			devtools.ResponseViewer(resp, devtools.ResponseViewerOptions{Height: 260, Status: s.status.Get,
				Error:   func() string { return "Connection refused" },
				OnRetry: func() { log("retry requested") },
			})
		})
	})
}

func devKeyValueInputDemo(log func(string)) {
	dtSection("KeyValueInput", func() {
		s := devControls("458", log, false)
		rows := ui.NewSignalFunc([]devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}, {ID: "debug", Key: "debug", Value: "true"}}, nil)
		devPreview(s, func() {
			devtools.KeyValueInput(rows, devtools.KeyValueInputOptions{Label: "Headers"}).OnChange(func() { log("pairs edited") })
		})
	})
}
