package code

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// SymbolKind is what a Symbol declares.
type SymbolKind int

const (
	SymbolFunction SymbolKind = iota
	SymbolMethod
	SymbolType
	SymbolInterface
	SymbolField
	SymbolVariable
	SymbolConstant
	SymbolModule
)

// Symbol is a declaration spanning Line to EndLine, from 1; ID lasts as long as the symbol.
type Symbol struct {
	ID            string
	Name, Detail  string
	Kind          SymbolKind
	Line, EndLine int
	Children      []Symbol
}

// SymbolOutlineOptions configure a SymbolOutline.
type SymbolOutlineOptions struct {
	// CursorLine follows and chooses its symbol when it changes; 0 is off.
	CursorLine func() int
	// OnJump runs with the symbol to jump to.
	OnJump func(Symbol)
}

var symbolBadges = [...]string{"f", "m", "T", "I", "p", "v", "c", "M"}

// symbolTree is the symbols by ID, and which of them the filter shows.
type symbolTree struct {
	all    []Symbol
	at     map[string]Symbol
	parent map[string]string
	roots  []string
	keep   map[string]bool
}

// kept returns the IDs of list that the filter shows.
func (t symbolTree) kept(list []Symbol) []string {
	var out []string
	for _, sym := range list {
		if t.keep == nil || t.keep[sym.ID] {
			out = append(out, sym.ID)
		}
	}
	return out
}

// up returns the symbol around id; a root has none.
func (t symbolTree) up(id string) (string, bool) {
	p, ok := t.parent[id]
	return p, ok
}

// innermost returns the last shown symbol spanning line, depth first.
func (t symbolTree) innermost(line int) (best string, ok bool) {
	for _, sym := range t.all {
		if (t.keep == nil || t.keep[sym.ID]) && sym.Line <= line && line <= max(sym.EndLine, sym.Line) {
			best, ok = sym.ID, true
		}
	}
	return best, ok
}

// above returns the symbols around id.
func (t symbolTree) above(id string) []string {
	var out []string
	for p, ok := t.up(id); ok; p, ok = t.up(p) {
		out = append(out, p)
	}
	return out
}

// filtered returns the symbols that hold a shown one while a filter is on.
func (t symbolTree) filtered() []string {
	var out []string
	for id := range t.keep {
		if p, ok := t.up(id); ok {
			out = append(out, p)
		}
	}
	return out
}

// symbolIndex lists the symbols depth first and marks matches of q with their ancestors.
func symbolIndex(symbols []Symbol, q string) symbolTree {
	t := symbolTree{at: map[string]Symbol{}, parent: map[string]string{}}
	var walk func(list []Symbol)
	walk = func(list []Symbol) {
		for _, sym := range list {
			t.all = append(t.all, sym)
			t.at[sym.ID] = sym
			for _, kid := range sym.Children {
				t.parent[kid.ID] = sym.ID
			}
			walk(sym.Children)
		}
	}
	walk(symbols)
	core.Unique(t.all, func(sym Symbol) string { return sym.ID }, "mujica: SymbolOutline")
	if q != "" {
		t.keep = map[string]bool{}
		for _, sym := range t.all {
			if strings.Contains(strings.ToLower(sym.Name), q) {
				for id, ok := sym.ID, true; ok && !t.keep[id]; id, ok = t.up(id) {
					t.keep[id] = true
				}
			}
		}
	}
	t.roots = t.kept(symbols)
	return t
}

// SymbolOutline shows a filterable symbol tree.
func SymbolOutline[V ui.ListValue[Symbol]](symbols V, query *ui.Signal[string], opts SymbolOutlineOptions) ui.Element {
	read := core.List[Symbol](symbols)
	if read == nil {
		panic("mujica: SymbolOutline requires non-nil symbols")
	}
	if query == nil {
		panic("mujica: SymbolOutline needs a state")
	}
	needle := func() string { return strings.ToLower(strings.TrimSpace(query.Get())) }
	tree := ui.NewMemoFunc(func() symbolTree { return symbolIndex(read(), needle()) }, nil)
	ui.Effect(func() { tree.Get() })
	// The first choice and open symbols are made with the sets, not written to them.
	first := tree.Peek()
	best, found := "", false
	if opts.CursorLine != nil {
		best, found = first.innermost(ui.Untrack(opts.CursorLine))
	}
	unfolded := first.filtered()
	if found {
		unfolded = append(unfolded, first.above(best)...)
	}
	open, chosen := ui.NewSet(unfolded...), ui.NewSignal(best)
	var shown *ui.TreeElement[string, string]
	// reveal scrolls to the row of id.
	reveal := func(id string) {
		row := 0
		var walk func(ids []string) bool
		walk = func(ids []string) bool {
			for _, n := range ids {
				if n == id {
					return true
				}
				row++
				t := tree.Peek()
				if open.PeekHas(n) && walk(t.kept(t.at[n].Children)) {
					return true
				}
			}
			return false
		}
		if shown != nil && walk(tree.Peek().roots) {
			shown.ScrollTo(row, 0)
		}
	}
	// follow opens and chooses the innermost symbol spanning line.
	follow := func(line int) {
		t := tree.Peek()
		best, ok := t.innermost(line)
		if !ok {
			return
		}
		for _, p := range t.above(best) {
			open.Add(p)
		}
		chosen.Set(best)
		reveal(best)
		slog.Debug("mujica: symbol_outline follow", "line", line)
	}
	d := core.Density()
	k := core.Tokens()
	root := CodePanel()
	root.Children(func() {
		CodeHeader(func() {
			search, _ := input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("symbol_outline.filter")})
			search.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
		})
		ui.Show(func() bool { return len(tree.Get().roots) == 0 }, func() {
			CodeCaption(core.Msg("symbol_outline.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			roots := func() []string { return tree.Get().roots }
			children := func(id string) []string {
				t := tree.Get()
				return t.kept(t.at[id].Children)
			}
			shown = ui.Tree(roots, func(id string) string { return id }, children, func(id string, r ui.TreeRow) {
				symbolRow(func() Symbol { return tree.Get().at[id] }, needle, func() bool { return r.Selected() })
			})
			shown.Indent(20).Expanded(open).Select(chosen).RowLabel(func(id string) string { return tree.Peek().at[id].Name })
			shown.SelectionColor(k.Selection).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
			shown.OnActivate(func(id string) {
				sym, ok := tree.Peek().at[id]
				if !ok {
					return
				}
				slog.Debug("mujica: symbol_outline jump", "line", sym.Line)
				if opts.OnJump != nil {
					opts.OnJump(sym)
				}
			})
		})
	})
	// A filter opens every symbol it shows, also one the user closed.
	ui.WatchFunc(func() symbolTree {
		open.Len()
		return tree.Get()
	}, func(now, _ symbolTree) {
		for _, id := range now.filtered() {
			open.Add(id)
		}
	}, func(symbolTree, symbolTree) bool { return false })
	if opts.CursorLine != nil {
		ui.Watch(func() int {
			tree.Get()
			return opts.CursorLine()
		}, func(line, _ int) { follow(line) })
		if found {
			reveal(best)
		}
	}
	return root
}

// symbolRow is a symbol's badge, name with the filter marked, detail and mark.
func symbolRow(get func() Symbol, needle func() string, on func() bool) {
	k := core.Tokens()
	d := core.Density()
	// A tree row pads by 4 above and below.
	ui.Row().Style(s.MinHeight(d.ControlHeight()-8), s.Gap(d.Unit()*2), s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.DynamicOn(func() SymbolKind { return get().Kind }, func(kind SymbolKind) {
			if kind < SymbolFunction || kind > SymbolModule {
				panic("mujica: Symbol kind out of range")
			}
			CodeBadge(symbolBadges[kind], [...]s.Color{k.AccentText, k.AccentText, k.Info, k.Info, k.TextMuted, k.TextMuted, k.Warning, k.Success}[kind])
		})
		ui.RichText(func() {
			ui.Spans(func() []ui.Span { return CodeMatchSpans(get().Name, needle()) })
		}).Style(s.SingleLine(true), s.MinWidth(0))
		ui.Show(func() bool { return get().Detail != "" }, func() {
			CodeCaption(func() string { return get().Detail }).Style(s.MinWidth(0))
		})
		ui.Spacer()
		CodeSelectMark(on)
	})
}
