package chat

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CodeBlockOptions configure a CodeBlock.
type CodeBlockOptions struct {
	// Language picks the highlighting: go, javascript, typescript, python, json, shell, sql.
	Language    string
	LineNumbers bool
	// Wrap and Collapsed set the toggles' first state.
	Wrap, Collapsed bool
	// OnCopy runs after the code is written to the clipboard.
	OnCopy func()
}

// CodeBlock shows code with a language label, highlighting, copy, collapse and wrap toggles.
func CodeBlock[S ui.StringValue](code S, opts CodeBlockOptions) ui.Element {
	if core.IsNil(code) {
		panic("mujica: CodeBlock requires non-nil code")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	text := core.Str(code)
	wrap, collapsed := ui.NewSignal(opts.Wrap), ui.NewSignal(opts.Collapsed)
	lines := ui.NewMemoFunc(func() []string { return strings.Split(strings.TrimSuffix(text(), "\n"), "\n") },
		func(a, b []string) bool { return strings.Join(a, "\n") == strings.Join(b, "\n") })
	root := ui.Column().Style(s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Background(k.Surface), s.Overflow(s.Clip), s.MinWidth(0))
	return root.Children(func() {
		ui.Row().Style(s.Padding(0, u, 0, u*3), s.Gap(u), s.Align(s.Center), s.Background(k.SurfaceHover)).Children(func() {
			lang := func() string {
				if opts.Language == "" {
					return core.Msg("code_block.plain")
				}
				return opts.Language
			}
			ui.Text(lang).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true), s.Grow(1))
			codeBlockToggle("wrap-text", core.Msg("code_block.wrap"), wrap).OnChange(func() {
				slog.Debug("mujica: code_block wrap", "on", wrap.Peek())
			})
			chatCopyButton(func() string { return core.Msg("code_block.copy") }, func() {
				ui.Current().WriteClipboard(text())
				slog.Debug("mujica: code_block copy", "lines", len(lines.Peek()))
				if opts.OnCopy != nil {
					opts.OnCopy()
				}
			})
			fold := func() *ui.SVG {
				if collapsed.Get() {
					return icons.Must("chevron-down")
				}
				return icons.Must("chevron-up")
			}
			foldName := func() string {
				if collapsed.Get() {
					return fmt.Sprintf(core.Msg("code_block.expand"), len(lines.Get()))
				}
				return core.Msg("code_block.collapse")
			}
			core.IconAction(fold, foldName, func() {
				collapsed.Set(!collapsed.Peek())
				slog.Debug("mujica: code_block collapse", "on", collapsed.Peek())
			})
		})
		ui.Show(func() bool { return !collapsed.Get() }, func() {
			look := s.Of(s.Padding(u*2, u*3), s.Font(theme.MonoFont), s.FontSize(core.FontSize(13)))
			body := func(wrapped bool) func() {
				return func() {
					ui.Column().Style(s.MinWidth(0), s.Grow(1)).Children(func() {
						ui.DynamicOn(func() string { return strings.Join(lines.Get(), "\n") }, func(string) {
							codeBlockLines(ui.Untrack(lines.Get), opts, wrapped)
						})
					})
				}
			}
			ui.Show(wrap, func() {
				ui.Column().Style(look, s.MinWidth(0)).Children(body(true))
			}, func() {
				ui.ScrollView().Style(look, s.Direction(s.Horizontal), s.Align(s.Start)).Children(body(false))
			})
		})
	})
}

// codeBlockLines builds numbered, highlighted lines.
func codeBlockLines(lines []string, opts CodeBlockOptions, wrap bool) {
	k := core.Tokens()
	u := core.Density().Unit()
	digits := len(fmt.Sprint(len(lines)))
	inBlock := false
	for i, line := range lines {
		var toks []internal.Token
		toks, inBlock = internal.Highlight(opts.Language, line, inBlock)
		ui.Row().Style(s.Gap(u*3), s.Align(s.Start)).Children(func() {
			if opts.LineNumbers {
				ui.Text(fmt.Sprintf("%*d", digits, i+1)).Style(s.TextColor(k.TextMuted), s.NoShrink(true), s.NoWrap(true))
			}
			spans := make([]ui.Span, len(toks))
			for j, t := range toks {
				spans[j] = ui.Span{Text: t.Text, Style: s.Of(s.TextColor(codeBlockColor(k, t.Kind)), s.Italic(t.Kind == internal.TokComment))}
			}
			if len(spans) == 0 {
				spans = []ui.Span{{Text: " "}}
			}
			t := ui.Spans(spans).Style(s.MinWidth(0))
			if wrap {
				t.Style(s.Grow(1))
			} else {
				t.Style(s.NoWrap(true))
			}
		})
	}
}

// codeBlockColor colors a token from the theme; comments are also italic.
func codeBlockColor(k theme.Tokens, kind internal.TokenKind) s.Color {
	switch kind {
	case internal.TokKeyword:
		return k.AccentText
	case internal.TokString:
		return k.Success
	case internal.TokNumber:
		return k.Warning
	case internal.TokComment, internal.TokPunct:
		return k.TextMuted
	case internal.TokType:
		return k.Info
	}
	return k.Text
}

// codeBlockToggle is a pressed-state icon button; on shows a Selection face and frame.
func codeBlockToggle(icon, label string, on *ui.Signal[bool]) ui.Element {
	k := core.Tokens()
	b := ui.ToggleBase(on).Style(s.Width(theme.MinHitSize), s.Height(theme.MinHitSize), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)),
		s.Checked(s.Background(k.Selection), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText), s.TextColor(k.AccentText))).Label(label)
	return b.Children(func() { ui.Icon(icons.Must(icon)).Style(s.Size(16, 16)) })
}
