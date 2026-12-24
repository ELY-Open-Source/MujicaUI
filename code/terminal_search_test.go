package code

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type terminalSearchProbe struct {
	query   *ui.Signal[string]
	current *ui.Signal[int]
	moves   int
}

func terminalSearchSignals(query string, current int) *terminalSearchProbe {
	return &terminalSearchProbe{query: ui.NewSignal(query), current: ui.NewSignal(current)}
}

func terminalSearchTester(t *testing.T, term *TerminalState, p *terminalSearchProbe, disabled bool) *ui.Tester {
	return open(t, 420, 220, func() {
		ui.Column().Children(func() {
			TerminalSearch(term, p.query, p.current).Disabled(disabled).OnChange(func() { p.moves++ })
			Terminal(term, TerminalOptions{}).Style(s.Size(400, 120))
		})
	})
}

func terminalSearchFill() *TerminalState {
	term := &TerminalState{}
	term.Resize(40, 5)
	for i := range 30 {
		if i%10 == 3 {
			term.Write(fmt.Sprintf("step %d: Error found\r\n", i))
		} else {
			term.Write(fmt.Sprintf("step %d: ok\r\n", i))
		}
	}
	return term
}

func TestTerminalSearchCountsAndJumps(t *testing.T) {
	term := terminalSearchFill()
	p := terminalSearchSignals("", 0)
	tt := terminalSearchTester(t, term, p, false)
	tt.Key(0, ui.KeyTab)
	tt.Type("error")
	if len(term.matches) != 3 || !tt.HasText("1 of 3") {
		t.Fatalf("matches %d, texts %q", len(term.matches), tt.Texts())
	}
	first := term.matches[0].pos.Line
	top := len(term.back) - term.Offset()
	if first < top || first >= top+5 {
		t.Fatalf("match line %d not on screen from %d", first, top)
	}
	tt.Key(0, ui.KeyEnter)
	if p.current.Peek() != 1 || term.current != 1 || !tt.HasText("2 of 3") {
		t.Fatalf("Enter moved to %d", p.current.Peek())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if p.current.Peek() != 2 {
		t.Fatalf("Shift+Enter twice from 1 gave %d, want 2 (wraps)", p.current.Peek())
	}
	if line := term.matches[2].pos.Line; line < len(term.back)-term.Offset() {
		t.Fatalf("current match line %d above the view", line)
	}
	if p.moves < 4 {
		t.Fatalf("OnChange ran %d times", p.moves)
	}
}

func TestTerminalSearchFollowsOutsideSet(t *testing.T) {
	term := terminalSearchFill()
	p := terminalSearchSignals("", 0)
	tt := terminalSearchTester(t, term, p, false)
	p.query.Set("error")
	tt.Frame()
	if !tt.HasText("1 of 3") {
		t.Fatalf("texts %q", tt.Texts())
	}
	p.current.Set(2)
	tt.Frame()
	top := len(term.back) - term.Offset()
	if line := term.matches[2].pos.Line; !tt.HasText("3 of 3") || term.current != 2 || line < top || line >= top+term.rows {
		t.Fatalf("current %d, line %d from %d, texts %q", term.current, line, top, tt.Texts())
	}
	if p.moves != 0 {
		t.Fatalf("OnChange ran %d times for the app's own Set", p.moves)
	}
}

func TestTerminalSearchFollowsNewOutput(t *testing.T) {
	term := terminalSearchFill()
	tt := terminalSearchTester(t, term, terminalSearchSignals("error", 0), false)
	term.Write("late error\r\n")
	tt.Frame()
	if len(term.matches) != 4 || !tt.HasText("1 of 4") {
		t.Fatalf("%d matches after new output, want 4", len(term.matches))
	}
}

func TestTerminalSearchNoMatchAndDisabled(t *testing.T) {
	term := terminalSearchFill()
	p := terminalSearchSignals("zebra", 0)
	tt := terminalSearchTester(t, term, p, true)
	if !tt.HasText("No matches") || len(term.matches) != 0 {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("ok")
	if p.query.Peek() != "zebra" || p.moves != 0 {
		t.Fatalf("disabled search changed to %q", p.query.Peek())
	}
}

func TestTerminalSearchSnapshot(t *testing.T) {
	term, p := terminalSearchFill(), terminalSearchSignals("error", 1)
	snapshot(t, "terminal_search", 420, 170, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			TerminalSearch(term, p.query, p.current)
			Terminal(term, TerminalOptions{}).Style(s.Height(96))
		})
	})
}
