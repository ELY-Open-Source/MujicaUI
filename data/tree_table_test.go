package data

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ttHarness struct {
	*treeHarness
	size     map[string]int
	sort     *ui.Signal[ui.SortOrder]
	layout   *ui.Signal[ui.TableLayout]
	opts     TreeTableOptions[string]
	compares int
	sorts    int
}

func newTTHarness() *ttHarness {
	h := &ttHarness{
		treeHarness: newTreeHarness(),
		size:        map[string]int{"Vestry": 9, "Belfry": 4, "Stole": 2, "Alb": 5, "Cope": 1, "Organ": 7},
	}
	h.kids = map[string][]string{"Vestry": {"Stole", "Alb", "Cope"}, "Belfry": {}}
	h.status = map[string]DataStatus{"Belfry": DataUnloaded}
	h.roots.Set([]string{"Vestry", "Belfry", "Organ"})
	h.sort, h.layout = tableSignals(nil, nil)
	h.opts = TreeTableOptions[string]{
		Roots:      h.roots.Get,
		Children:   h.treeHarness.opts.Children,
		Label:      func(n string) string { return n },
		ItemStatus: h.treeHarness.opts.ItemStatus,
		Load:       h.treeHarness.opts.Load,
		Open:       h.treeHarness.opts.Open,
		Sort:       h.sort,
		Layout:     h.layout,
		OnSort:     func(ui.SortOrder) { h.sorts++ },
		Columns: []TreeColumn[string]{
			{ID: "name", Title: "Name", Cell: func(n string) { ui.Text(n).Style(s.SingleLine(true)) },
				Compare: func(a, b string) int { h.compares++; return cmp.Compare(a, b) }},
			{ID: "size", Title: "Size", Width: 80, Align: s.End,
				Cell:    func(n string) { ui.Text(strconv.Itoa(h.size[n])) },
				Compare: func(a, b string) int { h.compares++; return cmp.Compare(h.size[a], h.size[b]) }},
		},
	}
	return h
}

func (h *ttHarness) view() {
	ui.Column().Style(s.Padding(10)).Children(func() {
		TreeTable(h.selected, h.opts).Style(s.Size(360, 320)).OnChange(func() { h.changes++ })
	})
}

func (h *ttHarness) order(tt *ui.Tester) string {
	var out []string
	for _, text := range tt.Texts() {
		if _, ok := h.size[text]; ok && (len(out) == 0 || out[len(out)-1] != text) {
			out = append(out, text)
		}
	}
	return fmt.Sprint(out)
}

func TestTreeTableSortsSiblings(t *testing.T) {
	h := newTTHarness()
	tt := showLight(t, 400, 360, h.view)
	h.opts.Open.Add("Vestry")
	tt.Frame()
	if got := h.order(tt); got != "[Vestry Stole Alb Cope Belfry Organ]" {
		t.Fatalf("unsorted %s", got)
	}
	must(t, tt.Click("Alb"))
	must(t, tt.Click("Size"))
	if got := h.order(tt); got != "[Belfry Organ Vestry Cope Stole Alb]" || h.sorts != 1 {
		t.Fatalf("by size %s sorts %d", got, h.sorts)
	}
	if k := h.selected.Peek(); k != "Alb" || h.changes != 1 {
		t.Fatalf("selection moved to %q, changes %d", k, h.changes)
	}
	n := h.compares
	tt.Frame()
	tt.Frame()
	if h.compares != n {
		t.Fatalf("re-sorted without a change: %d", h.compares-n)
	}
	_ = tt.Click("Size")
	if got := h.order(tt); got != "[Vestry Alb Stole Cope Organ Belfry]" {
		t.Fatalf("descending %s", got)
	}
}

func TestTreeTableLazyAndKeys(t *testing.T) {
	h := newTTHarness()
	tt := showLight(t, 400, 360, h.view)
	open := h.opts.Open
	_ = tt.Click("Belfry")
	tt.Key(0, ui.KeyRight)
	if !open.PeekHas("Belfry") || len(h.loads) != 1 || !tt.HasText("Loading") {
		t.Fatalf("open %v loads %d texts %q", open.PeekHas("Belfry"), len(h.loads), tt.Texts())
	}
	h.kids["Belfry"] = []string{"Rope"}
	h.size["Rope"] = 3
	h.set("Belfry", DataReady)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if k := h.selected.Peek(); k != "Rope" {
		t.Fatalf("Right chose %q", k)
	}
	tt.Key(0, ui.KeyLeft)
	if k := h.selected.Peek(); k != "Belfry" || h.changes != 3 {
		t.Fatalf("Left chose %q, changes %d", k, h.changes)
	}
	tt.Key(0, ui.KeyLeft)
	if open.PeekHas("Belfry") || tt.HasText("Rope") {
		t.Fatal("Left did not close")
	}
}

func TestTreeTableArrow(t *testing.T) {
	h := newTTHarness()
	tt := showLight(t, 400, 360, h.view)
	arrow := func() {
		name, _ := tt.Find("Name")
		row, _ := tt.Find("9")
		tt.ClickAt(ui.Point{X: name.X + 18, Y: row.Y + row.H/2})
	}
	arrow()
	if !h.opts.Open.PeekHas("Vestry") {
		t.Fatal("the arrow did not open the item")
	}
	must(t, tt.Click("Alb"))
	arrow()
	if h.opts.Open.PeekHas("Vestry") || h.selected.Peek() != "Vestry" {
		t.Fatalf("closing over the chosen item chose %q", h.selected.Peek())
	}
}

func TestTreeTableOpensAllInside(t *testing.T) {
	h := newTTHarness()
	h.kids["Vestry"], h.kids["Stole"] = []string{"Stole"}, []string{"Alb"}
	tt := showLight(t, 400, 360, h.view)
	must(t, tt.Click("Vestry"))
	tt.Key(treeAllMod(), ui.KeyRight)
	if got := h.order(tt); got != "[Vestry Stole Alb Belfry Organ]" {
		t.Fatalf("all inside: %s", got)
	}
	tt.Key(treeAllMod(), ui.KeyLeft)
	if h.opts.Open.PeekHas("Vestry") || h.opts.Open.PeekHas("Stole") {
		t.Fatal("not all closed")
	}
}

func TestTreeTableLayout(t *testing.T) {
	h := newTTHarness()
	h.layout.Set(ui.TableLayout{Order: []string{"size", "name"}, Widths: map[string]float32{"size": 120}})
	tt := showLight(t, 400, 360, h.view)
	size, _ := tt.Find("Size")
	name, _ := tt.Find("Name")
	if l := h.layout.Peek(); size.X >= name.X || l.Widths["size"] != 120 {
		t.Fatalf("layout lost: size %v name %v %v", size.X, name.X, l)
	}
}

func TestTreeTableBadOptions(t *testing.T) {
	h := newTTHarness()
	h.opts.Columns[1].Cell = nil
	panics(t, "mujica: TreeTable column needs a unique ID and Cell: size", func() { showLight(t, 300, 300, h.view) })
}

func TestTreeTableLargeIsVirtualized(t *testing.T) {
	roots, kids := bigTree()
	open, selected, sort := ui.NewSet[int](), ui.NewSignal(-1), ui.NewSignal(ui.SortOrder{})
	rows := map[int]int{}
	cell := func(n int) {
		rows[n]++
		ui.OnCleanup(func() {
			if rows[n]--; rows[n] == 0 {
				delete(rows, n)
			}
		})
		ui.Text(strconv.Itoa(n))
	}
	tt := show(t, 400, 400, func() {
		TreeTable(selected, TreeTableOptions[int]{Roots: always(roots), Children: kids, Label: strconv.Itoa, Open: open, Sort: sort,
			Columns: []TreeColumn[int]{{ID: "n", Title: "N", Cell: cell, Compare: cmp.Compare[int]}, {ID: "m", Title: "M", Cell: cell}}}).Style(s.Size(320, 360))
	})
	const bound = 26 // see TestTreeLargeIsVirtualized
	if len(rows) == 0 || len(rows) > bound || rows[1] > 0 {
		t.Fatalf("collapsed: %d rows", len(rows))
	}
	for _, r := range roots {
		open.Add(r)
	}
	tt.Frame()
	if len(rows) > bound || rows[1] == 0 {
		t.Fatalf("open: %d rows", len(rows))
	}
	sort.Set(ui.SortOrder{Column: "n", Descending: true})
	tt.Frame()
	var texts []string
	for _, text := range tt.Texts() {
		if _, err := strconv.Atoi(text); err == nil && !slices.Contains(texts, text) {
			texts = append(texts, text)
		}
	}
	if len(rows) > bound || len(texts) < 2 || texts[0] != "99000" || texts[1] != "99999" {
		t.Fatalf("sorted: %d rows, first %q", len(rows), texts)
	}
}

func TestTreeTableSnapshot(t *testing.T) {
	h := newTTHarness()
	h.opts.Open.Add("Vestry")
	h.sort.Set(ui.SortOrder{Column: "name"})
	h.selected.Set("Vestry")
	snapshot(t, "tree_table", 420, 240, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			TreeTable(h.selected, h.opts).Style(s.Size(388, 208))
		})
	})
}

func TestTreeTableSelectionFollowsLargeSort(t *testing.T) {
	kids := make([]int, 3000)
	for i := range kids {
		kids[i] = i + 1
	}
	selected, sort := ui.NewSignal(-1), ui.NewSignal(ui.SortOrder{})
	tt := show(t, 400, 400, func() {
		TreeTable(selected, TreeTableOptions[int]{Roots: always([]int{0}), Label: strconv.Itoa, Open: ui.NewSet(0), Sort: sort,
			Children: func(n int) []int {
				if n == 0 {
					return kids
				}
				return nil
			},
			Columns: []TreeColumn[int]{{ID: "n", Title: "N", Cell: func(n int) { ui.Text("#" + strconv.Itoa(n)) }, Compare: cmp.Compare[int]}},
		}).Style(s.Size(320, 360))
	})
	must(t, tt.Click("#3"))
	sort.Set(ui.SortOrder{Column: "n", Descending: true})
	tt.Frame()
	if k := selected.Peek(); k != 3 {
		t.Fatalf("after sort: selected %d", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := selected.Peek(); k != 2 {
		t.Fatalf("Down after sort chose %d, want the item now below", k)
	}
}

func TestTreeTableColumnMenuKeyboard(t *testing.T) {
	h := newTTHarness()
	tt := showLight(t, 420, 480, h.view)
	tabTo(t, tt, "Columns")
	tt.Key(0, ui.KeyEnter)
	tabTo(t, tt, "Sort Size ascending")
	tt.Key(0, ui.KeyEnter)
	if o := h.sort.Peek(); o != (ui.SortOrder{Column: "size"}) || h.sorts != 1 {
		t.Fatalf("sort %+v sorts %d", o, h.sorts)
	}
	tabTo(t, tt, "Move Name right")
	tt.Key(0, ui.KeyEnter)
	tabTo(t, tt, "Make Name narrower")
	tt.Key(0, ui.KeyEnter)
	if l := h.layout.Peek(); fmt.Sprint(l.Order) != "[size name]" || l.Widths["name"] != 104 {
		t.Fatalf("layout %+v", l)
	}
	tt.Key(0, ui.KeyEscape)
	if got := h.order(tt); got != "[Belfry Organ Vestry]" {
		t.Fatalf("rows not sorted by size: %s", got)
	}
}

func TestTreeTableEmptyClearsSelection(t *testing.T) {
	h := newTTHarness()
	h.opts.Selection = ui.NewSet[string]()
	tt := showLight(t, 400, 360, h.view)
	must(t, tt.Click("Organ"))
	if got := h.opts.Selection.PeekKeys(); h.selected.Peek() != "Organ" || len(got) != 1 {
		t.Fatalf("selected %q %v", h.selected.Peek(), got)
	}
	h.roots.Set(nil)
	tt.Frame()
	if got := h.opts.Selection.PeekKeys(); len(got) != 0 {
		t.Fatalf("empty table still selects %q", got)
	}
}
