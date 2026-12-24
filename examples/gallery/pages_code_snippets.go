package main

// Snippets are the bodies of the Examples of package code.

const codeTerminalCode = `var term code.TerminalState
term.Write("\x1b[1m~/court\x1b[0m $ ls\r\n\x1b[34mdecrees\x1b[0m  ledger.txt\r\n$ ")
view := func() {
	code.Terminal(&term, code.TerminalOptions{
		Input:   func(data string) { fmt.Printf("to pty: %q\n", data) },
		Resized: func(cols, rows int) { fmt.Println("pty size", cols, rows) },
	}).Style(s.Size(380, 200))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeTerminalTabsCode = `tabs := ui.NewSignalFunc([]code.TerminalTab{{ID: "a", Title: "zsh"}, {ID: "b", Title: "build", Busy: true}}, nil)
active := ui.NewSignal("a")
view := func() {
	code.TerminalTabs(tabs, active, code.TerminalTabsOptions{OnClose: func(id string) { fmt.Println("close pty", id) }},
		func(id string) { ui.Text("terminal " + id) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeTerminalSearchCode = `var term code.TerminalState
term.Write("build ok\r\nerror: missing seal\r\n")
query, current := ui.NewSignal(""), ui.NewSignal(0)
view := func() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		code.TerminalSearch(&term, query, current)
		code.Terminal(&term, code.TerminalOptions{}).Style(s.Height(160))
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeCommandHistoryCode = `history := []code.HistoryEntry{{ID: "1", Command: "git status"}, {ID: "2", Command: "go test ./...", ExitCode: 1}}
query := ui.NewSignal("")
view := func() {
	code.CommandHistory(history, query, func(e code.HistoryEntry) { fmt.Println("run", e.Command) }).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeLogViewerCode = `lines := []code.LogLine{{ID: "1", Level: code.LogInfo, Text: "court opened"}, {ID: "2", Level: code.LogError, Text: "seal missing"}}
hidden, query, follow := ui.NewSignal([4]bool{}), ui.NewSignal(""), ui.NewSignal(true)
view := func() {
	code.LogViewer(lines, hidden, query, follow).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeProcessListCode = `procs := []code.Process{{PID: 7, Name: "archivist", CPU: 42, Memory: 50 << 20}, {PID: 9, Name: "herald", CPU: 3, Memory: 8 << 20}}
sort := ui.NewSignal(ui.SortOrder{Column: "cpu", Descending: true})
view := func() {
	code.ProcessList(procs, sort, code.ProcessListOptions{OnEnd: func(p code.Process) { fmt.Println("kill", p.PID) }}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeCodeViewerCode = `lines := []string{"func Seal(d string) int {", "\treturn len(d)", "}"}
state := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
view := func() {
	code.CodeViewer(lines, state, code.CodeViewerOptions{Language: func() string { return "go" }}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeMinimapCode = `lines := []string{"package court", "", "func Seal() {}", "func Herald() {}"}
at := ui.NewSignal(code.MinimapView{Top: 0, Visible: 2})
view := func() {
	code.Minimap(lines, at, code.MinimapOptions{Language: "go"}).OnChange(func() {
		fmt.Println("scroll editor to", at.Peek().Top)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeFindWidgetCode = `text := ui.NewSignal("the seal and the seal")
state := ui.NewSignal(code.FindState{Query: "seal", Replacement: "signet", ShowReplace: true})
view := func() {
	code.FindWidget(text, state, code.FindWidgetOptions{OnReplace: func(int) { fmt.Println(text.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeSearchPanelCode = `results := []code.SearchFileResult{{Path: "court/seal.go", Matches: []code.SearchMatch{{Line: 12, Text: "func Seal() {", Start: 5, End: 9}}}}
state := ui.NewSignalFunc(code.SearchPanelState{Query: "seal"}, nil)
view := func() {
	code.SearchPanel(results, state, code.SearchPanelOptions{OnOpen: func(o code.SearchOpen) {
		fmt.Println("open", o.Path, o.Line)
	}}).Style(s.Height(280))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeProblemsPanelCode = `problems := []code.Problem{{ID: "p1", Severity: code.ProblemError, File: "court/seal.go", Line: 12, Col: 5, Message: "undefined: Decree"}}
hidden, collapsed := ui.NewSignal([3]bool{}), ui.NewSet[string]()
view := func() {
	code.ProblemsPanel(problems, hidden, collapsed, code.ProblemsPanelOptions{OnOpen: func(p code.Problem) {
		fmt.Println("go to", p.File, p.Line)
	}}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeOutputPanelCode = `channels := ui.NewSignalFunc([]code.OutputChannel{{ID: "build", Name: "Build", Lines: []string{"compiling court", "\x1b[32mok\x1b[0m"}}}, nil)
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
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeSymbolOutlineCode = `symbols := []code.Symbol{{ID: "court", Name: "Court", Kind: code.SymbolType, Line: 3, EndLine: 40, Children: []code.Symbol{
	{ID: "seal", Name: "Seal", Kind: code.SymbolMethod, Line: 10, EndLine: 20},
}}}
query, line := ui.NewSignal(""), ui.NewSignal(12)
view := func() {
	code.SymbolOutline(symbols, query, code.SymbolOutlineOptions{CursorLine: line.Get, OnJump: func(sym code.Symbol) {
		fmt.Println("go to line", sym.Line)
	}}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeCompletionMenuCode = `text := ui.NewSignal("se")
open := ui.NewSignal(true)
items := []code.Completion{{ID: "seal", Label: "Seal", Kind: code.SymbolMethod, Detail: "func()"}, {ID: "search", Label: "Search", Kind: code.SymbolFunction}}
chosen := ui.NewSignal("seal")
view := func() {
	_, in := input.TextInput(text, input.TextInputOptions{Label: "Code"})
	code.CompletionMenu(in, open, items, chosen, func(it code.Completion) { text.Set(it.Label) }, code.CompletionMenuOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeDebugToolbarCode = `state := ui.NewSignal(code.DebugPaused)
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
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeBreakpointListCode = `bps := ui.NewSignalFunc([]code.Breakpoint{{ID: "a", File: "court/seal.go", Line: 12, Enabled: true}, {ID: "b", File: "main.go", Line: 9, Condition: "n > 3"}}, nil)
view := func() {
	sync := func(string) { fmt.Println("sync breakpoints with the debugger") }
	code.BreakpointList(bps, code.BreakpointListOptions{OnToggle: sync, OnEdit: sync}).Style(s.Height(200))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeCallStackCode = `threads := []code.DebugThread{{ID: "t1", Name: "main", Frames: []code.StackFrame{
	{ID: "f1", Name: "court.Seal", File: "court/seal.go", Line: 14},
	{ID: "f2", Name: "main.main", File: "main.go", Line: 9},
}}}
current, collapsed := ui.NewSignal("f1"), ui.NewSet[string]()
view := func() {
	code.CallStack(threads, current, collapsed).Style(s.Height(200)).OnChange(func() {
		fmt.Println("show frame", current.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeVariablesPanelCode = `vars := []code.Variable{{Name: "decree", Value: "{…}", Children: []code.Variable{{Name: "id", Value: "42", Changed: true}}}, {Name: "count", Value: "7"}}
view := func() {
	code.VariablesPanel(vars, code.VariablesPanelOptions{OnEdit: func(e code.VariableEdit) {
		fmt.Println("set", e.Path, "=", e.Value)
	}}).Style(s.Height(200))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeHexViewerCode = `data := []byte("MUJICA court ledger\x00\x01")
state := ui.NewSignal(code.HexViewerState{})
view := func() {
	code.HexViewer(data, state).Style(s.Height(160))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const codeFlamegraphCode = `root := &code.FlameNode{Name: "main", Value: 100, Children: []code.FlameNode{
	{Name: "court.Seal", Value: 60}, {Name: "ledger.Write", Value: 30},
}}
state := ui.NewSignalFunc(code.FlamegraphState{}, nil)
view := func() {
	code.Flamegraph(func() *code.FlameNode { return root }, state, code.FlamegraphOptions{Unit: "ms"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
