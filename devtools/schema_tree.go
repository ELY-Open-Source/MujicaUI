package devtools

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SchemaKind classifies nodes; zero means SchemaDatabase.
type SchemaKind int

const (
	SchemaDatabase SchemaKind = iota
	SchemaTable
	SchemaView
	SchemaColumn
	SchemaIndex
)

// SchemaNode describes an object; Detail holds type or index columns.
type SchemaNode struct {
	Name     string
	Kind     SchemaKind
	Detail   string
	Children []SchemaNode
}

// SchemaTreeState is a SchemaTree's open nodes and choice.
type SchemaTreeState struct {
	open     *ui.Set[string]
	selected string
}

// Selected returns the chosen path and whether it exists.
func (st SchemaTreeState) Selected() (string, bool) { return st.selected, st.selected != "" }

// SchemaTreeOptions configure a SchemaTree.
type SchemaTreeOptions struct {
	// Height of the tree; zero means 360.
	Height float32
}

type schemaData struct {
	nodes map[string]SchemaNode
	kids  map[string][]string
	roots []string
}

type schemaRow struct {
	name, detail string
	kind         SchemaKind
}

// schemaStep is a quarter of the hit area, the unit of the rows' spacing.
const schemaStep = float32(theme.MinHitSize) / 4

type schemaChoice struct {
	open        *ui.Set[string]
	path        string
	gone, empty bool
}

// SchemaTree shows database objects in a virtualized keyboard tree; choosing fires OnChange.
func SchemaTree[V ui.ListValue[SchemaNode]](state *ui.Signal[SchemaTreeState], roots V, opts SchemaTreeOptions) ui.Element {
	if state == nil || opts.Height < 0 {
		panic("mujica: SchemaTree needs a state and Height >= 0")
	}
	read := core.List[SchemaNode](roots)
	if read == nil {
		panic("mujica: SchemaTree requires non-nil roots")
	}
	h := opts.Height
	if h == 0 {
		h = 360
	}
	if st := state.Peek(); st.open == nil {
		st.open = ui.NewSet[string]()
		state.OwnedWrite().Set(st)
	}
	// The set the tree opens by: the state's own.
	opened := ui.NewSignal(state.Peek().open)
	all := ui.NewMemoFunc(func() schemaData { return schemaIndex(read()) }, nil)
	chosen := ui.NewSignal(state.Peek().selected)
	// A choice whose node left the schema is dropped.
	ui.Watch(func() schemaChoice {
		st, data := state.Get(), all.Get()
		_, ok := data.nodes[st.selected]
		return schemaChoice{st.open, st.selected, !ok && st.selected != "", len(data.roots) == 0}
	}, func(now, _ schemaChoice) {
		st := state.Peek()
		if st.open == nil { // the app reset the state
			st.open = ui.NewSet[string]()
		}
		if now.gone {
			st.selected, now.path = "", ""
		}
		state.Set(st)
		opened.Set(st.open)
		if now.empty {
			st.open.Clear()
		}
		chosen.Set(now.path)
	})
	k := core.Tokens()
	d := core.Density()
	panel := code.CodePanel().Style(s.Height(h)).Label(core.Msg("schema_tree.label"))
	label := func(p string) string {
		n := all.Get().nodes[p]
		return fmt.Sprintf("%s %s %s", schemaWord(n.Kind), n.Name, n.Detail)
	}
	return panel.Children(func() {
		ui.Show(func() bool { return len(all.Get().roots) == 0 }, func() {
			code.CodeCaption(core.Msg("schema_tree.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			ui.DynamicOn(opened.Get, func(open *ui.Set[string]) {
				tree := ui.Tree(func() []string { return all.Get().roots }, func(p string) string { return p },
					func(p string) []string { return all.Get().kids[p] }, func(p string, _ ui.TreeRow) {
						schemaLine(p, all, chosen, label)
					}).Prefix(schemaArrow).Expanded(open).Select(chosen).RowLabel(func(p string) string { return all.Get().nodes[p].Name })
				tree.SelectionColor(k.Selection).RowStyle(s.Padding(schemaStep, schemaStep*2))
				e := tree.Style(s.Grow(1), s.MinHeight(0), s.Radius(theme.ControlRadius)).Element
				e.OnChange(func() {
					st := state.Peek()
					if p := chosen.Peek(); p != st.selected {
						st.selected = p
						state.Set(st)
						slog.Debug("mujica: schema_tree select", "path", p)
						panel.SetChanged()
					}
				})
			})
		})
	})
}

// schemaArrow indents a row and keeps the arrow's hit area at theme.MinHitSize.
func schemaArrow(r ui.TreeRow) {
	ui.Box().Style(s.Width(float32(r.Depth())*schemaStep*5), s.NoShrink(true))
	arrow := r.Arrow().Style(s.Width(theme.MinHitSize), s.Height(theme.MinHitSize), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	ui.Box().Style(s.Width(schemaStep), s.NoShrink(true))
	if !r.HasChildren() {
		return
	}
	arrow.Children(func() {
		ui.DynamicOn(r.Expanded, func(open bool) {
			name := "chevron-right"
			if open {
				name = "chevron-down"
			}
			ui.Icon(icons.Must(name)).Style(s.Size(24, 24), s.TextColor(core.Tokens().TextMuted))
		})
	})
}

// schemaLine is the content of one row.
func schemaLine(p string, all *ui.Memo[schemaData], chosen *ui.Signal[string], label func(string) string) {
	k := core.Tokens()
	d := core.Density()
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(d.ControlHeight()-2*d.Unit()), s.Gap(d.Unit()*2), s.Align(s.Center)).
		Label(func() string { return label(p) }).Children(func() {
		code.CodeSelectMark(func() bool { return chosen.Get() == p })
		ui.DynamicOn(func() schemaRow {
			n := all.Get().nodes[p]
			return schemaRow{n.Name, n.Detail, n.Kind}
		}, func(n schemaRow) {
			letter, col := schemaBadge(k, n.kind)
			code.CodeBadge(letter, col)
			ui.Text(n.name).Style(s.SingleLine(true), s.NoShrink(true))
			if n.detail != "" {
				code.CodeMono(n.detail).Style(s.TextColor(k.TextMuted), s.MinWidth(0))
			}
		})
	})
}

// schemaIndex maps paths to nodes.
func schemaIndex(roots []SchemaNode) schemaData {
	d := schemaData{nodes: map[string]SchemaNode{}, kids: map[string][]string{}}
	var walk func(list []SchemaNode, parent string) []string
	walk = func(list []SchemaNode, parent string) []string {
		var paths []string
		for _, n := range list {
			if n.Name == "" || n.Kind < SchemaDatabase || n.Kind > SchemaIndex {
				panic(fmt.Sprintf("mujica: SchemaTree node %q needs a Name and a known Kind", n.Name))
			}
			p := n.Name
			if parent != "" {
				p = parent + "/" + n.Name
			}
			if _, dup := d.nodes[p]; dup {
				panic("mujica: SchemaTree has two nodes at " + p)
			}
			d.nodes[p] = n
			paths = append(paths, p)
			if len(n.Children) > 0 {
				d.kids[p] = walk(n.Children, p)
			}
		}
		return paths
	}
	d.roots = walk(roots, "")
	return d
}

func schemaBadge(k theme.Tokens, kind SchemaKind) (string, s.Color) {
	switch kind {
	case SchemaDatabase:
		return "D", k.AccentText
	case SchemaTable:
		return "T", k.Info
	case SchemaView:
		return "V", k.Success
	case SchemaIndex:
		return "I", k.Warning
	}
	return "C", k.TextMuted
}

func schemaWord(kind SchemaKind) string {
	return core.Msg([...]string{"schema_tree.database", "schema_tree.table", "schema_tree.view", "schema_tree.column", "schema_tree.index"}[kind])
}
