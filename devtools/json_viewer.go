package devtools

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// JsonViewerState is a JsonViewer's open nodes, search and choice.
type JsonViewerState struct {
	// Query finds keys and values; matches open their ancestors.
	Query string
	// Current is the chosen match.
	Current  int
	open     map[string]bool
	src      string
	searched string
	sel      int
}

// JsonViewerOptions configure a JsonViewer.
type JsonViewerOptions struct {
	// Height of the tree; zero means 360.
	Height float32
	// Expanded opens every node at first.
	Expanded bool
	// OnCopy hears the path written to the clipboard.
	OnCopy func(path string)
}

type jsonViewerDoc struct {
	src  string
	tree jsonTree
	err  error
}

// jsonViewerItem is a visible node and its place in the document.
type jsonViewerItem struct {
	at   int
	node jsonNode
}

// JsonViewer shows searchable JSON trees with folding and path copying.
func JsonViewer[V ui.StringValue](data V, state *ui.Signal[JsonViewerState], opts JsonViewerOptions) ui.Element {
	if state == nil || opts.Height < 0 {
		panic("mujica: JsonViewer needs a state and Height >= 0")
	}
	if core.IsNil(data) {
		panic("mujica: JsonViewer requires non-nil data")
	}
	h := opts.Height
	if h == 0 {
		h = 360
	}
	read := core.Str(data)
	doc := ui.NewMemoFunc(func() jsonViewerDoc {
		d := jsonViewerDoc{src: read()}
		d.tree, d.err = parseJSONTree(d.src)
		return d
	}, nil)
	cur := ui.NewMemoFunc(func() JsonViewerState { return jsonViewerSync(state.Get(), doc.Get(), opts.Expanded) }, nil)
	// A new search stays applied after the query goes.
	ui.Watch(func() string { return cur.Get().searched }, func(string, string) { state.Set(cur.Peek()) })
	u := core.Density().Unit()
	root := code.CodePanel().Style(s.Height(h))
	// store keeps a user's edit.
	store := func(change func(*JsonViewerState)) {
		v := cur.Peek()
		v.open = maps.Clone(v.open)
		change(&v)
		state.Set(jsonViewerSync(v, doc.Peek(), opts.Expanded))
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Show(func() bool { return doc.Get().err != nil }, func() {
			ui.Row().Style(s.Padding(u*3), s.Gap(u*2), s.TextColor(core.Tokens().Danger)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16))
				ui.Text(func() string { return fmt.Sprintf(core.Msg("json_viewer.invalid"), doc.Get().err) })
			})
		}, func() { jsonViewerBody(doc, cur, store, opts.OnCopy) })
	})
}

// jsonViewerBody shows the search bar and the tree of a valid document.
func jsonViewerBody(doc *ui.Memo[jsonViewerDoc], cur *ui.Memo[JsonViewerState], store func(func(*JsonViewerState)), onCopy func(string)) {
	matches := ui.NewMemoFunc(func() []int { return jsonViewerSearch(doc.Get().tree, cur.Get().Query) }, slices.Equal[[]int])
	path := func() string {
		sel, nodes := cur.Get().sel, doc.Get().tree.nodes
		if sel >= 0 && sel < len(nodes) {
			return nodes[sel].path
		}
		return ""
	}
	c := ui.Current()
	code.CodeHeader(func() {
		query := devtoolsMirror(func() string { return cur.Get().Query })
		current := devtoolsMirror(func() int { return cur.Get().Current })
		bar, _ := input.SearchInput(query, input.SearchInputOptions{Find: true, Current: current,
			Matches: func() int { return len(matches.Get()) },
			OnMove: func() {
				if m, i := matches.Peek(), current.Peek(); i >= 0 && i < len(m) {
					store(func(v *JsonViewerState) { v.Current, v.sel = i, m[i] })
				}
			}})
		bar.OnChange(func() { store(func(v *JsonViewerState) { v.Query = query.Peek() }) })
		code.CodeMono(path).Style(s.Grow(1), s.MinWidth(0))
		input.Button(core.Msg("json_viewer.copy"), func() {
			if p := ui.Untrack(path); p != "" {
				c.WriteClipboard(p)
				slog.Debug("mujica: json_viewer copy path", "path", p)
				if onCopy != nil {
					onCopy(p)
				}
			}
		}, input.ButtonOptions{
			Variant: func() input.ButtonVariant { return input.Ghost },
			Icon:    func() *ui.SVG { return icons.Must("copy") },
		}).Disabled(func() bool { return path() == "" })
	})
	rows := ui.NewMemoFunc(func() []jsonViewerItem { return jsonViewerRows(doc.Get().tree, cur.Get().open) }, slices.Equal[[]jsonViewerItem])
	chosen := devtoolsMirror(func() int { return cur.Get().sel })
	toggle := func(n jsonNode) {
		store(func(v *JsonViewerState) { v.open[n.path] = !v.open[n.path] })
	}
	list := code.CodeRows(rows.Get, func(it jsonViewerItem) int { return it.at }, chosen, func(it jsonViewerItem) {
		jsonViewerRow(it.node, cur, toggle)
	})
	list.RowLabel(func(it jsonViewerItem) string { return it.node.label() })
	list.OnChange(func() { store(func(v *JsonViewerState) { v.sel = chosen.Peek() }) })
	list.OnActivate(func(it jsonViewerItem) {
		if it.node.container() {
			toggle(it.node)
		}
	})
	list.OnKey(func(ev ui.KeyEvent) bool {
		sel, nodes := cur.Peek().sel, doc.Peek().tree.nodes
		if ev.Mods != 0 || ev.Key != ui.KeyRight && ev.Key != ui.KeyLeft || sel < 0 || sel >= len(nodes) {
			return false
		}
		n := nodes[sel]
		if !n.container() || cur.Peek().open[n.path] == (ev.Key == ui.KeyRight) {
			return false
		}
		toggle(n)
		return true
	})
	ui.Watch(func() int { return cur.Get().sel }, func(sel, _ int) {
		if at := slices.IndexFunc(rows.Peek(), func(it jsonViewerItem) bool { return it.at == sel }); at >= 0 {
			list.Reveal(at, 0, core.Density().ControlHeight())
		}
	})
}

// jsonViewerSync opens a new document and applies a new search.
func jsonViewerSync(v JsonViewerState, d jsonViewerDoc, expanded bool) JsonViewerState {
	if v.open == nil || v.src != d.src {
		v.src, v.open, v.searched = d.src, map[string]bool{"$": true}, "\x00"
		if expanded {
			for _, n := range d.tree.nodes {
				v.open[n.path] = true
			}
		}
	}
	if d.err != nil || v.searched == v.Query {
		return v
	}
	v.searched, v.open = v.Query, maps.Clone(v.open)
	matches := jsonViewerSearch(d.tree, v.Query)
	for _, i := range matches {
		for p := d.tree.nodes[i].parent; p >= 0; p = d.tree.nodes[p].parent {
			v.open[d.tree.nodes[p].path] = true
		}
	}
	v.Current = max(0, min(v.Current, len(matches)-1))
	if len(matches) > 0 {
		v.sel = matches[v.Current]
	}
	return v
}

// jsonViewerSearch finds the nodes a query matches.
func jsonViewerSearch(t jsonTree, query string) []int {
	q := strings.ToLower(query)
	if q == "" {
		return nil
	}
	var out []int
	for i, n := range t.nodes {
		if strings.Contains(strings.ToLower(n.key), q) || strings.Contains(strings.ToLower(n.value), q) {
			out = append(out, i)
		}
	}
	return out
}

// jsonViewerRows lists the visible nodes.
func jsonViewerRows(t jsonTree, open map[string]bool) []jsonViewerItem {
	var out []jsonViewerItem
	for i := 0; i < len(t.nodes); {
		n := t.nodes[i]
		out = append(out, jsonViewerItem{i, n})
		if n.container() && !open[n.path] {
			i = n.end
			continue
		}
		i++
	}
	return out
}

// jsonViewerRow shows disclosure, key and value.
func jsonViewerRow(n jsonNode, cur *ui.Memo[JsonViewerState], toggle func(jsonNode)) {
	k := core.Tokens()
	open := func() bool { return cur.Get().open[n.path] }
	ui.Box().Style(s.Width(float32(n.depth)*16), s.NoShrink(true))
	mark := ui.Box().Style(s.Width(theme.MinHitSize), s.Height(theme.MinHitSize), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	if n.container() {
		mark.Role(ui.RoleDisclosure).Label(n.path).Style(s.Cursor(s.CursorPointer)).OnClick(func() { toggle(n) })
		mark.Children(func() {
			ui.DynamicOn(open, func(on bool) {
				name := "chevron-right"
				if on {
					name = "chevron-down"
				}
				ui.Icon(icons.Must(name)).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
			})
		})
	}
	ui.RichText(func() {
		ui.Spans(func() []ui.Span { return jsonViewerSpans(n, cur.Get().Query, open()) })
	}).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
}

// jsonViewerSpans colors a row's key and value and marks the query.
func jsonViewerSpans(n jsonNode, query string, open bool) []ui.Span {
	k := core.Tokens()
	muted := s.TextColor(k.TextMuted)
	var spans []ui.Span
	if n.key != "" {
		for _, sp := range code.CodeMatchSpans(n.key, query) {
			sp.Style = s.Of(sp.Style, s.TextColor(k.AccentText), s.FontWeight(600))
			spans = append(spans, sp)
		}
		spans = append(spans, ui.Span{Text: ": ", Style: muted})
	}
	switch {
	case n.container() && open:
		spans = append(spans, ui.Span{Text: n.value[:1], Style: muted})
	case n.container():
		spans = append(spans, ui.Span{Text: fmt.Sprintf(core.Msg("json_viewer.items"), n.value[:1], n.count, n.value[1:]), Style: muted})
	default:
		tok, _ := internal.Highlight("json", n.value, false)
		col := k.Text
		if len(tok) > 0 {
			col = code.CodeTokenColor(k, tok[0].Kind)
		}
		for _, sp := range code.CodeMatchSpans(n.value, query) {
			sp.Style = s.Of(sp.Style, s.TextColor(col))
			spans = append(spans, sp)
		}
	}
	return spans
}
