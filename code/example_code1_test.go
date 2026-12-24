//go:build mujica_old

package code_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleLogViewer() {
	lines := []code.LogLine{{Level: code.LogInfo, Text: "court opened"}, {Level: code.LogError, Text: "seal missing"}}
	var state code.LogViewerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		code.LogViewer(c, lines, &state, code.LogViewerOptions{}).Element.Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCodeViewer() {
	lines := []string{"func Seal(d string) int {", "\treturn len(d)", "}"}
	var state code.CodeViewerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		code.CodeViewer(c, lines, &state, code.CodeViewerOptions{Language: "go"}).Element.Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMinimap() {
	lines := []string{"package court", "", "func Seal() {}", "func Herald() {}"}
	view := code.MinimapView{Top: 0, Visible: 2}
	draw := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if code.Minimap(c, lines, &view, code.MinimapOptions{Language: "go"}).Changed() {
			fmt.Println("scroll editor to", view.Top)
		}
	}
	ui.Render(draw, 400, 300, 1)
}

func ExampleFindWidget() {
	text := "the seal and the seal"
	state := code.FindState{Query: "seal", Replacement: "signet", ShowReplace: true}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if code.FindWidget(c, &text, &state, code.FindWidgetOptions{}).Replaced > 0 {
			fmt.Println(text)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSearchPanel() {
	results := []code.SearchFileResult{{Path: "court/seal.go", Matches: []code.SearchMatch{{Line: 12, Text: "func Seal() {", Start: 5, End: 9}}}}
	state := code.SearchPanelState{Query: "seal"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.SearchPanel(c, results, &state, code.SearchPanelOptions{})
		r.Element.Height(280)
		if r.Opened != nil {
			fmt.Println("open", r.Opened.Path, r.Opened.Line)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProblemsPanel() {
	problems := []code.Problem{{Severity: code.ProblemError, File: "court/seal.go", Line: 12, Col: 5, Message: "undefined: Decree"}}
	var state code.ProblemsPanelState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.ProblemsPanel(c, problems, &state, code.ProblemsPanelOptions{})
		r.Element.Height(240)
		if r.Opened != nil {
			fmt.Println("go to", r.Opened.File, r.Opened.Line)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOutputPanel() {
	channels := []code.OutputChannel{{Name: "Build", Lines: []string{"compiling court", "\x1b[32mok\x1b[0m"}}}
	var state code.OutputPanelState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.OutputPanel(c, channels, &state, code.OutputPanelOptions{})
		r.Element.Height(240)
		if r.Cleared != "" {
			channels[state.Channel].Lines = nil
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSymbolOutline() {
	symbols := []code.Symbol{{Name: "Court", Kind: code.SymbolType, Line: 3, EndLine: 40, Children: []code.Symbol{
		{Name: "Seal", Kind: code.SymbolMethod, Line: 10, EndLine: 20},
	}}}
	var state code.SymbolOutlineState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.SymbolOutline(c, symbols, &state, code.SymbolOutlineOptions{CursorLine: 12})
		r.Element.Height(240)
		if r.Jumped != nil {
			fmt.Println("go to line", r.Jumped.Line)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCompletionMenu() {
	text := "se"
	open := true
	items := []code.Completion{{Label: "Seal", Kind: code.SymbolMethod, Detail: "func()"}, {Label: "Search", Kind: code.SymbolFunction}}
	var state code.CompletionMenuState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		in := input.TextInput(c, &text, input.TextInputOptions{Label: "Code"})
		if r := code.CompletionMenu(c, in.Input, &open, items, &state, code.CompletionMenuOptions{}); r.Accepted != nil {
			text = r.Accepted.Label
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBreakpointList() {
	bps := []code.Breakpoint{{ID: "a", File: "court/seal.go", Line: 12, Enabled: true}, {ID: "b", File: "main.go", Line: 9, Condition: "n > 3"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := code.BreakpointList(c, &bps, code.BreakpointListOptions{})
		r.Element.Height(200)
		if r.Toggled != "" || r.Edited != "" {
			fmt.Println("sync breakpoints with the debugger")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHexViewer() {
	data := []byte("MUJICA court ledger\x00\x01")
	var state code.HexViewerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		code.HexViewer(c, data, &state, code.HexViewerOptions{}).Element.Height(160)
	}
	ui.Render(view, 400, 300, 1)
}
