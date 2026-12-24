package code

import (
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CodeViewerOptions configure a CodeViewer.
type CodeViewerOptions struct {
	// Language follows and picks the highlighting; nil or empty is plain.
	Language func() string
	// Label names the view for assistive technology.
	Label string
}

// CodeViewerState is a CodeViewer's current line, selection, folds and lines in view.
type CodeViewerState struct {
	// Line is the current line index, or -1; setting it unfolds, selects and scrolls to it.
	Line int
	// Selection holds the selected line indices.
	Selection []int
	// Folded holds the first lines of folded blocks.
	Folded []int
	// Top is the first line in view; setting it scrolls there.
	Top int
	// Visible counts the lines from Top to the last one in view; the viewer writes it.
	Visible int
}

// codeLine is one shown line; end is the last line of the block it opens.
type codeLine struct {
	n       int
	text    string
	inBlock bool
	end     int
}

// codeViewer holds what the parts of a CodeViewer share.
type codeViewer struct {
	c      *ui.Context
	state  *ui.Signal[CodeViewerState]
	lang   *ui.Memo[string]
	all    *ui.Memo[[]codeLine]
	shown  *ui.Memo[[]codeLine]
	folded *ui.Memo[[]int]
	cursor *ui.Signal[int]
	picked *ui.Set[int]
	root   ui.Element
	list   *ui.ListElement[codeLine, int]
	// top is the Top the list was last told or reported.
	top     int
	posting bool
}

// CodeViewer is a read-only, foldable, virtualized code view; the caller makes state with ui.NewSignalFunc.
func CodeViewer[V ui.ListValue[string]](lines V, state *ui.Signal[CodeViewerState], opts CodeViewerOptions) ui.Element {
	read := core.List[string](lines)
	if read == nil {
		panic("mujica: CodeViewer requires non-nil lines")
	}
	if state == nil {
		panic("mujica: CodeViewer needs a state")
	}
	v := &codeViewer{c: ui.Current(), state: state, picked: ui.NewSet(state.Peek().Selection...)}
	v.lang = ui.NewMemo(func() string {
		if opts.Language == nil {
			return ""
		}
		return opts.Language()
	})
	v.all = ui.NewMemoFunc(func() []codeLine { return codeViewerScan(read(), v.lang.Get()) }, nil)
	v.folded = ui.NewMemoFunc(func() []int { return state.Get().Folded }, slices.Equal)
	v.shown = ui.NewMemoFunc(func() []codeLine {
		all, folded := v.all.Get(), v.folded.Get()
		shown := make([]codeLine, 0, len(all))
		for i := 0; i < len(all); i++ {
			shown = append(shown, all[i])
			if slices.Contains(folded, i) {
				i = all[i].end
			}
		}
		return shown
	}, nil)
	start := state.Peek()
	v.cursor = ui.NewSignal(start.Line)
	v.root = CodePanel()
	d := core.Density()
	v.root.Children(func() {
		ui.Show(func() bool { return len(v.all.Get()) == 0 }, func() {
			CodeCaption(core.Msg("code_viewer.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() { v.build(opts.Label) })
	})
	return v.root
}

// build makes the list and ties it to the state.
func (v *codeViewer) build(label string) {
	d, k := core.Density(), core.Tokens()
	gutter := ui.NewMemo(func() float32 {
		return codeTextWidth(strings.Repeat("9", len(fmt.Sprint(len(v.all.Get())))))
	})
	v.list = ui.List(v.shown, func(l codeLine) int { return l.n }, func(l codeLine, _ ui.ListRow) { v.row(l, gutter.Get) })
	v.list.Select(v.cursor).SelectMany(v.picked).SelectionColor(k.Selection).
		RowLabel(func(l codeLine) string { return fmt.Sprintf("%d %s", l.n+1, l.text) }).
		Label(label).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
	v.list.OnChange(func() {
		st := v.state.Peek()
		st.Line = v.cursor.Peek()
		st.Selection = slices.Sorted(slices.Values(v.picked.PeekKeys()))
		v.state.Set(st)
		v.root.SetChanged()
		slog.Debug("mujica: code_viewer line", "line", st.Line)
	})
	v.list.OnKey(func(ev ui.KeyEvent) bool { return v.key(ev) })
	ui.Watch(func() int { return v.state.Get().Line }, func(now, _ int) {
		if now != v.cursor.Peek() {
			v.goTo(now)
		}
	})
	ui.WatchFunc(func() []int { return v.state.Get().Selection }, func(now, _ []int) { v.picked.Replace(now...) }, slices.Equal)
	ui.Watch(func() int { return v.state.Get().Top }, func(now, _ int) {
		if now != v.top {
			v.top = now
			v.list.ScrollTo(v.rowOf(now), s.Start)
		}
	})
	if start := v.state.Peek(); start.Line >= 0 {
		// A body writes no signal.
		v.c.Post(func() { v.goTo(start.Line) })
	} else if start.Top > 0 {
		v.top = start.Top
		v.list.ScrollTo(v.rowOf(start.Top), s.Start)
	}
	v.root.Draw(func(*ui.Painter, ui.Rect) { v.report() })
}

// rowOf is the row showing line, or the next one when a fold hides it.
func (v *codeViewer) rowOf(line int) int {
	shown := v.shown.Peek()
	row, _ := slices.BinarySearchFunc(shown, line, func(l codeLine, n int) int { return l.n - n })
	return max(0, min(row, len(shown)-1))
}

// goTo unfolds around line, selects it and scrolls it into view.
func (v *codeViewer) goTo(line int) {
	v.cursor.Set(line)
	all := v.all.Peek()
	if line < 0 || line >= len(all) {
		return
	}
	st := v.state.Peek()
	st.Folded = slices.DeleteFunc(slices.Clone(st.Folded), func(start int) bool {
		return start >= 0 && start < line && line <= all[start].end
	})
	st.Selection = []int{line}
	v.picked.Replace(st.Selection...)
	v.state.Set(st)
	// The list takes the unfolded rows first.
	v.c.Post(func() { v.list.ScrollTo(v.rowOf(line), 0) })
}

// report writes the lines in view to the state after a frame.
func (v *codeViewer) report() {
	if v.posting {
		return
	}
	top, count, ok := v.view()
	if st := v.state.Peek(); !ok || st.Top == top && st.Visible == count {
		return
	}
	v.posting = true
	v.c.Post(func() {
		v.posting = false
		if top, count, ok := v.view(); ok {
			st := v.state.Peek()
			st.Top, st.Visible = top, count
			v.top = top
			v.state.Set(st)
		}
	})
}

// view is the first line in view and the count to the last.
func (v *codeViewer) view() (top, count int, ok bool) {
	if !v.list.Valid() {
		return 0, 0, false
	}
	shown := v.shown.Peek()
	a, b := v.list.Visible()
	b = min(b, len(shown))
	if a < 0 || b <= a {
		return 0, 0, false
	}
	return shown[a].n, shown[b-1].n - shown[a].n + 1, true
}

// key copies the selection and folds with Left and Right.
func (v *codeViewer) key(ev ui.KeyEvent) bool {
	copyMods := ui.Cmd
	if runtime.GOOS != "darwin" {
		copyMods = ui.Ctrl
	}
	all, line := v.all.Peek(), v.cursor.Peek()
	on := line >= 0 && line < len(all)
	folded := slices.Contains(v.folded.Peek(), line)
	switch {
	case ev.Mods == copyMods && ev.Key == ui.KeyC:
		picked := slices.Sorted(slices.Values(v.picked.PeekKeys()))
		if len(picked) == 0 && on {
			picked = []int{line}
		}
		var out []string
		for _, l := range picked {
			if l >= 0 && l < len(all) {
				out = append(out, all[l].text)
			}
		}
		v.c.WriteClipboard(strings.Join(out, "\n"))
		slog.Debug("mujica: code_viewer copy", "lines", len(out))
	case ev.Mods == 0 && ev.Key == ui.KeyLeft && on && all[line].end > line && !folded:
		v.toggle(line)
	case ev.Mods == 0 && ev.Key == ui.KeyRight && on && folded:
		v.toggle(line)
	default:
		return false
	}
	return true
}

func (v *codeViewer) toggle(line int) {
	st := v.state.Peek()
	folded := slices.Contains(st.Folded, line)
	if folded {
		st.Folded = slices.DeleteFunc(slices.Clone(st.Folded), func(n int) bool { return n == line })
	} else {
		st.Folded = append(slices.Clone(st.Folded), line)
	}
	v.state.Set(st)
	v.root.SetChanged()
	slog.Debug("mujica: code_viewer fold", "line", line, "folded", !folded)
}

// row is one line with its mark, fold button and number.
func (v *codeViewer) row(l codeLine, gutter func() float32) {
	d, k := core.Density(), core.Tokens()
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2, 0, 0), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		CodeSelectMark(func() bool { return v.cursor.Get() == l.n })
		if l.end > l.n {
			folded := func() bool { return slices.Contains(v.folded.Get(), l.n) }
			fold, unfold := core.Msg("code_viewer.fold"), core.Msg("code_viewer.unfold")
			core.IconAction(func() *ui.SVG {
				if folded() {
					return icons.Must("chevron-right")
				}
				return icons.Must("chevron-down")
			}, func() string {
				if folded() {
					return fmt.Sprintf(unfold, l.n+1)
				}
				return fmt.Sprintf(fold, l.n+1)
			}, func() { v.toggle(l.n) })
		} else {
			ui.Box().Style(s.Width(theme.MinHitSize), s.Height(theme.MinHitSize), s.NoShrink(true))
		}
		CodeMono(fmt.Sprint(l.n+1)).Style(s.Width(gutter), s.TextAlign(s.End), s.TextColor(k.TextMuted), s.NoShrink(true))
		ui.RichText(func() {
			ui.Spans(func() []ui.Span { return codeViewerSpans(v.lang.Get(), l.text, l.inBlock) })
		}).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(CodeSize)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}

// codeViewerSpans colors one line's syntax tokens.
func codeViewerSpans(lang, line string, inBlock bool) []ui.Span {
	k := core.Tokens()
	toks, _ := internal.Highlight(lang, line, inBlock)
	spans := make([]ui.Span, len(toks))
	for i, t := range toks {
		spans[i] = ui.Span{Text: t.Text, Style: s.Of(s.TextColor(CodeTokenColor(k, t.Kind)), s.Italic(t.Kind == internal.TokComment))}
	}
	return spans
}

// codeViewerScan finds each line's block comment state and fold end.
func codeViewerScan(lines []string, lang string) []codeLine {
	ends := codeViewerFolds(lines, nil)
	out := make([]codeLine, len(lines))
	in := false
	for i, l := range lines {
		out[i] = codeLine{i, l, in, ends[i]}
		_, in = internal.Highlight(lang, l, in)
	}
	return out
}

// codeViewerFolds returns each line's indented block end.
func codeViewerFolds(lines []string, ends []int) []int {
	ends = slices.Grow(ends[:0], len(lines))[:len(lines)]
	indent := func(l string) int {
		if strings.TrimSpace(l) == "" {
			return -1
		}
		return len(l) - len(strings.TrimLeft(l, " \t"))
	}
	type open struct{ line, indent int }
	var stack []open
	last := -1
	for i, l := range lines {
		ends[i] = i
		in := indent(l)
		if in < 0 {
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= in {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			ends[top.line] = last
		}
		stack = append(stack, open{i, in})
		last = i
	}
	for _, o := range stack {
		ends[o.line] = last
	}
	return ends
}
