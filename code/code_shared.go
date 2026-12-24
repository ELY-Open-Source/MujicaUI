package code

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CodeSize is the design size of code and terminal text.
const CodeSize float32 = 13

// codeText is the look of scaled monospace code.
func codeText() s.Attr {
	return s.Of(s.Font(theme.MonoFont), s.FontSize(core.FontSize(CodeSize)))
}

// CodeMono is a single-line monospace text.
func CodeMono[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(codeText(), s.SingleLine(true))
}

// CodeCaption is muted caption text.
func CodeCaption[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted), s.SingleLine(true))
}

// CodeTokenColor colors a syntax token kind.
func CodeTokenColor(k theme.Tokens, kind internal.TokenKind) s.Color {
	switch kind {
	case internal.TokKeyword:
		return k.AccentText
	case internal.TokString:
		return k.Success
	case internal.TokNumber:
		return k.Warning
	case internal.TokComment:
		return k.TextMuted
	case internal.TokType:
		return k.Info
	}
	return k.Text
}

// codeAnsiColor maps a terminal color onto the theme; the zero color is the default.
func codeAnsiColor(k theme.Tokens, a internal.AnsiColor) s.Color {
	if a.Kind == internal.AnsiIndexed && a.Index < 16 {
		// The mix reads channels, so it takes the resolved colors.
		base := [8]s.Color{k.TextMuted, k.Danger, k.Success, k.Warning, k.Info, k.AccentText, {}, k.Text}
		if a.Index%8 == 6 {
			res := core.Resolved()
			return res.Info.Mix(res.Success, 0.5)
		}
		return base[a.Index%8]
	}
	col, _ := internal.AnsiResolve(a)
	return col
}

// CodeAnsiSpans turns ANSI text into themed spans; a binding that calls it follows light and dark.
func CodeAnsiSpans(line string) []ui.Span {
	k := core.Tokens()
	parts, _ := internal.ParseAnsi(line, internal.AnsiStyle{})
	spans := make([]ui.Span, 0, len(parts))
	for _, p := range parts {
		var look []s.Attr
		if p.Style.FG.Kind != (internal.AnsiColor{}).Kind {
			look = append(look, s.TextColor(codeAnsiColor(k, p.Style.FG)))
		}
		if p.Style.BG.Kind != (internal.AnsiColor{}).Kind {
			look = append(look, s.Background(codeAnsiColor(k, p.Style.BG).Alpha(0.3)))
		}
		if p.Style.Underline {
			look = append(look, s.Underline(true))
		}
		if p.Style.Strike {
			look = append(look, s.Strikethrough(true))
		}
		if p.Style.Italic {
			look = append(look, s.Italic(true))
		}
		if p.Style.Bold {
			look = append(look, s.FontWeight(700))
		}
		spans = append(spans, ui.Span{Text: p.Text, Style: s.Of(look...)})
	}
	return spans
}

// codeMatchLook marks a query match.
func codeMatchLook() s.Attr {
	k := core.Tokens()
	return s.Of(s.Background(k.Selection), s.Underline(true), s.DecorationColor(k.AccentText), s.FontWeight(600))
}

// CodeMatchSpans marks each query match in text.
func CodeMatchSpans(text, query string) []ui.Span {
	if query == "" {
		return []ui.Span{{Text: text}}
	}
	lower, q := strings.ToLower(text), strings.ToLower(query)
	var spans []ui.Span
	for {
		i := strings.Index(lower, q)
		if i < 0 {
			break
		}
		if i > 0 {
			spans = append(spans, ui.Span{Text: text[:i]})
		}
		spans = append(spans, ui.Span{Text: text[i : i+len(q)], Style: codeMatchLook()})
		text, lower = text[i+len(q):], lower[i+len(q):]
	}
	if text != "" {
		spans = append(spans, ui.Span{Text: text})
	}
	return spans
}

// CodePanel is a framed surface holding a code tool.
func CodePanel() ui.Element {
	k := core.Tokens()
	return ui.Column().Style(s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.ControlRadius), s.Overflow(s.Clip))
}

// CodeHeader is a panel's top strip of tools.
func CodeHeader(fn func()) ui.Element {
	k := core.Tokens()
	u := core.Density().Unit()
	return ui.Row().Style(s.NoShrink(true), s.MinHeight(theme.MinHitSize+2*u), s.Padding(u, u*2), s.Gap(u*2), s.Align(s.Center),
		s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(fn)
}

// CodeSelectMark draws a diamond while on, which follows.
func CodeSelectMark(on func() bool) {
	k := core.Tokens()
	shown := ui.NewMemo(on)
	mark := ui.Box().Style(s.Size(8, 8), s.NoShrink(true)).Role(ui.RoleNone)
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		if shown.Peek() {
			p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), k.AccentText)
		}
	})
	ui.Effect(func() {
		shown.Get()
		mark.Repaint()
	})
}

// CodeRows builds a growing virtual list with marks over items; chosen holds the chosen row's key.
func CodeRows[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, chosen *ui.Signal[K], row func(item T)) *ui.ListElement[T, K] {
	d := core.Density()
	k := core.Tokens()
	list := ui.List(items, key, func(it T, _ ui.ListRow) {
		id := key(it)
		ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			CodeSelectMark(func() bool { return chosen.Get() == id })
			row(it)
		})
	})
	list.Select(chosen).SelectionColor(k.Selection).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
	return list
}

// CodeBadge is a kind letter in a framed square.
func CodeBadge(letter string, col s.Color) {
	ui.Box().Style(s.Size(18, 18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(col)).Role(ui.RoleNone).Children(func() {
		ui.Text(letter).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(11)), s.FontWeight(700), s.TextColor(col))
	})
}

// codeTextWidth returns the width of text in the code font.
func codeTextWidth(text string) float32 {
	return ui.ShapeText(text, codeText(), 0).Width
}

// codeIndexes counts 0 to n-1, the items of a list over lines that have no identity.
func codeIndexes(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// codeFollow keeps the newest row in view while follow is on; rows follows the row count.
func codeFollow[T any, K comparable](list *ui.ListElement[T, K], follow *ui.Signal[bool], rows func() int) {
	if follow.Peek() {
		list.FollowEnd()
	}
	ui.Watch(follow.Get, func(on, was bool) {
		if on && !was {
			list.FollowEnd()
			list.ScrollToEnd()
		}
	})
	ui.Watch(rows, func(int, int) {
		if !follow.Peek() {
			list.HoldPlace()
		}
	})
}
