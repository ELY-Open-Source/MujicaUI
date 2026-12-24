package git

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// InlineDiffOptions configure an InlineDiff.
type InlineDiffOptions struct {
	// Mono sets the lines in the code font.
	Mono bool
}

// InlineDiff shows old and new lines with changed words marked.
func InlineDiff[F, T ui.StringValue](from F, to T, opts InlineDiffOptions) ui.Element {
	if core.IsNil(from) || core.IsNil(to) {
		panic("mujica: InlineDiff requires non-nil text")
	}
	k := core.Tokens()
	readFrom, readTo := core.Str(from), core.Str(to)
	col := ui.Column().Style(s.Align(s.Stretch), s.NoShrink(true), s.Radius(theme.ControlRadius), s.Overflow(s.Clip))
	if opts.Mono {
		col.Style(s.Font(theme.MonoFont))
	}
	return col.Children(func() {
		ui.DynamicOn(func() [2]string { return [2]string{readFrom(), readTo()} }, func(v [2]string) {
			a, b := internal.WordDiff(v[0], v[1])
			inlineDiffLine("−", core.Msg("inline_diff.removed"), a, k.Danger, k)
			inlineDiffLine("+", core.Msg("inline_diff.added"), b, k.Success, k)
		})
	})
}

// inlineDiffLine shows one side with its changed words marked.
func inlineDiffLine(sign, name string, spans []internal.WordSpan, col s.Color, k theme.Tokens) {
	u := core.Density().Unit()
	out := make([]ui.Span, 0, len(spans))
	plain := ""
	for _, w := range spans {
		plain += w.Text
		sp := ui.Span{Text: w.Text}
		switch w.Op {
		case internal.DiffDelete:
			sp.Style = s.Of(s.Background(col.Alpha(0.22)), s.Strikethrough(true), s.DecorationColor(col))
		case internal.DiffInsert:
			sp.Style = s.Of(s.Background(col.Alpha(0.22)), s.Underline(true), s.DecorationColor(col))
		}
		out = append(out, sp)
	}
	if len(out) == 0 {
		out = append(out, ui.Span{Text: " "})
	}
	// The tint lies on Surface, as a row of its own, whatever is behind the diff.
	ui.Column().Style(s.Align(s.Stretch), s.Background(k.Surface)).Children(func() {
		ui.Row().Style(s.Align(s.Start), s.Gap(u*2), s.Padding(u, u*3), s.Background(col.Alpha(0.1))).Label(name + ": " + plain).
			Children(func() {
				ui.Text(sign).Style(s.Font(theme.MonoFont), s.FontWeight(700), s.TextColor(col), s.NoShrink(true))
				ui.Spans(out).Style(s.TextColor(k.Text), s.MinWidth(0))
			})
	})
}
