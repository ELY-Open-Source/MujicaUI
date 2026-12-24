package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestAnsiTextStripsSGRKeepsUnknown(t *testing.T) {
	tt := show(t, 400, 100, func() {
		AnsiText("\x1b[1;31merror\x1b[0m: bad\n\x1b[2Kcleared", AnsiTextOptions{})
	})
	if !tt.HasText("error: bad") {
		t.Fatalf("styled line: %q", tt.Texts())
	}
	if !tt.HasText("\x1b[2Kcleared") {
		t.Fatalf("unknown escape not kept: %q", tt.Texts())
	}
}

func TestAnsiTextSpanStyles(t *testing.T) {
	k := theme.Light()
	parse := func(text string) ansiLook {
		spans, _ := internal.ParseAnsi(text, internal.AnsiStyle{})
		return ansiTextLook(k, spans[0])
	}
	red, _ := internal.AnsiResolve(internal.AnsiColor{Kind: internal.AnsiIndexed, Index: 1})
	if l := parse("\x1b[1;3;4;31mx"); l.fg != red || !l.bold || !l.italic || !l.underline {
		t.Errorf("bold italic underline red: %+v", l)
	}
	if l := parse("\x1b[38;5;196mx"); l.fg != s.RGB(255, 0, 0) {
		t.Errorf("256 color: %+v", l.fg)
	}
	if l := parse("\x1b[38;2;10;20;30;48;2;1;2;3mx"); l.fg != s.RGB(10, 20, 30) || l.bg != s.RGB(1, 2, 3) {
		t.Errorf("true color: %+v", l)
	}
	if l := parse("\x1b[7mx"); l.fg != k.Surface || l.bg != k.Text {
		t.Errorf("inverse: %+v", l)
	}
	if l := parse("\x1b[9mx"); !l.strike || l.fg != k.Text {
		t.Errorf("strike: %+v", l)
	}
}

// TestAnsiTextFollows sets the text from outside.
func TestAnsiTextFollows(t *testing.T) {
	text := ui.NewSignal("one")
	tt := show(t, 400, 100, func() { AnsiText(text, AnsiTextOptions{}) })
	text.Set("one\ntwo")
	tt.Frame()
	if !tt.HasText("two") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestAnsiTextSnapshot(t *testing.T) {
	snapshot(t, "ansi_text", 520, 200, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			AnsiText("\x1b[1mBuilding\x1b[0m mujica \x1b[2m(v1.1)\x1b[0m\n"+
				"\x1b[32m✓\x1b[0m 300 passed  \x1b[31m✗\x1b[0m 2 failed  \x1b[33m!\x1b[0m 1 skipped\n"+
				"\x1b[30m0\x1b[31m1\x1b[32m2\x1b[33m3\x1b[34m4\x1b[35m5\x1b[36m6\x1b[37m7\x1b[90m8\x1b[91m9\x1b[92mA\x1b[93mB\x1b[94mC\x1b[95mD\x1b[96mE\x1b[97mF\x1b[0m\n"+
				"\x1b[38;5;208m256-color\x1b[0m \x1b[38;2;125;32;52mtrue color\x1b[0m \x1b[4munderline\x1b[0m \x1b[3mitalic\x1b[0m \x1b[7m inverse \x1b[0m\n"+
				"\x1b[41;97m FAIL \x1b[0m kept: \x1b[2K", AnsiTextOptions{})
		})
	})
}
