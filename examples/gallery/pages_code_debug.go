package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func codeSymbolDemo(log func(string)) {
	cursor, query, disabled := ui.NewSignal(15.0), ui.NewSignal(""), ui.NewSignal(false)
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		ui.Text(func() string { return fmt.Sprintf("Cursor line %.0f", cursor.Get()) })
		input.Slider(cursor, input.SliderOptions{Min: 1, Max: 34, Step: 1}).OnChange(func() {
			log(fmt.Sprintf("cursor %.0f", cursor.Peek()))
		})
	})
	symbols := []code.Symbol{
		{ID: "decree", Name: "Decree", Kind: code.SymbolType, Line: 6, EndLine: 9, Detail: "struct", Children: []code.Symbol{
			{ID: "decree.id", Name: "ID", Kind: code.SymbolField, Line: 7, EndLine: 7, Detail: "int"},
			{ID: "decree.title", Name: "Title", Kind: code.SymbolField, Line: 8, EndLine: 8, Detail: "string"},
		}},
		{ID: "seal", Name: "Seal", Kind: code.SymbolFunction, Line: 13, EndLine: 21, Detail: "(d Decree) (string, error)"},
		{ID: "herald", Name: "Herald", Kind: code.SymbolFunction, Line: 23, EndLine: 31, Detail: "(ds []Decree) int"},
	}
	code.SymbolOutline(symbols, query, code.SymbolOutlineOptions{
		CursorLine: func() int { return int(cursor.Get()) },
		OnJump:     func(sym code.Symbol) { log(fmt.Sprintf("jump to %s, line %d", sym.Name, sym.Line)) },
	}).Style(s.Size(420, 320)).Disabled(disabled)
}

func codeCompletionDemo(log func(string)) {
	text, open, chosen, disabled := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	all := []code.Completion{
		{ID: "seal", Label: "Seal", Kind: code.SymbolFunction, Detail: "func(d Decree) (string, error)", Doc: "Seal stamps a decree with the royal wax."},
		{ID: "search", Label: "Search", Kind: code.SymbolFunction, Detail: "func(q string) []Decree"},
		{ID: "season", Label: "Season", Kind: code.SymbolConstant, Detail: "= 4"},
		{ID: "herald", Label: "Herald", Kind: code.SymbolFunction, Detail: "func(ds []Decree) int"},
		{ID: "decree", Label: "Decree", Kind: code.SymbolType, Detail: "struct", Doc: "Decree is an order of the court."},
	}
	word := func(t string) string { return t[strings.LastIndexAny(t, " .(")+1:] }
	items := ui.NewMemoFunc(func() []code.Completion {
		w := strings.ToLower(word(text.Get()))
		var out []code.Completion
		for _, it := range all {
			if w != "" && strings.HasPrefix(strings.ToLower(it.Label), w) {
				out = append(out, it)
			}
		}
		return out
	}, nil)
	ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
		ui.Text("Type “se” or “de” to see suggestions.").Style(s.TextColor(core.Tokens().TextMuted))
		root, in := input.TextInput(text, input.TextInputOptions{Label: "Code", Placeholder: "court."})
		root.Disabled(disabled).OnChange(func() { open.Set(len(items.Get()) > 0) })
		code.CompletionMenu(in, open, items, chosen, func(it code.Completion) {
			t := text.Peek()
			text.Set(t[:len(t)-len(word(t))] + it.Label)
			log("accept " + it.Label)
		}, code.CompletionMenuOptions{Disabled: disabled.Get})
	})
}

func codeDebugDemo(log func(string)) {
	dbg, disabled := ui.NewSignal(code.DebugPaused), ui.NewSignal(false)
	names := []string{"Stopped", "Running", "Paused"}
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		ui.Text(func() string { return "State: " + names[dbg.Get()] })
	})
	code.DebugToolbar(dbg.Get, func(a code.DebugAction) {
		switch a {
		case code.DebugContinue, code.DebugRestart:
			dbg.Set(code.DebugRunning)
		case code.DebugPause, code.DebugStepOver, code.DebugStepInto, code.DebugStepOut:
			dbg.Set(code.DebugPaused)
		case code.DebugStop:
			dbg.Set(code.DebugStopped)
		}
		log(fmt.Sprintf("action %d, now %s", a, names[dbg.Peek()]))
	}).Disabled(disabled)
}

func codeBreakpointDemo(log func(string)) {
	bps := ui.NewSignalFunc([]code.Breakpoint{
		{ID: "1", File: "court/seal.go", Line: 14, Enabled: true},
		{ID: "2", File: "court/ledger.go", Line: 40, Condition: "n > 3"},
		{ID: "3", File: "main.go", Line: 9, Enabled: true},
	}, nil)
	disabled := ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	code.BreakpointList(bps, code.BreakpointListOptions{
		OnToggle: func(id string) { log("toggled " + id) },
		OnEdit:   func(id string) { log("condition " + id) },
		OnOpen:   func(id string) { log("open " + id) },
	}).Style(s.Size(480, 240)).Disabled(disabled)
}

func codeCallStackDemo(log func(string)) {
	current, collapsed, disabled := ui.NewSignal("f1"), ui.NewSet[string](), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	threads := []code.DebugThread{
		{ID: "t1", Name: "main", Frames: []code.StackFrame{
			{ID: "f1", Name: "court.Seal", File: "court/seal.go", Line: 14},
			{ID: "f2", Name: "court.Herald", File: "court/seal.go", Line: 27},
			{ID: "f3", Name: "main.main", File: "main.go", Line: 9},
		}},
		{ID: "t2", Name: "ledger writer", Frames: []code.StackFrame{{ID: "f4", Name: "ledger.Flush", File: "ledger/write.go", Line: 51}}},
	}
	last := current.Peek()
	r := code.CallStack(threads, current, collapsed).Style(s.Size(440, 300)).Disabled(disabled)
	r.OnChange(func() {
		if now := current.Peek(); now != last {
			last = now
			log("frame " + now)
		}
	})
}

func codeVariablesDemo(log func(string)) {
	vars := ui.NewSignalFunc([]code.Variable{
		{Name: "d", Type: "court.Decree", Value: "{…}", Children: []code.Variable{
			{Name: "ID", Value: "42", Type: "int", Changed: true},
			{Name: "Title", Value: `"Of seals"`, Type: "string"},
		}},
		{Name: "i", Value: "2", Type: "int", Changed: true},
		{Name: "err", Value: "nil", Type: "error"},
	}, nil)
	disabled := ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	code.VariablesPanel(vars, code.VariablesPanelOptions{OnEdit: func(e code.VariableEdit) {
		log(fmt.Sprintf("set %s = %s", e.Path, e.Value))
		all := slices.Clone(vars.Peek())
		codeDemoSet(all, strings.Split(e.Path, "."), e.Value)
		vars.Set(all)
	}}).Style(s.Size(440, 260)).Disabled(disabled)
}

// codeDemoSet writes value at the dotted path.
func codeDemoSet(vars []code.Variable, path []string, value string) {
	for i := range vars {
		if vars[i].Name != path[0] {
			continue
		}
		if len(path) == 1 {
			vars[i].Value, vars[i].Changed = value, true
			return
		}
		vars[i].Children = slices.Clone(vars[i].Children)
		codeDemoSet(vars[i].Children, path[1:], value)
	}
}

func codeHexDemo(log func(string)) {
	state, disabled := ui.NewSignal(code.HexViewerState{}), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	bytes := []byte(strings.Join(codeDemoSource, "\n"))
	r := code.HexViewer(bytes, state).Style(s.Size(720, 300)).Disabled(disabled)
	r.OnChange(func() {
		a, b := state.Peek().Selection()
		log(fmt.Sprintf("bytes %d..%d", a, b))
	})
}

func codeFlamegraphDemo(log func(string)) {
	state := ui.NewSignalFunc(code.FlamegraphState{}, nil)
	status, disabled := ui.NewSignal("Ready"), ui.NewSignal(false)
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		opts := []input.SelectOption[string]{{Value: "Ready", Label: "Ready"}, {Value: "Loading", Label: "Loading"}, {Value: "Failed", Label: "Failed"}}
		input.Select(status, opts, input.SelectOptions{Label: "Status"}).OnChange(func() { log("status " + status.Peek()) })
	})
	root := &code.FlameNode{Name: "main", Value: 240, Children: []code.FlameNode{
		{Name: "court.Herald", Value: 150, Children: []code.FlameNode{
			{Name: "court.Seal", Value: 110, Children: []code.FlameNode{{Name: "wax.Melt", Value: 70}, {Name: "ink.Dry", Value: 25}}},
			{Name: "ledger.Write", Value: 30},
		}},
		{Name: "archive.Load", Value: 60, Children: []code.FlameNode{{Name: "json.Decode", Value: 45}}},
		{Name: "gc", Value: 20},
	}}
	states := map[string]data.DataStatus{"Ready": data.DataReady, "Loading": data.DataLoading, "Failed": data.DataFailed}
	ui.Column().Style(s.Width(680)).Children(func() {
		code.Flamegraph(func() *code.FlameNode { return root }, state, code.FlamegraphOptions{Unit: "ms",
			Status: func() data.DataStatus { return states[status.Get()] },
			Error:  func() string { return "Profile could not be read" },
		}).Disabled(disabled).OnChange(func() {
			st := state.Peek()
			log(fmt.Sprintf("zoom %v focus %v", st.Zoom, st.Focus))
		})
	})
}
