package internal

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CodeSpans colors a code line; inBlock carries block comments.
func CodeSpans(k theme.Tokens, language, line string, inBlock bool) ([]ui.Span, bool) {
	toks, open := Highlight(language, line, inBlock)
	spans := make([]ui.Span, 0, len(toks))
	for _, t := range toks {
		look := s.TextColor(k.Text)
		switch t.Kind {
		case TokKeyword:
			look = s.Of(s.TextColor(k.AccentText), s.FontWeight(600))
		case TokString:
			look = s.TextColor(k.Success)
		case TokNumber:
			look = s.TextColor(k.Info)
		case TokComment:
			look = s.Of(s.TextColor(k.TextMuted), s.Italic(true))
		case TokType:
			look = s.TextColor(k.Warning)
		case TokPunct:
			look = s.TextColor(k.TextMuted)
		}
		spans = append(spans, ui.Span{Text: t.Text, Style: look})
	}
	return spans, open
}

// ansi16 are the 16 named colors, readable on Surface in light and dark.
var ansi16 = [16]s.Color{
	pair("#211C1D", "#A89A95"), pair("#A12635", "#F0A1AA"), pair("#326247", "#94C6A4"), pair("#805714", "#DFC080"),
	pair("#355E80", "#9DBDDA"), pair("#7A3B78", "#D9A6D6"), pair("#2F6B6B", "#8FCFCF"), pair("#6A5B55", "#F2EBDD"),
	pair("#6A5B55", "#BCAEAA"), pair("#B0303F", "#F5B7BE"), pair("#3B7352", "#ADD6B9"), pair("#8E6417", "#E9CF99"),
	pair("#3F6E94", "#B5CDE4"), pair("#8A4787", "#E4BDE2"), pair("#367A7A", "#A9DCDC"), pair("#211C1D", "#FFFFFF"),
}

func pair(light, dark string) s.Color { return s.LightDark(s.Hex(light), s.Hex(dark)) }

var ansiCube = [6]uint8{0, 95, 135, 175, 215, 255}

// AnsiResolve resolves a color, the 16 named ones following the theme; ok is false for default.
func AnsiResolve(col AnsiColor) (s.Color, bool) {
	switch col.Kind {
	case AnsiRGB:
		return s.RGB(col.R, col.G, col.B), true
	case AnsiIndexed:
		i := col.Index
		switch {
		case i < 16:
			return ansi16[i], true
		case i < 232:
			i -= 16
			return s.RGB(ansiCube[i/36], ansiCube[i/6%6], ansiCube[i%6]), true
		default:
			g := 8 + 10*(i-232)
			return s.RGB(g, g, g), true
		}
	}
	return s.Color{}, false
}

// StripAnsi drops SGR escapes from text.
func StripAnsi(text string) string {
	spans, _ := ParseAnsi(text, AnsiStyle{})
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	return b.String()
}
