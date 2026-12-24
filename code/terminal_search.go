package code

import (
	"log/slog"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// terminalFound is what a search last ran over, and how many matches it found.
type terminalFound struct {
	query      string
	version, n int
}

// TerminalSearch finds query in term and shows the current match, counted from 0.
func TerminalSearch(term *TerminalState, query *ui.Signal[string], current *ui.Signal[int]) ui.Element {
	if term == nil || query == nil || current == nil {
		panic("mujica: TerminalSearch needs a terminal and a state")
	}
	term.init()
	// The matches are found as they are read, so the count is never stale.
	found := ui.NewMemo(func() terminalFound {
		q, v := query.Get(), term.version.Get()
		terminalFind(term, q)
		return terminalFound{q, v, len(term.matches)}
	})
	mark := func(reveal bool) {
		term.current = max(0, min(current.Peek(), len(term.matches)-1))
		if reveal && term.current < len(term.matches) {
			term.reveal(term.matches[term.current].pos.Line)
		}
		slog.Debug("mujica: terminal_search move", "matches", len(term.matches), "current", term.current)
	}
	found.Peek()
	mark(true)
	// The field stands in a root of its own: a move would reach the handler that resets current.
	root := ui.Column()
	// shown repaints the terminal with the highlights, and scrolls to the current one.
	shown := func(reveal bool) {
		mark(reveal)
		term.marks.Set(term.marks.Peek() + 1)
	}
	root.Children(func() {
		field, _ := input.SearchInput(query, input.SearchInputOptions{Find: true, Current: current, Label: core.Msg("terminal_search.label"),
			Matches: func() int { return found.Get().n }, OnMove: func() {
				shown(true)
				root.SetChanged()
			}})
		field.OnChange(func() {
			current.Set(0)
			root.SetChanged()
		})
	})
	// New output finds anew without scrolling; a new query or choice scrolls.
	ui.Watch(found.Get, func(now, was terminalFound) { shown(now.query != was.query) })
	ui.Watch(current.Get, func(int, int) { shown(true) })
	return root
}

// terminalFind lists the matches of query, ignoring case.
func terminalFind(term *TerminalState, query string) {
	term.matches = term.matches[:0]
	q := []rune(strings.ToLower(query))
	if len(q) == 0 {
		return
	}
	for i := range term.Lines() {
		line := []rune(strings.ToLower(term.LineText(i)))
		for col := 0; col+len(q) <= len(line); col++ {
			if string(line[col:col+len(q)]) == string(q) {
				term.matches = append(term.matches, terminalMatch{TerminalPos{i, col}, len(q)})
				col += len(q) - 1
			}
		}
	}
}
