//go:build mujica_old

package code_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleTerminal() {
	var term code.TerminalState
	term.Write("\x1b[1m~/court\x1b[0m $ ls\r\n\x1b[34mdecrees\x1b[0m  ledger.txt\r\n$ ")
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		code.Terminal(c, &term, code.TerminalOptions{
			Input:   func(data string) { fmt.Printf("to pty: %q\n", data) },
			Resized: func(cols, rows int) { fmt.Println("pty size", cols, rows) },
		}).Size(380, 200)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTerminalTabs() {
	tabs := []code.TerminalTab{{ID: "a", Title: "zsh"}, {ID: "b", Title: "build", Busy: true}}
	active := "a"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.TerminalTabs(c, &tabs, &active, code.TerminalTabsOptions{}, func(id string) {
			ui.Text(c, "terminal "+id)
		})
		if r.Closed != "" {
			fmt.Println("close pty", r.Closed)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTerminalSearch() {
	var term code.TerminalState
	term.Write("build ok\r\nerror: missing seal\r\n")
	var search code.TerminalSearchState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Column(c).Gap(8).Children(func() {
			code.TerminalSearch(c, &term, &search, code.TerminalSearchOptions{})
			code.Terminal(c, &term, code.TerminalOptions{}).Height(160)
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCommandHistory() {
	history := []code.HistoryEntry{{Command: "git status"}, {Command: "go test ./...", ExitCode: 1}}
	var state code.CommandHistoryState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.CommandHistory(c, history, &state, code.CommandHistoryOptions{})
		r.Element.Height(240)
		if r.Replayed != nil {
			fmt.Println("run", r.Replayed.Command)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProcessList() {
	procs := []code.Process{{PID: 7, Name: "archivist", CPU: 42, Memory: 50 << 20}, {PID: 9, Name: "herald", CPU: 3, Memory: 8 << 20}}
	var state code.ProcessListState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.ProcessList(c, procs, &state, code.ProcessListOptions{})
		r.Element.Height(240)
		if r.End != nil {
			fmt.Println("kill", r.End.PID)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDebugToolbar() {
	state := code.DebugPaused
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		switch code.DebugToolbar(c, state, code.DebugToolbarOptions{}).Action {
		case code.DebugContinue:
			state = code.DebugRunning
		case code.DebugStop:
			state = code.DebugStopped
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCallStack() {
	threads := []code.DebugThread{{ID: "t1", Name: "main", Frames: []code.StackFrame{
		{ID: "f1", Name: "court.Seal", File: "court/seal.go", Line: 14},
		{ID: "f2", Name: "main.main", File: "main.go", Line: 9},
	}}}
	state := code.CallStackState{Current: "f1"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.CallStack(c, threads, &state, code.CallStackOptions{})
		r.Element.Height(200)
		if r.Changed() {
			fmt.Println("show frame", state.Current)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVariablesPanel() {
	vars := []code.Variable{{Name: "decree", Value: "{…}", Children: []code.Variable{{Name: "id", Value: "42", Changed: true}}}, {Name: "count", Value: "7"}}
	var state code.VariablesPanelState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.VariablesPanel(c, vars, &state, code.VariablesPanelOptions{})
		r.Element.Height(200)
		if r.Edited != nil {
			fmt.Println("set", r.Edited.Path, "=", r.Edited.Value)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFlamegraph() {
	root := &code.FlameNode{Name: "main", Value: 100, Children: []code.FlameNode{
		{Name: "court.Seal", Value: 60}, {Name: "ledger.Write", Value: 30},
	}}
	var state code.FlamegraphState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		code.Flamegraph(c, root, &state, code.FlamegraphOptions{Unit: "ms"})
	}
	ui.Render(view, 400, 300, 1)
}
