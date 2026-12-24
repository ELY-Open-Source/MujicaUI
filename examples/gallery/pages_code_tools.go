package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func codeProcessListDemo(log func(string)) {
	procs := ui.NewSignalFunc([]code.Process{
		{PID: 101, Name: "chancellor", CPU: 3.5, Memory: 200 << 20}, {PID: 7, Name: "archivist", CPU: 42.1, Memory: 50 << 20},
		{PID: 330, Name: "herald", CPU: 0.2, Memory: 2 << 30}, {PID: 412, Name: "scribe", CPU: 12.8, Memory: 96 << 20},
	}, nil)
	sort := ui.NewSignal(ui.SortOrder{Column: "cpu", Descending: true})
	disabled := ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	code.ProcessList(procs, sort, code.ProcessListOptions{OnEnd: func(end code.Process) {
		log(fmt.Sprintf("end %s (PID %d)", end.Name, end.PID))
		procs.Set(slices.DeleteFunc(slices.Clone(procs.Peek()), func(p code.Process) bool { return p.PID == end.PID }))
	}}).Style(s.Size(560, 260)).Disabled(disabled)
}

var codeDemoSource = strings.Split(`package court

import "errors"

// Decree is an order of the court.
type Decree struct {
	ID    int
	Title string
}

/* Seal stamps a decree
   with the royal wax. */
func Seal(d Decree) (string, error) {
	if d.Title == "" {
		return "", errors.New("untitled decree")
	}
	for i := 0; i < 3; i++ {
		d.ID += i
	}
	return "sealed: " + d.Title, nil
}

func Herald(ds []Decree) int {
	n := 0
	for _, d := range ds {
		if _, err := Seal(d); err == nil {
			n++
		}
	}
	return n
}`, "\n")

func codeCodeViewerDemo(log func(string)) {
	state := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
	lang, disabled := ui.NewSignal("go"), ui.NewSignal(false)
	last := -1
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		langs := []input.SelectOption[string]{{Value: "go", Label: "Go"}, {Value: "", Label: "Plain"}}
		input.Select(lang, langs, input.SelectOptions{Label: "Language"}).OnChange(func() { log("language " + lang.Peek()) })
		codeDemoButton("Go to line 20", func() {
			st := state.Peek()
			st.Line, st.Top, last = 19, 19, 19
			state.Set(st)
			log("go to 20")
		})
	})
	r := code.CodeViewer(codeDemoSource, state, code.CodeViewerOptions{Language: lang.Get, Label: "Source"}).Style(s.Size(600, 360)).Disabled(disabled)
	r.OnChange(func() {
		if line := state.Peek().Line; line != last {
			last = line
			log(fmt.Sprintf("line %d", line+1))
		}
	})
}

func codeMinimapDemo(log func(string)) {
	var lines []string
	for range 12 {
		lines = append(lines, codeDemoSource...)
	}
	state := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
	at, disabled := ui.NewSignal(code.MinimapView{Visible: 1}), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	// The minimap follows the lines the viewer has in view.
	ui.Watch(func() code.MinimapView {
		st := state.Get()
		return code.MinimapView{Top: st.Top, Visible: max(st.Visible, 1)}
	}, func(now, _ code.MinimapView) { at.Set(now) })
	ui.Row().Style(s.Gap(8), s.Height(360), s.Align(s.Stretch)).Children(func() {
		code.CodeViewer(lines, state, code.CodeViewerOptions{Language: func() string { return "go" }}).Style(s.Width(520))
		code.Minimap(lines, at, code.MinimapOptions{Language: "go"}).Disabled(disabled).OnChange(func() {
			top := at.Peek().Top
			st := state.Peek()
			st.Top = top
			state.Set(st)
			log(fmt.Sprintf("jump to line %d", top+1))
		})
	})
}

func codeFindWidgetDemo(log func(string)) {
	text := ui.NewSignal("The seal of the court; seals are kept sealed. Seal 42 and seal 7.")
	state := ui.NewSignal(code.FindState{Query: "seal"})
	readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false)
	codeDemoControls(func() {
		codeDemoCheck(readOnly, "Read-only", log)
		codeDemoCheck(disabled, "Disabled", log)
	})
	k := core.Tokens()
	ui.Column().Style(s.Width(620), s.Gap(12)).Children(func() {
		code.FindWidget(text, state, code.FindWidgetOptions{ReadOnly: readOnly.Get,
			OnMove: func() {
				st := state.Peek()
				log(fmt.Sprintf("%d matches, at %d", len(st.Matches(text.Peek())), st.Current+1))
			},
			OnReplace: func(n int) { log(fmt.Sprintf("replaced %d", n)) },
		}).Disabled(disabled)
		ui.Spans(func() []ui.Span {
			st, full := state.Get(), text.Get()
			var spans []ui.Span
			at := 0
			for i, m := range st.Matches(full) {
				spans = append(spans, ui.Span{Text: full[at:m[0]]})
				look := s.Of(s.Background(k.Selection), s.Underline(true))
				if i == st.Current {
					look = s.Of(look, s.FontWeight(700))
				}
				spans = append(spans, ui.Span{Text: full[m[0]:m[1]], Style: look})
				at = m[1]
			}
			return append(spans, ui.Span{Text: full[at:]})
		})
	})
}

func codeSearchPanelDemo(log func(string)) {
	// The demo searches its own two files.
	files := map[string][]string{"court/seal.go": codeDemoSource, "docs/ledger.md": {"# Ledger", "The seal is kept by the chancellor.", "Seals expire after a year."}}
	state := ui.NewSignalFunc(code.SearchPanelState{Query: "seal"}, nil)
	results := ui.NewSignalFunc(codeDemoSearch(files, "seal", "", ""), nil)
	disabled := ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	code.SearchPanel(results, state, code.SearchPanelOptions{
		OnSearch: func() {
			st := state.Peek()
			results.Set(codeDemoSearch(files, st.Query, st.Include, st.Exclude))
			log(fmt.Sprintf("search %q include %q exclude %q", st.Query, st.Include, st.Exclude))
		},
		OnOpen: func(o code.SearchOpen) { log(fmt.Sprintf("open %s:%d", o.Path, o.Line)) },
	}).Style(s.Size(560, 380)).Disabled(disabled)
}

// codeDemoSearch finds q in the demo files.
func codeDemoSearch(files map[string][]string, q, include, exclude string) []code.SearchFileResult {
	out := []code.SearchFileResult{}
	if q == "" {
		return out
	}
	for _, path := range []string{"court/seal.go", "docs/ledger.md"} {
		if include != "" && !strings.Contains(path, strings.Trim(include, "*")) || exclude != "" && strings.Contains(path, strings.Trim(exclude, "*")) {
			continue
		}
		f := code.SearchFileResult{Path: path}
		for i, line := range files[path] {
			if at := strings.Index(strings.ToLower(line), strings.ToLower(q)); at >= 0 {
				f.Matches = append(f.Matches, code.SearchMatch{Line: i + 1, Text: line, Start: at, End: at + len(q)})
			}
		}
		if len(f.Matches) > 0 {
			out = append(out, f)
		}
	}
	return out
}

func codeProblemsDemo(log func(string)) {
	hidden, collapsed, disabled := ui.NewSignal([3]bool{}), ui.NewSet[string](), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	problems := []code.Problem{
		{ID: "decree", Severity: code.ProblemError, File: "court/seal.go", Line: 12, Col: 5, Message: "undefined: Decree", Source: "compiler"},
		{ID: "wax", Severity: code.ProblemWarning, File: "court/seal.go", Line: 30, Col: 2, Message: "unused variable wax", Source: "vet"},
		{ID: "long", Severity: code.ProblemInfo, File: "docs/ledger.md", Line: 4, Col: 1, Message: "line is longer than 80", Source: "lint"},
		{ID: "return", Severity: code.ProblemError, File: "main.go", Line: 9, Col: 14, Message: "missing return", Source: "compiler"},
	}
	code.ProblemsPanel(problems, hidden, collapsed, code.ProblemsPanelOptions{OnOpen: func(p code.Problem) {
		log(fmt.Sprintf("go to %s:%d:%d", p.File, p.Line, p.Col))
	}}).Style(s.Size(620, 320)).Disabled(disabled)
}

func codeOutputDemo(log func(string)) {
	var build []string
	for i := range 300 {
		build = append(build, fmt.Sprintf("compiling unit %d of 300", i+1))
	}
	channels := ui.NewSignalFunc([]code.OutputChannel{{ID: "build", Name: "Build", Lines: build},
		{ID: "tests", Name: "Tests", Lines: []string{"\x1b[32mPASS\x1b[0m court/seal", "\x1b[31mFAIL\x1b[0m court/ledger: expected 3 seals", "\x1b[1mok\x1b[0m  2 of 3 packages"}}}, nil)
	channel, follow, disabled := ui.NewSignal("build"), ui.NewSignal(true), ui.NewSignal(false)
	// edit changes the channel that match picks and returns its name.
	edit := func(match func(code.OutputChannel) bool, set func(*code.OutputChannel)) string {
		all := slices.Clone(channels.Peek())
		i := slices.IndexFunc(all, match)
		set(&all[i])
		channels.Set(all)
		return all[i].Name
	}
	shown := func(ch code.OutputChannel) bool { return ch.ID == channel.Peek() }
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		codeDemoButton("Write line", func() {
			log("write to " + edit(shown, func(ch *code.OutputChannel) {
				ch.Lines = append(slices.Clone(ch.Lines), fmt.Sprintf("line %d", len(ch.Lines)+1))
			}))
		})
	})
	last := channel.Peek()
	r := code.OutputPanel(channels, channel, follow, code.OutputPanelOptions{OnClear: func(name string) {
		edit(func(ch code.OutputChannel) bool { return ch.Name == name }, func(ch *code.OutputChannel) { ch.Lines = nil })
		log("cleared " + name)
	}}).Style(s.Size(560, 300)).Disabled(disabled)
	r.OnChange(func() {
		if now := channel.Peek(); now != last {
			last = now
			all := channels.Peek()
			log("channel " + all[slices.IndexFunc(all, shown)].Name)
		}
	})
}
