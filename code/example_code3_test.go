package code_test

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleOutputPanel() {
	channels := ui.NewSignalFunc([]code.OutputChannel{{ID: "build", Name: "Build", Lines: []string{"compiling court", "\x1b[32mok\x1b[0m"}}}, nil)
	channel, follow := ui.NewSignal("build"), ui.NewSignal(true)
	view := func() {
		code.OutputPanel(channels, channel, follow, code.OutputPanelOptions{OnClear: func(name string) {
			all := slices.Clone(channels.Peek())
			for i := range all {
				if all[i].Name == name {
					all[i].Lines = nil
				}
			}
			channels.Set(all)
		}}).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleLogViewer() {
	lines := []code.LogLine{{ID: "1", Level: code.LogInfo, Text: "court opened"}, {ID: "2", Level: code.LogError, Text: "seal missing"}}
	hidden, query, follow := ui.NewSignal([4]bool{}), ui.NewSignal(""), ui.NewSignal(true)
	view := func() {
		code.LogViewer(lines, hidden, query, follow).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleHexViewer() {
	data := []byte("MUJICA court ledger\x00\x01")
	state := ui.NewSignal(code.HexViewerState{})
	view := func() {
		code.HexViewer(data, state).Style(s.Height(160))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCommandHistory() {
	history := []code.HistoryEntry{{ID: "1", Command: "git status"}, {ID: "2", Command: "go test ./...", ExitCode: 1}}
	query := ui.NewSignal("")
	view := func() {
		code.CommandHistory(history, query, func(e code.HistoryEntry) { fmt.Println("run", e.Command) }).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDebugToolbar() {
	state := ui.NewSignal(code.DebugPaused)
	view := func() {
		code.DebugToolbar(state.Get, func(a code.DebugAction) {
			switch a {
			case code.DebugContinue:
				state.Set(code.DebugRunning)
			case code.DebugStop:
				state.Set(code.DebugStopped)
			}
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
