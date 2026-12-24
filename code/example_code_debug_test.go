package code_test

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleBreakpointList() {
	bps := ui.NewSignalFunc([]code.Breakpoint{{ID: "a", File: "court/seal.go", Line: 12, Enabled: true}, {ID: "b", File: "main.go", Line: 9, Condition: "n > 3"}}, nil)
	view := func() {
		sync := func(string) { fmt.Println("sync breakpoints with the debugger") }
		code.BreakpointList(bps, code.BreakpointListOptions{OnToggle: sync, OnEdit: sync}).Style(s.Height(200))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleProcessList() {
	procs := []code.Process{{PID: 7, Name: "archivist", CPU: 42, Memory: 50 << 20}, {PID: 9, Name: "herald", CPU: 3, Memory: 8 << 20}}
	sort := ui.NewSignal(ui.SortOrder{Column: "cpu", Descending: true})
	view := func() {
		code.ProcessList(procs, sort, code.ProcessListOptions{OnEnd: func(p code.Process) { fmt.Println("kill", p.PID) }}).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCallStack() {
	threads := []code.DebugThread{{ID: "t1", Name: "main", Frames: []code.StackFrame{
		{ID: "f1", Name: "court.Seal", File: "court/seal.go", Line: 14},
		{ID: "f2", Name: "main.main", File: "main.go", Line: 9},
	}}}
	current, collapsed := ui.NewSignal("f1"), ui.NewSet[string]()
	view := func() {
		code.CallStack(threads, current, collapsed).Style(s.Height(200)).OnChange(func() {
			fmt.Println("show frame", current.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleVariablesPanel() {
	vars := []code.Variable{{Name: "decree", Value: "{…}", Children: []code.Variable{{Name: "id", Value: "42", Changed: true}}}, {Name: "count", Value: "7"}}
	view := func() {
		code.VariablesPanel(vars, code.VariablesPanelOptions{OnEdit: func(e code.VariableEdit) {
			fmt.Println("set", e.Path, "=", e.Value)
		}}).Style(s.Height(200))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFlamegraph() {
	root := &code.FlameNode{Name: "main", Value: 100, Children: []code.FlameNode{
		{Name: "court.Seal", Value: 60}, {Name: "ledger.Write", Value: 30},
	}}
	state := ui.NewSignalFunc(code.FlamegraphState{}, nil)
	view := func() {
		code.Flamegraph(func() *code.FlameNode { return root }, state, code.FlamegraphOptions{Unit: "ms"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
