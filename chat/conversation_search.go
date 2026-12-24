package chat

import (
	"fmt"
	"log/slog"
	"slices"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ConversationSearchHit is one conversation the caller found for the query.
type ConversationSearchHit struct {
	ID, Title string
	// Snippet is matching message text, shown under the title.
	Snippet string
}

// ConversationSearchOptions configure a ConversationSearch.
type ConversationSearchOptions struct {
	// Loading follows the caller's search under way.
	Loading func() bool
	// Error follows and describes a failed search, shown with a retry button.
	Error       func() string
	Placeholder string
	Label       string
	OnRetry     func()
}

// The looks below the search field.
const (
	searchBlank = iota
	searchFailed
	searchWaiting
	searchNone
	searchHits
)

// ConversationSearch shows caller-supplied hits for a query, highlighting matches; onChoose takes the opened hit's ID.
func ConversationSearch[V ui.ListValue[ConversationSearchHit]](query *ui.Signal[string], hits V, onChoose func(id string), opts ConversationSearchOptions) ui.Element {
	name := "mujica: ConversationSearch"
	if opts.Label != "" {
		name = fmt.Sprintf("%s %q", name, opts.Label)
	}
	if query == nil {
		panic("mujica: ConversationSearch needs a query")
	}
	if onChoose == nil {
		panic(name + " requires non-nil onChoose")
	}
	read := core.List[ConversationSearchHit](hits)
	if _, fixed := any(hits).([]ConversationSearchHit); read == nil && !fixed {
		panic(name + " requires non-nil hits")
	}
	id := func(h ConversationSearchHit) string { return h.ID }
	all := ui.NewMemoFunc(func() []ConversationSearchHit {
		list := read()
		core.Unique(list, id, name)
		return list
	}, func(_, _ []ConversationSearchHit) bool { return false })
	loading := func() bool { return opts.Loading != nil && opts.Loading() }
	failed := func() string {
		if opts.Error == nil {
			return ""
		}
		return opts.Error()
	}
	state := func() int {
		n, q := len(all.Get()), query.Get()
		switch {
		case failed() != "":
			return searchFailed
		case loading() && n == 0:
			return searchWaiting
		case n == 0 && q != "":
			return searchNone
		case n > 0:
			return searchHits
		}
		return searchBlank
	}
	choose := func(hit string) {
		slog.Debug("mujica: conversation_search choose", "id", hit)
		onChoose(hit)
	}
	k := core.Tokens()
	d := core.Density()
	col := ui.Column().Style(s.Gap(d.Unit()*2), s.MinHeight(0))
	cursor := ui.NewSignal("")
	var list ui.Element
	return col.Children(func() {
		root, in := input.SearchInput(query, input.SearchInputOptions{Placeholder: opts.Placeholder, Label: opts.Label})
		root.OnChange(func() {
			cursor.Set("")
			slog.Debug("mujica: conversation_search query", "len", len(query.Peek()))
			col.SetChanged()
		})
		in.OnKey(func(e ui.KeyEvent) bool {
			found := all.Peek()
			if e.Mods != 0 || e.Key != ui.KeyDown || len(found) == 0 || !list.Valid() {
				return false
			}
			if !slices.ContainsFunc(found, func(h ConversationSearchHit) bool { return h.ID == cursor.Peek() }) {
				cursor.Set(found[0].ID)
			}
			list.Focus()
			return true
		})
		ui.DynamicOn(state, func(st int) {
			switch st {
			case searchFailed:
				ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.TextColor(k.Danger)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16))
					ui.Text(failed).Style(s.Grow(1)).Role(ui.RoleStatus)
					input.Button(core.Msg("conversation_search.retry"), func() {
						if opts.OnRetry != nil {
							opts.OnRetry()
						}
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("refresh-cw") }})
				})
			case searchWaiting:
				core.Spinner(core.SpinnerOptions{Label: func() string { return core.Msg("conversation_search.searching") }, ShowLabel: true})
			case searchNone:
				ui.Text(core.Msg("conversation_search.no_results")).Style(s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
			case searchHits:
				list = conversationSearchList(cursor, query, all, choose)
				ui.Show(loading, func() {
					core.Spinner(core.SpinnerOptions{Size: 12, Label: func() string { return core.Msg("conversation_search.searching") }})
				})
			}
		})
	})
}

func conversationSearchList(cursor, query *ui.Signal[string], all *ui.Memo[[]ConversationSearchHit], choose func(string)) ui.Element {
	k := core.Tokens()
	d := core.Density()
	// Rows share one height, so the list sizes itself early.
	rowH := d.ControlHeight() + core.FontSize(theme.CaptionSize)*theme.LineHeight + 2
	height := func() float32 { return min(360, float32(len(all.Get()))*rowH+2*d.Unit()+2) }
	id := func(h ConversationSearchHit) string { return h.ID }
	list := ui.List(all, id, func(h ConversationSearchHit, _ ui.ListRow) {
		row := ui.Column().Style(s.Height(rowH), s.Padding(d.Unit(), d.Unit()*2), s.Gap(2), s.Justify(s.Center), s.Overflow(s.Clip))
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if cursor.Peek() == h.ID {
				p.FillPath(internal.Diamond(r.X+3, r.Y+r.H/2, 6), k.AccentText)
			}
		})
		ui.Effect(func() {
			cursor.Get()
			row.Repaint()
		})
		row.OnClick(func() { choose(h.ID) })
		row.Children(func() {
			ui.RichText(func() {
				ui.Spans(func() []ui.Span { return conversationSearchSpans(h.Title, query.Get(), k) })
			}).Style(s.SingleLine(true))
			if h.Snippet != "" {
				ui.RichText(func() {
					ui.Spans(func() []ui.Span { return conversationSearchSpans(h.Snippet, query.Get(), k) })
				}).Style(s.SingleLine(true), s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
			}
		})
	})
	list.Select(cursor).RowLabel(func(h ConversationSearchHit) string { return h.Title }).SelectionColor(k.Selection)
	list.OnActivate(func(h ConversationSearchHit) { choose(h.ID) })
	list.Style(s.Height(height), s.Padding(d.Unit()), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.ControlRadius)).Label(core.Msg("conversation_search.results"))
	return list.Element
}

// conversationSearchSpans marks each case-insensitive match of q in text.
func conversationSearchSpans(text, q string, k theme.Tokens) []ui.Span {
	r := []rune(text)
	var spans []ui.Span
	at := 0
	for _, m := range conversationSearchMatches(text, q) {
		if m[0] > at {
			spans = append(spans, ui.Span{Text: string(r[at:m[0]])})
		}
		spans = append(spans, ui.Span{Text: string(r[m[0]:m[1]]), Style: s.Of(s.FontWeight(700), s.Background(k.Selection), s.Underline(true))})
		at = m[1]
	}
	if at < len(r) || len(spans) == 0 {
		spans = append(spans, ui.Span{Text: string(r[at:])})
	}
	return spans
}

// conversationSearchMatches returns rune ranges where q matches, ignoring case.
func conversationSearchMatches(text, q string) [][2]int {
	t, p := []rune(text), []rune(q)
	if len(p) == 0 {
		return nil
	}
	var out [][2]int
	for i := 0; i+len(p) <= len(t); {
		ok := true
		for j := range p {
			if unicode.ToLower(t[i+j]) != unicode.ToLower(p[j]) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, [2]int{i, i + len(p)})
			i += len(p)
			continue
		}
		i++
	}
	return out
}
