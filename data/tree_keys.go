package data

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// treeKeys opens, closes and chooses the items of a TreeTable, as MyGo's OutlineTable, which keeps no column layout.
type treeKeys[K comparable] struct {
	c        *ui.Context
	unit     float32
	rows     *ui.Memo[[]treeEntry[K]]
	selected *ui.Signal[K]
	chosen   *ui.Set[K]
	open     *ui.Set[K]
	children func(K) []K
	onChoice func()
}

func (e treeEntry[K]) key() K { return e.item }

// treeAllMod opens and closes all inside an item, as in MyGo's trees.
func treeAllMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Alt
	}
	return ui.Shift
}

// arrow indents e and shows the arrow that opens and closes it.
func (t *treeKeys[K]) arrow(e treeEntry[K]) {
	ui.Row().Style(s.NoShrink(true)).Children(func() {
		if e.depth > 0 {
			ui.Box().Style(s.Width(s.Length(float32(e.depth) * 4 * t.unit)))
		}
		box := ui.Box().Style(iconSize(16))
		if !e.branch {
			return
		}
		on := func() bool { return t.open.Has(e.item) }
		// Right to left the arrow points left, and turns down the other way.
		icon, turn := "chevron-right", float32(90)
		if t.back() == ui.KeyRight {
			icon, turn = "chevron-left", -90
		}
		box.Role(ui.RoleDisclosure).Expanded(on).TabStop(false).
			OnClick(func() { t.setOpen(e.item, !t.open.PeekHas(e.item), t.c.Modifiers()&treeAllMod() != 0) }).
			Children(func() {
				ui.Icon(icons.Must(icon)).Style(iconSize(16), s.TextColor(core.Tokens().TextMuted), collapsibleMotion, s.When(on, s.Rotate(turn)))
			})
	})
}

// back is the arrow key that closes: Left, or Right in a window read right to left.
func (t *treeKeys[K]) back() ui.Key {
	if ui.Untrack(t.c.Direction) == ui.RightToLeft {
		return ui.KeyRight
	}
	return ui.KeyLeft
}

// setOpen opens or closes item, with all inside it too; closing it over the chosen item chooses it.
func (t *treeKeys[K]) setOpen(item K, open, all bool) {
	if !open {
		rows := t.rows.Peek()
		if at := t.at(rows, t.selected.Peek()); at >= 0 {
			for up := treeParent(rows, at); up >= 0; up = treeParent(rows, up) {
				if rows[up].item == item {
					t.choose(item)
					break
				}
			}
		}
	}
	t.open.Set(item, open)
	if !all {
		return
	}
	var walk func(items []K)
	walk = func(items []K) {
		for _, it := range items {
			if kids := t.children(it); kids != nil {
				t.open.Set(it, open)
				walk(kids)
			}
		}
	}
	ui.Untrack(func() bool { walk(t.children(item)); return true })
}

func (t *treeKeys[K]) at(rows []treeEntry[K], item K) int {
	for i, e := range rows {
		if e.item == item {
			return i
		}
	}
	return -1
}

// treeParent returns the row holding row i, -1 for a root.
func treeParent[K comparable](rows []treeEntry[K], i int) int {
	for j := i - 1; j >= 0; j-- {
		if rows[j].depth < rows[i].depth {
			return j
		}
	}
	return -1
}

func (t *treeKeys[K]) choose(item K) {
	t.selected.Set(item)
	if t.chosen != nil {
		t.chosen.Clear()
		t.chosen.Add(item)
	}
	t.onChoice()
}

// press opens and closes with Right and Left, or goes to the first child and the parent.
func (t *treeKeys[K]) press(e ui.KeyEvent) bool {
	all := e.Mods == treeAllMod()
	if e.Mods != 0 && !all || e.Key != ui.KeyLeft && e.Key != ui.KeyRight {
		return false
	}
	rows := t.rows.Peek()
	i := t.at(rows, t.selected.Peek())
	if i < 0 {
		return false
	}
	row := rows[i]
	open, forth := t.open.PeekHas(row.item), e.Key != t.back()
	switch {
	case forth && row.branch && (!open || all):
		t.setOpen(row.item, true, all)
	case forth:
		if i+1 < len(rows) && rows[i+1].depth > row.depth {
			t.choose(rows[i+1].item)
		}
	case row.branch && open:
		t.setOpen(row.item, false, all)
	default:
		if up := treeParent(rows, i); up >= 0 {
			t.choose(rows[up].item)
		}
	}
	return true
}
