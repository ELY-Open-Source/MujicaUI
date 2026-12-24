package code

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestTerminalStateText(t *testing.T) {
	var term TerminalState
	term.Resize(10, 3)
	term.Write("hello\r\nwor")
	term.Write("ld\x1b[31m!\x1b[0m")
	if got := term.LineText(0); got != "hello" {
		t.Fatalf("line 0 %q", got)
	}
	if got := term.LineText(1); got != "world!" {
		t.Fatalf("line 1 %q", got)
	}
	if st := term.screen[1][5].st; st.FG.Index != 1 || st.FG.Kind == 0 {
		t.Fatalf("'!' style %+v, want red", st)
	}
	if st := term.screen[1][4].st; st.FG.Kind != 0 {
		t.Fatalf("'d' style %+v, want default", st)
	}
}

func TestTerminalStateCursorAndErase(t *testing.T) {
	var term TerminalState
	term.Resize(10, 3)
	term.Write("abcdef\x1b[3D")
	if x, _ := term.Cursor(); x != 3 {
		t.Fatalf("cursor after 3D at %d, want 3", x)
	}
	term.Write("\x1b[K")
	if got := term.LineText(0); got != "abc" {
		t.Fatalf("after erase-to-end %q", got)
	}
	term.Write("\x1b[2;4HX")
	if got := term.LineText(1); got != "   X" {
		t.Fatalf("after CUP %q", got)
	}
	term.Write("\x1b[2J")
	if term.LineText(0) != "" || term.LineText(1) != "" {
		t.Fatal("2J left text")
	}
	// A sequence split across writes completes on the next one.
	term.Write("\x1b[")
	term.Write("1;1Hz")
	if got := term.LineText(0); got != "z" {
		t.Fatalf("split CUP gave %q", got)
	}
}

func TestTerminalStateScrollback(t *testing.T) {
	var term TerminalState
	term.Resize(8, 2)
	for _, l := range []string{"one", "two", "three", "four"} {
		term.Write(l + "\r\n")
	}
	if term.Lines() != 5 || term.LineText(0) != "one" || term.LineText(3) != "four" {
		t.Fatalf("lines %d: %q %q", term.Lines(), term.LineText(0), term.LineText(3))
	}
	term.ScrollBack(10)
	if term.Offset() != 3 {
		t.Fatalf("offset %d, want the 3 scrollback lines", term.Offset())
	}
	term.ScrollBack(-1)
	if term.Offset() != 2 {
		t.Fatalf("offset %d after scrolling down one", term.Offset())
	}
}

func TestTerminalStateWrapsLongLines(t *testing.T) {
	var term TerminalState
	term.Resize(4, 3)
	term.Write("abcdefg")
	if term.LineText(0) != "abcd" || term.LineText(1) != "efg" {
		t.Fatalf("wrapped %q %q", term.LineText(0), term.LineText(1))
	}
}

func terminalTester(t *testing.T, term *TerminalState, opts TerminalOptions, typed *[]string, disabled bool) *ui.Tester {
	opts.Input = func(d string) { *typed = append(*typed, d) }
	return open(t, 420, 220, func() {
		Terminal(term, opts).Style(s.Size(400, 200)).Disabled(disabled)
	})
}

func TestTerminalInputAndResize(t *testing.T) {
	var term TerminalState
	var typed []string
	var size [2]int
	opts := TerminalOptions{Resized: func(cols, rows int) { size = [2]int{cols, rows} }}
	tt := terminalTester(t, &term, opts, &typed, false)
	tt.Frame()
	if size[0] < 30 || size[1] < 5 {
		t.Fatalf("resize reported %v for a 400×200 view", size)
	}
	if cols, rows := term.Size(); cols != size[0] || rows != size[1] {
		t.Fatalf("state %d×%d, reported %v", cols, rows, size)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Terminal") {
		t.Fatal("Tab did not focus the terminal")
	}
	tt.Type("ls")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	want := []string{"ls", "\r", "\x03", "\x1b[A", "\t", "\x1b[Z"}
	if strings.Join(typed, "|") != strings.Join(want, "|") {
		t.Fatalf("typed %q, want %q", typed, want)
	}
}

func TestTerminalSelectCopyPaste(t *testing.T) {
	var term TerminalState
	var typed []string
	tt := terminalTester(t, &term, TerminalOptions{}, &typed, false)
	term.Write("alpha beta")
	tt.Frame()
	cw, _, _ := terminalMetrics(ui.Font{Family: "monospace", Size: 13})
	y := float32(terminalPad + 5)
	end := ui.Point{X: terminalPad + 1 + cw*4.5, Y: y}
	tt.Press(ui.Point{X: terminalPad + 1 + cw*0.5, Y: y}, 0)
	tt.MoveTo(end)
	tt.Release(end)
	if got := term.Selection(); got != "alpha" {
		t.Fatalf("selection %q, want alpha", got)
	}
	mod := ui.Super
	if runtime.GOOS != "darwin" {
		mod = ui.Ctrl | ui.Shift
	}
	tt.Key(mod, ui.KeyC)
	if tt.Clipboard() != "alpha" {
		t.Fatalf("clipboard %q", tt.Clipboard())
	}
	tt.SetClipboard("echo hi")
	tt.Key(mod, ui.KeyV)
	if len(typed) != 1 || typed[0] != "echo hi" {
		t.Fatalf("paste sent %q", typed)
	}
}

func TestTerminalDisabledSendsNothing(t *testing.T) {
	var term TerminalState
	var typed []string
	tt := terminalTester(t, &term, TerminalOptions{}, &typed, true)
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if len(typed) != 0 {
		t.Fatalf("disabled terminal sent %q", typed)
	}
}

func TestTerminalScrollbackKeys(t *testing.T) {
	var term TerminalState
	var typed []string
	tt := terminalTester(t, &term, TerminalOptions{}, &typed, false)
	for range 40 {
		term.Write("line\r\n")
	}
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyPageUp)
	if term.Offset() == 0 {
		t.Fatal("Shift+PageUp did not scroll back")
	}
	tt.Type("q")
	if term.Offset() != 0 {
		t.Fatal("typing did not return to the bottom")
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, -100)
	if term.Offset() == 0 {
		t.Fatal("the wheel did not scroll back")
	}
}

func TestTerminalRepaintsOnWrite(t *testing.T) {
	var term TerminalState
	var typed []string
	tt := terminalTester(t, &term, TerminalOptions{}, &typed, false)
	before := snaptest.Encode(t, tt.Image())
	term.Write("seal")
	tt.Frame()
	if bytes.Equal(before, snaptest.Encode(t, tt.Image())) {
		t.Fatal("output did not repaint the terminal")
	}
}

func TestTerminalSnapshot(t *testing.T) {
	term := &TerminalState{}
	term.Resize(50, 7)
	term.Write("\x1b[1m~/court\x1b[0m $ ls\r\n\x1b[34mchronicles\x1b[0m  decrees.txt  \x1b[32mrun.sh\x1b[0m\r\n")
	term.Write("\x1b[33mwarning:\x1b[0m ledger is \x1b[7mlocked\x1b[0m\r\n\x1b[31merror\x1b[0m: missing seal\r\n\x1b[1m~/court\x1b[0m $ ")
	snapshot(t, "terminal", 420, 160, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			Terminal(term, TerminalOptions{}).Style(s.Height(136))
		})
	})
}

func TestTerminalComposes(t *testing.T) {
	var term TerminalState
	var typed []string
	tt := terminalTester(t, &term, TerminalOptions{}, &typed, false)
	tt.Key(0, ui.KeyTab)
	tt.Compose("ni", 2)
	if term.preedit != "ni" || len(typed) != 0 {
		t.Fatalf("composing %q sent %q", term.preedit, typed)
	}
	tt.Type("你")
	if term.preedit != "" || strings.Join(typed, "|") != "你" {
		t.Fatalf("commit left %q and sent %q", term.preedit, typed)
	}
}
