package chat

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MarkdownViewOptions configure a MarkdownView.
type MarkdownViewOptions struct {
	// OnLink runs with the URL of the link clicked or activated.
	OnLink func(url string)
}

// markdownKey names a block's row, which lasts while its place and kind do.
type markdownKey struct {
	at   int
	kind string
}

// MarkdownView renders a Markdown subset; a growing src parses only its last block again.
func MarkdownView[S ui.StringValue](src S, opts MarkdownViewOptions) ui.Element {
	if core.IsNil(src) {
		panic("mujica: MarkdownView requires non-nil src")
	}
	u := core.Density().Unit()
	text := core.Str(src)
	doc := &internal.Markdown{}
	blocks := ui.NewMemoFunc(func() []internal.MdBlock {
		if from := doc.Update(text()); from < len(doc.Blocks) {
			slog.Debug("mujica: markdown_view parse", "from", from, "blocks", len(doc.Blocks))
		}
		return slices.Clone(doc.Blocks)
	}, func(_, _ []internal.MdBlock) bool { return false })
	keys := ui.NewMemoFunc(func() []markdownKey {
		var out []markdownKey
		for i, b := range blocks.Get() {
			out = append(out, markdownKey{i, fmt.Sprint(b.Kind, b.Lang)})
		}
		return out
	}, slices.Equal[[]markdownKey])
	return ui.Column().Style(s.Gap(u*3), s.MinWidth(0)).Children(func() {
		ui.For(keys, func(k markdownKey) markdownKey { return k }, func(k markdownKey) {
			ui.Column().Style(s.MinWidth(0)).Children(func() { markdownRow(blocks, k.at, opts) })
		})
	})
}

// markdownRow builds block at; a code block follows its text, so that its toggles last.
func markdownRow(blocks *ui.Memo[[]internal.MdBlock], at int, opts MarkdownViewOptions) {
	block := func() internal.MdBlock {
		if all := blocks.Get(); at < len(all) {
			return all[at]
		}
		return internal.MdBlock{}
	}
	if first := ui.Untrack(block); first.Kind == internal.BlockCode {
		CodeBlock(func() string { return block().Code }, CodeBlockOptions{Language: first.Lang})
		return
	}
	ui.DynamicOn(func() string { return fmt.Sprintf("%+v", block()) }, func(string) {
		b := ui.Untrack(block)
		markdownBlock(&b, opts)
	})
}

// markdownBlock builds one block other than code.
func markdownBlock(b *internal.MdBlock, opts MarkdownViewOptions) {
	k := core.Tokens()
	u := core.Density().Unit()
	switch b.Kind {
	case internal.BlockHeading:
		size := []float32{theme.H1Size, theme.H2Size, theme.H3Size}[min(b.Level, 3)-1]
		markdownSpans(b.Spans, opts).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(size)), s.FontWeight(600)).Role(ui.RoleText)
	case internal.BlockParagraph:
		markdownSpans(b.Spans, opts)
	case internal.BlockQuote:
		ui.Row().Style(s.Padding(0, 0, 0, u*3), s.BorderWidth(0, 0, 0, 3), s.BorderColor(k.Border)).Children(func() {
			markdownSpans(b.Spans, opts).Style(s.TextColor(k.TextMuted), s.Grow(1))
		})
	case internal.BlockList:
		ui.Column().Style(s.Gap(u)).Role(ui.RoleList).Children(func() {
			for _, it := range b.Items {
				ui.Row().Style(s.Gap(u*2), s.Align(s.Start), s.Padding(0, 0, 0, float32(it.Depth)*u*5)).Role(ui.RoleListItem).Children(func() {
					mark := "•"
					if it.Number > 0 {
						mark = fmt.Sprintf("%d.", it.Number)
					}
					ui.Text(mark).Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.MinWidth(u*4), s.NoShrink(true))
					markdownSpans(it.Spans, opts).Style(s.Grow(1), s.MinWidth(0))
				})
			}
		})
	case internal.BlockTable:
		align := make([]s.Alignment, len(b.Align))
		for i, a := range b.Align {
			align[i] = []s.Alignment{s.Start, s.Center, s.End}[a]
		}
		TableBlock(b.Header, b.Rows, TableBlockOptions{Align: align})
	case internal.BlockRule:
		ui.Box().Style(s.Height(u * 4)).Draw(func(p *ui.Painter, r ui.Rect) {
			internal.RuleDiamond(p, r, u*2, 5, k.Ornament)
		})
	}
}

// markdownSpans is a paragraph of styled spans; links are focusable and report their URL when used.
func markdownSpans(spans []internal.MdSpan, opts MarkdownViewOptions) ui.Element {
	k := core.Tokens()
	return ui.RichText(func() {
		for _, sp := range spans {
			e := ui.Text(sp.Text)
			if sp.Strong {
				e.Style(s.FontWeight(700))
			}
			if sp.Em {
				e.Style(s.Italic(true))
			}
			if sp.Strike {
				e.Style(s.Strikethrough(true))
			}
			if sp.Code {
				e.Style(s.Font(theme.MonoFont), s.TextBackground(k.SurfaceHover))
			}
			if sp.URL == "" {
				continue
			}
			e.Style(s.TextColor(k.AccentText), s.Underline(true), s.Cursor(s.CursorPointer)).Focusable().Role(ui.RoleLink).Tooltip(sp.URL)
			e.OnClick(func() {
				slog.Debug("mujica: markdown_view link")
				if opts.OnLink != nil {
					opts.OnLink(sp.URL)
				}
			})
		}
	}).Style(s.MinWidth(0))
}
