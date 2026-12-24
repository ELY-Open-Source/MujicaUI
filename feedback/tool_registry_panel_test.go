package feedback

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toolSample() []AgentTool {
	return []AgentTool{
		{Name: "web_search", Description: "Search the web", Enabled: true, Params: []ToolParam{
			{Name: "query", Type: "string", Required: true, Description: "What to look for"},
			{Name: "limit", Type: "integer"},
		}},
		{Name: "read_file", Description: "Read a local file"},
	}
}

func TestToolRegistryPanelToggleAndPreview(t *testing.T) {
	selected, version, disabled := ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(false)
	tools := toolSample()
	var toggled []string
	changes := 0
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(400)).Children(func() {
			ToolRegistryPanel(selected, tools, ToolRegistryPanelOptions{Version: version.Get, OnToggle: func(name string, on bool) {
				toggled = append(toggled, name)
				for i := range tools {
					if tools[i].Name == name {
						tools[i].Enabled = on
					}
				}
				version.Set(version.Peek() + 1)
			}}).Disabled(disabled.Get).Style(s.Grow(1)).OnChange(func() { changes++ })
		})
	}, 800, 420)
	if !tt.HasText("Choose a tool to see its parameters") {
		t.Fatalf("empty preview: %q", tt.Texts())
	}
	if err := tt.Click("Search the web"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("query") || !tt.HasText("required") || !tt.HasText("integer") || changes != 1 {
		t.Fatalf("schema: %d %q", changes, tt.Texts())
	}
	selected.Set("read_file")
	tt.Frame()
	if !tt.HasText("No parameters") || changes != 1 {
		t.Fatalf("app's set: %d %q", changes, tt.Texts())
	}
	selected.Set("web_search")
	tt.Frame()
	if err := tt.Click("read_file"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("No parameters") {
		t.Fatalf("no params: %q", tt.Texts())
	}
	if err := tt.Click("Enable read_file"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(toggled, []string{"read_file"}) || !tools[1].Enabled {
		t.Fatalf("toggle %q enabled %v", toggled, tools[1].Enabled)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Enable read_file")
	if len(toggled) != 1 {
		t.Fatal("disabled panel toggled")
	}
}

func TestToolRegistryPanelInvalid(t *testing.T) {
	mustPanic(t, "duplicate name", func() {
		ToolRegistryPanel(ui.NewSignal(""), []AgentTool{{Name: "a"}, {Name: "a"}}, ToolRegistryPanelOptions{})
	})
}

func TestToolRegistryPanelSnapshot(t *testing.T) {
	tools := toolSample()
	selected := ui.NewSignal("")
	snapshotAfter(t, "tool_registry_panel", 760, 300, func() {
		ui.Column().Style(s.Padding(16), s.Height(300)).Children(func() {
			ToolRegistryPanel(selected, tools, ToolRegistryPanelOptions{}).Style(s.Grow(1))
		})
	}, func(tt *ui.Tester) { _ = tt.Click("Search the web") })
}

func TestToolRegistryPanelLargeDataKeyboardAndAncestorDisabled(t *testing.T) {
	tools := make([]AgentTool, 100000)
	for i := range tools {
		tools[i] = AgentTool{Name: strconv.Itoa(i)}
	}
	selected, disabled := ui.NewSignal(""), ui.NewSignal(false)
	toggles := 0
	tt := motionFrames(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			ToolRegistryPanel(selected, tools, ToolRegistryPanelOptions{OnToggle: func(string, bool) { toggles++ }}).Style(s.Height(300))
		})
	}, 700, 400)
	rows := 0
	for _, x := range tt.Texts() {
		if _, err := strconv.Atoi(x); err == nil {
			rows++
		}
	}
	if rows > 30 || len(tt.Texts()) > 150 {
		t.Fatalf("built %d rows", rows)
	}
	_ = tt.Click("0")
	tt.Key(0, ui.KeyDown)
	if id := selected.Peek(); id != "1" {
		t.Fatalf("keyboard selected %q", id)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if toggles != 1 {
		t.Fatalf("keyboard toggles %d", toggles)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if toggles != 1 {
		t.Fatal("ancestor disabled toggled")
	}
}

func TestToolRegistryPanelLargeParameterPreview(t *testing.T) {
	tools := []AgentTool{{Name: "Tool", Params: make([]ToolParam, 100000)}}
	for i := range tools[0].Params {
		tools[0].Params[i] = ToolParam{Name: "Param " + strconv.Itoa(i), Type: "string"}
	}
	selected := ui.NewSignal("")
	tt := motionFrames(t, func() {
		ToolRegistryPanel(selected, tools, ToolRegistryPanelOptions{}).Style(s.Height(300))
	}, 700, 400)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Param 0") || len(tt.Texts()) > 150 {
		t.Fatalf("parameter preview built %d texts", len(tt.Texts()))
	}
}
