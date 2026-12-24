package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const codeCategory = "Terminal & Code"

var codePages = []page{
	{ID: "321", Name: "Terminal", ZhName: "终端", Category: codeCategory, Demo: codeTerminalDemo, Code: codeTerminalCode,
		Keys: "Focused: keys and text go to the PTY; Ctrl+letters send control codes; Cmd+C/V (Ctrl+Shift+C/V elsewhere) copy and paste; Shift+PageUp/PageDown scroll back; drag selects."},
	{ID: "322", Name: "TerminalTabs", ZhName: "终端标签", Category: codeCategory, Demo: codeTerminalTabsDemo, Code: codeTerminalTabsCode,
		Keys: "Left/Right, Home/End switch tabs; F2 or double-click renames (Enter saves, Escape cancels); Delete closes, asking first while a process runs."},
	{ID: "323", Name: "TerminalSearch", ZhName: "终端搜索", Category: codeCategory, Demo: codeTerminalSearchDemo, Code: codeTerminalSearchCode,
		Keys: "Enter / Shift+Enter go to the next / previous match; Cmd+G (F3 elsewhere) too."},
	{ID: "324", Name: "CommandHistory", ZhName: "命令历史", Category: codeCategory, Demo: codeCommandHistoryDemo, Code: codeCommandHistoryCode,
		Keys: "Up/Down choose; Enter or double-click replays; typing in the list jumps by command."},
	{ID: "325", Name: "LogViewer", ZhName: "日志查看器", Category: codeCategory, Demo: codeLogViewerDemo, Code: codeLogViewerCode,
		Keys: "Space toggles a level or Follow; arrows, PageUp/PageDown, Home/End scroll the log."},
	{ID: "326", Name: "ProcessList", ZhName: "进程列表", Category: codeCategory, Demo: codeProcessListDemo, Code: codeProcessListCode,
		Keys: "Up/Down choose; Delete ends the chosen process after confirming; click a header to sort, again to reverse."},
	{ID: "327", Name: "CodeViewer", ZhName: "代码查看器", Category: codeCategory, Demo: codeCodeViewerDemo, Code: codeCodeViewerCode,
		Keys: "Up/Down move the current line; Shift extends; Cmd/Ctrl+C copies; Left folds, Right unfolds."},
	{ID: "328", Name: "Minimap", ZhName: "代码缩略图", Category: codeCategory, Demo: codeMinimapDemo, Code: codeMinimapCode,
		Keys: "Up/Down move a line, PageUp/PageDown a screen, Home/End to the ends; click or drag jumps."},
	{ID: "329", Name: "FindWidget", ZhName: "查找替换", Category: codeCategory, Demo: codeFindWidgetDemo, Code: codeFindWidgetCode,
		Keys: "Enter / Shift+Enter next / previous match; Enter in the replace field replaces the current match."},
	{ID: "330", Name: "SearchPanel", ZhName: "多文件搜索", Category: codeCategory, Demo: codeSearchPanelDemo, Code: codeSearchPanelCode,
		Keys: "Up/Down choose; Enter opens a match or folds a file; Left folds, Right unfolds a file."},
	{ID: "331", Name: "ProblemsPanel", ZhName: "问题面板", Category: codeCategory, Demo: codeProblemsDemo, Code: codeProblemsPanelCode,
		Keys: "Space toggles a severity; Up/Down choose; Enter opens a problem or folds a file; Left/Right fold and unfold."},
	{ID: "332", Name: "OutputPanel", ZhName: "输出面板", Category: codeCategory, Demo: codeOutputDemo, Code: codeOutputPanelCode,
		Keys: "Tab reaches the channel menu, Follow and Clear; arrows choose a channel in the open menu."},
	{ID: "333", Name: "SymbolOutline", ZhName: "符号大纲", Category: codeCategory, Demo: codeSymbolDemo, Code: codeSymbolOutlineCode,
		Keys: "Up/Down move; Right opens, Left closes; Enter or double-click jumps; typing jumps by name."},
	{ID: "334", Name: "CompletionMenu", ZhName: "补全菜单", Category: codeCategory, Demo: codeCompletionDemo, Code: codeCompletionMenuCode,
		Keys: "While typing: Down/Up move, Tab or Enter accepts, Escape closes; the editor keeps the focus."},
	{ID: "335", Name: "DebugToolbar", ZhName: "调试工具栏", Category: codeCategory, Demo: codeDebugDemo, Code: codeDebugToolbarCode,
		Keys: "F5 continue, F6 pause, F10 step over, F11 step into, Shift+F11 step out, Cmd/Ctrl+Shift+F5 restart, Shift+F5 stop; Left/Right inside the toolbar."},
	{ID: "336", Name: "BreakpointList", ZhName: "断点列表", Category: codeCategory, Demo: codeBreakpointDemo, Code: codeBreakpointListCode,
		Keys: "Space toggles; Enter on a location opens it; the condition field saves with Enter, cancels with Escape."},
	{ID: "337", Name: "CallStack", ZhName: "调用栈", Category: codeCategory, Demo: codeCallStackDemo, Code: codeCallStackCode,
		Keys: "Up/Down choose a frame; Enter folds a thread; Left/Right fold and unfold."},
	{ID: "338", Name: "VariablesPanel", ZhName: "变量面板", Category: codeCategory, Demo: codeVariablesDemo, Code: codeVariablesPanelCode,
		Keys: "Up/Down move; Right opens, Left closes; Enter, F2 or double-click edits a leaf; Enter saves, Escape cancels."},
	{ID: "339", Name: "HexViewer", ZhName: "十六进制查看器", Category: codeCategory, Demo: codeHexDemo, Code: codeHexViewerCode,
		Keys: "Arrows move by byte and row; Shift extends; Home/End go to the row ends; Cmd/Ctrl+C copies hex."},
	{ID: "340", Name: "Flamegraph", ZhName: "火焰图", Category: codeCategory, Demo: codeFlamegraphDemo, Code: codeFlamegraphCode,
		Keys: "Up parent, Down first child, Left/Right siblings; Enter zooms in, Escape zooms out; the readout is announced."},
}

// codeDemoCheck is a switch that logs its changes.
func codeDemoCheck(v *ui.Signal[bool], label string, log func(string)) {
	input.Switch(v, label, input.SwitchOptions{}).OnChange(func() { log(fmt.Sprintf("%s: %v", label, v.Peek())) })
}

func codeDemoControls(fn func()) {
	ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Center), s.Margin(0, 0, 16, 0)).Children(fn)
}

// codeDemoButton is a secondary button of the demo controls.
func codeDemoButton(label string, fn func()) ui.Element {
	return input.Button(label, fn, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
}

func codeTerminalDemo(log func(string)) {
	term, line := &code.TerminalState{}, ""
	// A body writes no signal, and Write marks the screen changed.
	ui.Current().Post(func() { term.Write("Welcome to the \x1b[1;35mcourt\x1b[0m shell. Type and press Enter.\r\n$ ") })
	disabled := ui.NewSignal(false)
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		codeDemoButton("Clear screen", func() {
			term.Write("\x1b[2J\x1b[H$ ")
			log("clear screen")
		})
	})
	// A tiny echo shell stands in for the PTY.
	code.Terminal(term, code.TerminalOptions{
		Input: func(data string) {
			log(fmt.Sprintf("input %q", data))
			for _, r := range data {
				switch r {
				case '\r':
					term.Write("\r\n" + codeShell(line) + "$ ")
					line = ""
				case 0x7f:
					if line != "" {
						line = line[:len(line)-1]
						term.Write("\b \b")
					}
				default:
					if r >= ' ' {
						line += string(r)
						term.Write(string(r))
					}
				}
			}
		},
		Resized: func(cols, rows int) { log(fmt.Sprintf("resized %d×%d", cols, rows)) },
	}).Style(s.Size(640, 260)).Disabled(disabled)
}

// codeShell answers a few commands for the demo terminal.
func codeShell(line string) string {
	switch f := strings.Fields(line); {
	case len(f) == 0:
		return ""
	case f[0] == "ls":
		return "\x1b[34mchronicles\x1b[0m  decrees.txt  \x1b[32mseal.sh\x1b[0m\r\n"
	case f[0] == "echo":
		return strings.Join(f[1:], " ") + "\r\n"
	case f[0] == "date":
		return ui.Current().Now().Format(time.RFC1123) + "\r\n"
	}
	return "\x1b[31m" + line + ": command not found\x1b[0m\r\n"
}

func codeTerminalTabsDemo(log func(string)) {
	tabs := ui.NewSignalFunc([]code.TerminalTab{{ID: "1", Title: "zsh"}, {ID: "2", Title: "build", Busy: true}, {ID: "3", Title: "logs"}}, nil)
	active, disabled := ui.NewSignal("1"), ui.NewSignal(false)
	next, last := 4, "1"
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		codeDemoButton("New terminal", func() {
			id := fmt.Sprint(next)
			next++
			tabs.Set(append(slices.Clone(tabs.Peek()), code.TerminalTab{ID: id, Title: "shell " + id}))
			active.Set(id)
			last = id
			log("new " + id)
		})
	})
	opts := code.TerminalTabsOptions{
		OnRename: func(id string) { log("renamed " + id) },
		OnClose:  func(id string) { log("closed " + id) },
	}
	r := code.TerminalTabs(tabs, active, opts, func(id string) {
		ui.Text("Terminal " + id + " content").Style(s.TextColor(core.Tokens().TextMuted))
	}).Style(s.Width(560)).Disabled(disabled)
	r.OnChange(func() {
		if now := active.Peek(); now != last {
			last = now
			log("active " + now)
		}
	})
}

func codeTerminalSearchDemo(log func(string)) {
	term := &code.TerminalState{}
	ui.Current().Post(func() {
		for i := range 60 {
			if i%9 == 4 {
				term.Write(fmt.Sprintf("[%02d] \x1b[31merror\x1b[0m: seal %d missing\r\n", i, i))
			} else {
				term.Write(fmt.Sprintf("[%02d] ledger page %d copied\r\n", i, i))
			}
		}
	})
	query, current, disabled := ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	ui.Column().Style(s.Width(600), s.Gap(8)).Children(func() {
		code.TerminalSearch(term, query, current).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("query %q, match %d", query.Peek(), current.Peek()+1))
		})
		code.Terminal(term, code.TerminalOptions{}).Style(s.Height(220))
	})
}

func codeCommandHistoryDemo(log func(string)) {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	var first []code.HistoryEntry
	for i, cmd := range []string{"git pull", "go build ./...", "go test ./...", "make seal", "ls -la", "git status"} {
		first = append(first, code.HistoryEntry{ID: fmt.Sprint(i), Command: cmd, Time: at.Add(time.Duration(i) * time.Minute)})
	}
	first[3].ExitCode = 2
	entries := ui.NewSignalFunc(first, nil)
	query, disabled := ui.NewSignal(""), ui.NewSignal(false)
	codeDemoControls(func() { codeDemoCheck(disabled, "Disabled", log) })
	code.CommandHistory(entries, query, func(e code.HistoryEntry) {
		log("replay " + e.Command)
		all := entries.Peek()
		entries.Set(append(slices.Clone(all), code.HistoryEntry{ID: fmt.Sprint(len(all)), Command: e.Command, Time: ui.Current().Now()}))
	}).Style(s.Size(480, 300)).Disabled(disabled)
}

func codeLogViewerDemo(log func(string)) {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	first := make([]code.LogLine, 100_000)
	words := []string{"ledger synced", "seal applied", "herald dispatched", "archive rotated"}
	for i := range first {
		first[i] = code.LogLine{ID: fmt.Sprint(i), Time: at.Add(time.Duration(i) * time.Second), Level: code.LogLevel(i % 7 % 4), Text: fmt.Sprintf("%s #%d", words[i%4], i)}
	}
	lines := ui.NewSignalFunc(first, nil)
	hidden, query, follow := ui.NewSignal([4]bool{}), ui.NewSignal(""), ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	codeDemoControls(func() {
		codeDemoCheck(disabled, "Disabled", log)
		codeDemoButton("Append line", func() {
			all := lines.Peek()
			lines.Set(append(slices.Clone(all), code.LogLine{ID: fmt.Sprint(len(all)), Time: ui.Current().Now(), Level: code.LogWarn, Text: fmt.Sprintf("late seal #%d", len(all))}))
			log("append")
		})
	})
	lastHidden, lastFollow := hidden.Peek(), follow.Peek()
	r := code.LogViewer(lines, hidden, query, follow).Style(s.Size(720, 360)).Disabled(disabled)
	// The search field reports too: only levels and Follow are logged.
	r.OnChange(func() {
		if h, f := hidden.Peek(), follow.Peek(); h != lastHidden || f != lastFollow {
			lastHidden, lastFollow = h, f
			log(fmt.Sprintf("hidden %v, follow %v", h, f))
		}
	})
}
