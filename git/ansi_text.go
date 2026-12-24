package git

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AnsiTextOptions configure an AnsiText.
type AnsiTextOptions struct {
	// Wrap breaks long lines at the width.
	Wrap bool
}

// ansiTextLine is one line and the style carried into it.
type ansiTextLine struct {
	n    int
	text string
	st   internal.AnsiStyle
}

// AnsiText renders terminal output with its SGR styles.
func AnsiText[T ui.StringValue](text T, opts AnsiTextOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: AnsiText requires non-nil text")
	}
	k := core.Tokens()
	read := core.Str(text)
	lines := func() []ansiTextLine {
		var out []ansiTextLine
		var st internal.AnsiStyle
		for i, line := range strings.Split(read(), "\n") {
			out = append(out, ansiTextLine{i, line, st})
			_, st = internal.ParseAnsi(line, st)
		}
		return out
	}
	return ui.Column().Style(s.Font(theme.MonoFont), s.TextColor(k.Text), s.NoShrink(true)).Children(func() {
		ui.For(lines, func(l ansiTextLine) int { return l.n }, func(l ansiTextLine) {
			spans, _ := internal.ParseAnsi(l.text, l.st)
			out := make([]ui.Span, 0, len(spans))
			for _, sp := range spans {
				out = append(out, ansiTextSpan(k, sp))
			}
			if len(out) == 0 {
				out = append(out, ui.Span{Text: " "})
			}
			ui.Spans(out).Style(s.NoWrap(!opts.Wrap))
		})
	})
}

// ansiLook is one parsed span's look in theme colors.
type ansiLook struct {
	fg, bg                                 s.Color
	hasBG, bold, italic, underline, strike bool
}

// ansiTextLook maps one parsed span onto theme-readable colors.
func ansiTextLook(k theme.Tokens, sp internal.AnsiSpan) ansiLook {
	fg, hasFG := internal.AnsiResolve(sp.Style.FG)
	if !hasFG {
		fg = k.Text
	}
	bg, hasBG := internal.AnsiResolve(sp.Style.BG)
	if sp.Style.Inverse {
		if !hasBG {
			bg = k.Surface
		}
		fg, bg, hasBG = bg, fg, true
	}
	if sp.Style.Dim {
		fg = fg.Alpha(0.6)
	}
	return ansiLook{fg: fg, bg: bg, hasBG: hasBG, bold: sp.Style.Bold, italic: sp.Style.Italic, underline: sp.Style.Underline, strike: sp.Style.Strike}
}

func ansiTextSpan(k theme.Tokens, sp internal.AnsiSpan) ui.Span {
	l := ansiTextLook(k, sp)
	look := []s.Attr{s.TextColor(l.fg), s.Italic(l.italic), s.Underline(l.underline), s.Strikethrough(l.strike)}
	if l.bold {
		look = append(look, s.FontWeight(700))
	}
	if l.hasBG {
		look = append(look, s.Background(l.bg))
	}
	return ui.Span{Text: sp.Text, Style: s.Of(look...)}
}
