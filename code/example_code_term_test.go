package code_test

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleTerminal() {
	var term code.TerminalState
	term.Write("\x1b[1m~/court\x1b[0m $ ls\r\n\x1b[34mdecrees\x1b[0m  ledger.txt\r\n$ ")
	view := func() {
		code.Terminal(&term, code.TerminalOptions{
			Input:   func(data string) { fmt.Printf("to pty: %q\n", data) },
			Resized: func(cols, rows int) { fmt.Println("pty size", cols, rows) },
		}).Style(s.Size(380, 200))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTerminalTabs() {
	tabs := ui.NewSignalFunc([]code.TerminalTab{{ID: "a", Title: "zsh"}, {ID: "b", Title: "build", Busy: true}}, nil)
	active := ui.NewSignal("a")
	view := func() {
		code.TerminalTabs(tabs, active, code.TerminalTabsOptions{OnClose: func(id string) { fmt.Println("close pty", id) }},
			func(id string) { ui.Text("terminal " + id) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTerminalSearch() {
	var term code.TerminalState
	term.Write("build ok\r\nerror: missing seal\r\n")
	query, current := ui.NewSignal(""), ui.NewSignal(0)
	view := func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			code.TerminalSearch(&term, query, current)
			code.Terminal(&term, code.TerminalOptions{}).Style(s.Height(160))
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleProblemsPanel() {
	problems := []code.Problem{{ID: "p1", Severity: code.ProblemError, File: "court/seal.go", Line: 12, Col: 5, Message: "undefined: Decree"}}
	hidden, collapsed := ui.NewSignal([3]bool{}), ui.NewSet[string]()
	view := func() {
		code.ProblemsPanel(problems, hidden, collapsed, code.ProblemsPanelOptions{OnOpen: func(p code.Problem) {
			fmt.Println("go to", p.File, p.Line)
		}}).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSymbolOutline() {
	symbols := []code.Symbol{{ID: "court", Name: "Court", Kind: code.SymbolType, Line: 3, EndLine: 40, Children: []code.Symbol{
		{ID: "seal", Name: "Seal", Kind: code.SymbolMethod, Line: 10, EndLine: 20},
	}}}
	query, line := ui.NewSignal(""), ui.NewSignal(12)
	view := func() {
		code.SymbolOutline(symbols, query, code.SymbolOutlineOptions{CursorLine: line.Get, OnJump: func(sym code.Symbol) {
			fmt.Println("go to line", sym.Line)
		}}).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
