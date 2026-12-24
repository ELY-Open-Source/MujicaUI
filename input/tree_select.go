package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TreeSelectNode is one node of a TreeSelect. IDs must be unique in the tree.
type TreeSelectNode struct {
	ID, Label string
	Children  []TreeSelectNode
	Disabled  bool
}

// TreeSelectRule says how checking a parent affects its children in multiple mode.
type TreeSelectRule int

const (
	// TreeSelectCascade checks a parent's enabled leaves with it; the value holds leaf IDs.
	TreeSelectCascade TreeSelectRule = iota
	// TreeSelectIndependent checks each node on its own; the value holds any IDs.
	TreeSelectIndependent
)

// TreeSelectOptions configure a TreeSelect; all are read once.
type TreeSelectOptions struct {
	Multiple bool
	Rule     TreeSelectRule
	// Placeholder shows while nothing is chosen; empty uses "Select…".
	Placeholder string
	// MaxTags is how many chosen nodes show as tags before "+N"; zero is 3.
	MaxTags int
	// Label names the field for assistive technology.
	Label string
}

// treeSelect is the state of one TreeSelect; expanded outlives the popup.
type treeSelect struct {
	root     ui.Element
	selected *ui.Signal[[]string]
	open     *ui.Signal[bool]
	nodes    func() []TreeSelectNode
	byID     *ui.Memo[map[string]*TreeSelectNode]
	expanded *ui.Set[string]
	opts     TreeSelectOptions
}

// TreeSelect chooses one node, or several with Multiple, from a searchable tree in a popup.
func TreeSelect[V ui.ListValue[TreeSelectNode]](selected *ui.Signal[[]string], nodes V, opts TreeSelectOptions) ui.Element {
	title := titled("TreeSelect", opts.Label)
	if selected == nil {
		panic(title + " requires non-nil value signal")
	}
	t := &treeSelect{selected: selected, open: ui.NewSignal(false), nodes: core.List[TreeSelectNode](nodes), expanded: ui.NewSet[string](), opts: opts}
	if t.nodes == nil {
		panic("mujica: " + labeled("TreeSelect", opts.Label) + " requires non-nil nodes")
	}
	t.byID = ui.NewMemoFunc(func() map[string]*TreeSelectNode {
		var all []*TreeSelectNode
		treeSelectWalk(t.nodes(), func(n *TreeSelectNode) { all = append(all, n) })
		core.Unique(all, func(n *TreeSelectNode) string { return n.ID }, title)
		of := make(map[string]*TreeSelectNode, len(all))
		for _, n := range all {
			of[n.ID] = n
		}
		return of
	}, nil)
	ui.Effect(func() {
		t.byID.Get()
		if !opts.Multiple && len(selected.Get()) > 1 {
			panic("mujica: single TreeSelect holds more than one ID")
		}
	})
	placeholder := cmp.Or(opts.Placeholder, core.Msg("select.placeholder"))
	t.root = ui.ButtonBase().Role(ui.RolePopUpButton).OnClick(func() { t.open.Set(!t.open.Peek()) })
	if opts.Label != "" {
		t.root.Label(opts.Label)
	}
	t.root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyDown || k.Mods != 0 || t.open.Peek() {
			return false
		}
		t.open.Set(true)
		return true
	})
	SelectField(t.root, t.open.Get, func() {
		if opts.Multiple {
			MultiSelectTags(selected, func() []SelectOption[string] {
				chosen := selected.Get()
				options := make([]SelectOption[string], len(chosen))
				for i, id := range chosen {
					options[i] = SelectOption[string]{Value: id, Label: t.label(id)}
				}
				return options
			}, MultiSelectOptions{Placeholder: opts.Placeholder, MaxTags: opts.MaxTags}).OnChange(t.report)
			return
		}
		none := func() bool { return len(selected.Get()) == 0 }
		ui.Text(func() string {
			if none() {
				return placeholder
			}
			return t.label(selected.Get()[0])
		}).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.When(none, s.TextColor(s.Palette.TextMuted)))
	})
	size := t.root.Size()
	core.CloseBlocked(t.root, t.open, nil, func() {
		ui.PopoverBase(t.root, t.open, func(panel ui.Element) {
			name := cmp.Or(opts.Label, placeholder)
			SelectPanel(panel, name).Style(s.MinWidth(func() float32 { return max(size.Get().Width, 260) }))
			ui.Column().Style(s.Gap(4), s.Align(s.Stretch)).Children(func() { t.popup(name) })
		}, ui.Placement{Offset: 4})
	})
	return t.root
}

// label is the label of node id, or "" for one gone.
func (t *treeSelect) label(id string) string {
	if n := t.byID.Get()[id]; n != nil {
		return n.Label
	}
	return ""
}

func (t *treeSelect) report() {
	slog.Debug("mujica: tree select changed", "label", t.opts.Label, "selected", t.selected.Peek())
	t.root.SetChanged()
}

// choose takes a click, Enter or Space on node id.
func (t *treeSelect) choose(id string) {
	n := t.byID.Peek()[id]
	if n == nil || n.Disabled {
		return
	}
	was, now := t.selected.Peek(), []string{id}
	if t.opts.Multiple {
		now = treeSelectToggle(n, was, treeSelectCheck(n, was, t.opts) != internal.Checked, t.opts)
	} else {
		t.open.Set(false)
	}
	if !slices.Equal(was, now) {
		t.selected.Set(now)
		t.report()
	}
}

// treeSelectShown is the tree that shows: all of it, or the matches of a search and their ancestors.
type treeSelectShown struct {
	searching bool
	roots     []string
	// kids holds every branch, a match without matching children too.
	kids map[string][]string
}

func treeSelectFilter(nodes []TreeSelectNode, query string) treeSelectShown {
	q := strings.ToLower(strings.TrimSpace(query))
	shown := treeSelectShown{searching: q != "", kids: map[string][]string{}}
	var visit func(ns []TreeSelectNode) []string
	visit = func(ns []TreeSelectNode) []string {
		ids := []string{}
		for i := range ns {
			n := &ns[i]
			below := visit(n.Children)
			if !strings.Contains(strings.ToLower(n.Label), q) && len(below) == 0 {
				continue
			}
			ids = append(ids, n.ID)
			if len(n.Children) > 0 {
				shown.kids[n.ID] = below
			}
		}
		return ids
	}
	shown.roots = visit(nodes)
	return shown
}

// popup is made anew on each opening, and its query with it.
func (t *treeSelect) popup(name string) {
	// at is the row the keys are on, checked the rows told as chosen, found the open branches of a search.
	query, at, checked, found := ui.NewSignal(""), ui.NewSignal(""), ui.NewSet[string](), ui.NewSet[string]()
	shown := ui.NewMemoFunc(func() treeSelectShown { return treeSelectFilter(t.nodes(), query.Get()) }, nil)
	var enter func()
	SelectSearch(query, core.Msg("tree_select.search")).OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyDown || k.Mods != 0 || len(shown.Peek().roots) == 0 {
			return false
		}
		enter()
		return true
	})
	ui.Show(func() bool { return len(shown.Get().roots) == 0 }, func() { SelectNote(core.Msg("tree_select.no_results")) }, func() {
		var tree ui.Element
		list := ui.TreeBase(func() []string { return shown.Get().roots }, func(id string) string { return id },
			func(id string) []string { return shown.Get().kids[id] },
			func(id string, r ui.TreeRow) {
				t.row(id, r, func() bool { return r.Focused() && tree.FocusVisible() })
			})
		list.Select(at).SelectMany(checked).SelectionColor(s.Transparent)
		list.Style(s.MaxHeight(300), s.Padding(4)).Label(name)
		tree = list.Element.FocusRing(false).Multiselectable(t.opts.Multiple).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
				return false
			}
			t.choose(at.Peek())
			return true
		})
		// MyGo's keys and clicks choose rows of their own, which this takes back.
		ui.WatchFunc(func() []string {
			checked.Keys()
			return t.checked()
		}, func(ids, _ []string) { checked.Replace(ids...) }, nil)
		// A search opens every branch and leaves the user's own as they were.
		ui.WatchFunc(shown.Get, func(now, _ treeSelectShown) {
			if !now.searching {
				list.Expanded(t.expanded)
				return
			}
			branches := make([]string, 0, len(now.kids))
			for id := range now.kids {
				branches = append(branches, id)
			}
			found.Replace(branches...)
			list.Expanded(found)
		}, nil)
		enter = func() {
			open := t.expanded
			if shown.Peek().searching {
				open = found
			}
			if i, id := t.first(shown.Peek(), open); id != "" {
				at.Set(id)
				list.ScrollTo(i, 0)
			}
			tree.Focus()
		}
	})
}

// checked lists the nodes that show as chosen, parents by the rule.
func (t *treeSelect) checked() []string {
	var ids []string
	for id, n := range t.byID.Get() {
		if treeSelectCheck(n, t.selected.Get(), t.opts) == internal.Checked {
			ids = append(ids, id)
		}
	}
	return ids
}

// first finds the first enabled row that shows, and its place.
func (t *treeSelect) first(shown treeSelectShown, open *ui.Set[string]) (int, string) {
	i, of := -1, t.byID.Peek()
	var visit func(ids []string) string
	visit = func(ids []string) string {
		for _, id := range ids {
			if i++; !of[id].Disabled {
				return id
			}
			if open.PeekHas(id) {
				if in := visit(shown.kids[id]); in != "" {
					return in
				}
			}
		}
		return ""
	}
	return i, visit(shown.roots)
}

// row fills the row of node id: its arrow and its label, with a check box in multiple mode.
func (t *treeSelect) row(id string, r ui.TreeRow, focused func() bool) {
	k, d := core.Tokens(), core.Density()
	expand, collapse, partly := core.Msg("tree_select.expand"), core.Msg("tree_select.collapse"), core.Msg("tree_select.mixed")
	label, off := func() string { return t.label(id) }, func() bool { n := t.byID.Get()[id]; return n != nil && n.Disabled }
	state := ui.NewMemo(func() internal.CheckState {
		if n := t.byID.Get()[id]; n != nil {
			return treeSelectCheck(n, t.selected.Get(), t.opts)
		}
		return internal.Unchecked
	})
	chosen, mixed := func() bool { return state.Get() == internal.Checked }, func() bool { return state.Get() == internal.Mixed }
	r.Element().Label(label).AccessDisabled(off).OnClick(func() { t.choose(id) }).Description(func() string {
		if mixed() {
			return partly
		}
		return ""
	})
	ui.Row().Style(s.Gap(2), s.Padding(0, 0, 0, float32(r.Depth())*18)).Children(func() {
		arrow := r.Arrow().Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.NoShrink(true), s.Radius(theme.ControlRadius))
		if r.HasChildren() {
			arrow.Role(ui.RoleButton).Label(func() string {
				if r.Expanded() {
					return fmt.Sprintf(collapse, label())
				}
				return fmt.Sprintf(expand, label())
			}).Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(k.SurfaceHover)))
			mark := ui.NewMemo(func() string {
				if r.Expanded() {
					return "chevron-down"
				}
				return "chevron-right"
			})
			arrow.Draw(func(p *ui.Painter, rc ui.Rect) {
				in := (rc.W - 16) / 2
				internal.Mark(p, ui.Rect{X: rc.X + in, Y: rc.Y + in, W: 16, H: 16}, mark.Peek(), k.TextMuted)
			})
			ui.Effect(func() {
				mark.Get()
				arrow.Repaint()
			})
		}
		b := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Grow(1),
			s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer), s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)))
		b.Disabled(off).DrawOver(func(p *ui.Painter, rc ui.Rect) {
			if ui.Untrack(focused) {
				p.FocusRing(rc, theme.ControlRadius)
			}
		})
		ui.Effect(func() {
			focused()
			b.Repaint()
		})
		if !t.opts.Multiple {
			b.Style(s.When(chosen, s.Background(k.Selection), s.TextColor(k.AccentText), s.Hover(s.Background(k.Selection)))).Children(func() {
				ui.Text(label).Style(s.SingleLine(true), s.Grow(1))
				SelectCheck(chosen)
			})
			return
		}
		b.Children(func() {
			box := ui.Box().Style(s.Size(16, 16), s.NoShrink(true)).Draw(func(p *ui.Painter, rc ui.Rect) { internal.CheckBox(p, rc, state.Peek(), k, false) })
			ui.Effect(func() {
				state.Get()
				box.Repaint()
			})
			ui.Text(label).Style(s.SingleLine(true))
		})
	})
}

func treeSelectWalk(nodes []TreeSelectNode, fn func(n *TreeSelectNode)) {
	for i := range nodes {
		fn(&nodes[i])
		treeSelectWalk(nodes[i].Children, fn)
	}
}

// treeSelectLeaves lists the enabled leaves below n.
func treeSelectLeaves(n *TreeSelectNode) []string {
	var ids []string
	treeSelectWalk(n.Children, func(x *TreeSelectNode) {
		if len(x.Children) == 0 && !x.Disabled {
			ids = append(ids, x.ID)
		}
	})
	return ids
}

// treeSelectCheck returns a node's check state: its own in single mode, else by the rule.
func treeSelectCheck(n *TreeSelectNode, selected []string, opts TreeSelectOptions) internal.CheckState {
	if !opts.Multiple || opts.Rule == TreeSelectIndependent || len(n.Children) == 0 {
		if slices.Contains(selected, n.ID) {
			return internal.Checked
		}
		return internal.Unchecked
	}
	leaves, on := treeSelectLeaves(n), 0
	for _, id := range leaves {
		if slices.Contains(selected, id) {
			on++
		}
	}
	switch on {
	case 0:
		return internal.Unchecked
	case len(leaves):
		return internal.Checked
	}
	return internal.Mixed
}

// treeSelectToggle checks or unchecks n by the rule.
func treeSelectToggle(n *TreeSelectNode, selected []string, on bool, opts TreeSelectOptions) []string {
	ids := []string{n.ID}
	if opts.Rule == TreeSelectCascade && len(n.Children) > 0 {
		ids = treeSelectLeaves(n)
	}
	for _, id := range ids {
		selected = MultiSelectSet(selected, id, false)
		if on {
			selected = append(selected, id)
		}
	}
	return selected
}
