package code_test

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleCodeViewer() {
	lines := []string{"func Seal(d string) int {", "\treturn len(d)", "}"}
	state := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
	view := func() {
		code.CodeViewer(lines, state, code.CodeViewerOptions{Language: func() string { return "go" }}).Style(s.Height(240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMinimap() {
	lines := []string{"package court", "", "func Seal() {}", "func Herald() {}"}
	at := ui.NewSignal(code.MinimapView{Top: 0, Visible: 2})
	view := func() {
		code.Minimap(lines, at, code.MinimapOptions{Language: "go"}).OnChange(func() {
			fmt.Println("scroll editor to", at.Peek().Top)
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFindWidget() {
	text := ui.NewSignal("the seal and the seal")
	state := ui.NewSignal(code.FindState{Query: "seal", Replacement: "signet", ShowReplace: true})
	view := func() {
		code.FindWidget(text, state, code.FindWidgetOptions{OnReplace: func(int) { fmt.Println(text.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSearchPanel() {
	results := []code.SearchFileResult{{Path: "court/seal.go", Matches: []code.SearchMatch{{Line: 12, Text: "func Seal() {", Start: 5, End: 9}}}}
	state := ui.NewSignalFunc(code.SearchPanelState{Query: "seal"}, nil)
	view := func() {
		code.SearchPanel(results, state, code.SearchPanelOptions{OnOpen: func(o code.SearchOpen) {
			fmt.Println("open", o.Path, o.Line)
		}}).Style(s.Height(280))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCompletionMenu() {
	text := ui.NewSignal("se")
	open := ui.NewSignal(true)
	items := []code.Completion{{ID: "seal", Label: "Seal", Kind: code.SymbolMethod, Detail: "func()"}, {ID: "search", Label: "Search", Kind: code.SymbolFunction}}
	chosen := ui.NewSignal("seal")
	view := func() {
		_, in := input.TextInput(text, input.TextInputOptions{Label: "Code"})
		code.CompletionMenu(in, open, items, chosen, func(it code.Completion) { text.Set(it.Label) }, code.CompletionMenuOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
