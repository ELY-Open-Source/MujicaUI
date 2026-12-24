package data

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type treeHarness struct {
	roots   *ui.Signal[[]string]
	kids    map[string][]string
	status  map[string]DataStatus
	version *ui.Signal[int]
	loads   []string
	// selected and opts.Open are the caller's.
	selected *ui.Signal[string]
	opts     TreeOptions[string]
	built    map[string]bool
	changes  int
}

func newTreeHarness() *treeHarness {
	h := &treeHarness{
		kids: map[string][]string{
			"Nave":     {"Pulpit", "Pews"},
			"Crypt":    {}, // loaded lazily
			"Pulpit":   nil,
			"Pews":     nil,
			"Sacristy": nil,
		},
		status:   map[string]DataStatus{"Crypt": DataUnloaded},
		roots:    ui.NewSignalFunc([]string{"Nave", "Crypt", "Sacristy"}, slices.Equal[[]string]),
		version:  ui.NewSignal(0),
		selected: ui.NewSignal(""),
		built:    map[string]bool{},
	}
	h.opts = TreeOptions[string]{
		Roots:      h.roots.Get,
		Open:       ui.NewSet[string](),
		Children:   func(n string) []string { h.version.Get(); return h.kids[n] },
		Label:      func(n string) string { h.built[n] = true; return n },
		ItemStatus: func(n string) DataStatus { h.version.Get(); return h.status[n] },
		Load: func(n string) {
			h.loads = append(h.loads, n)
			h.set(n, DataLoading)
		},
	}
	return h
}

func (h *treeHarness) set(n string, st DataStatus) {
	h.status[n] = st
	h.version.Set(h.version.Peek() + 1)
}

func (h *treeHarness) view() {
	ui.Column().Style(s.Padding(10)).Children(func() {
		Tree(h.selected, h.opts).Style(s.Size(320, 360)).OnChange(func() { h.changes++ })
	})
}

func TestTreeExpandAndKeyboard(t *testing.T) {
	h := newTreeHarness()
	tt := showLight(t, 400, 400, h.view)
	open := h.opts.Open
	if tt.HasText("Pulpit") || h.built["Pulpit"] {
		t.Fatal("closed subtree built")
	}
	must(t, tt.Click("Nave"))
	if k := h.selected.Peek(); k != "Nave" || h.changes != 1 {
		t.Fatalf("selected %q changes %d", k, h.changes)
	}
	tt.Key(0, ui.KeyRight)
	if !open.PeekHas("Nave") || !tt.HasText("Pulpit") {
		t.Fatalf("Right did not open: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if k := h.selected.Peek(); k != "Pulpit" {
		t.Fatalf("Right to first child chose %q", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k != "Pews" {
		t.Fatalf("Down chose %q", k)
	}
	tt.Key(0, ui.KeyLeft)
	if k := h.selected.Peek(); k != "Nave" {
		t.Fatalf("Left to parent chose %q", k)
	}
	tt.Key(0, ui.KeyLeft)
	if open.PeekHas("Nave") || tt.HasText("Pews") {
		t.Fatal("Left did not close")
	}
	changes := h.changes
	h.selected.Set("Sacristy")
	tt.Frame()
	if h.changes != changes {
		t.Fatal("an outside choice was reported")
	}
}

func TestTreeLazyLoad(t *testing.T) {
	h := newTreeHarness()
	tt := showLight(t, 400, 400, h.view)
	if len(h.loads) != 0 {
		t.Fatalf("loaded before opening: %v", h.loads)
	}
	h.opts.Open.Add("Crypt")
	tt.Frame()
	if fmt.Sprint(h.loads) != "[Crypt]" || !tt.HasText("Loading") {
		t.Fatalf("loads %v texts %q", h.loads, tt.Texts())
	}
	tt.Frame()
	if len(h.loads) != 1 {
		t.Fatalf("asked twice: %v", h.loads)
	}
	h.set("Crypt", DataFailed)
	tt.Frame()
	must(t, tt.Click("Retry"))
	if len(h.loads) != 2 {
		t.Fatalf("retry did not load: %v", h.loads)
	}
	h.kids["Crypt"] = []string{"Ossuary"}
	h.set("Crypt", DataReady)
	tt.Frame()
	if !tt.HasText("Ossuary") || tt.HasText("Loading") {
		t.Fatalf("children missing: %q", tt.Texts())
	}
}

func TestTreeMultipleAndEmpty(t *testing.T) {
	h := newTreeHarness()
	h.opts.Selection = ui.NewSet[string]()
	tt := showLight(t, 400, 400, h.view)
	_ = tt.Click("Nave")
	clickWith(t, tt, ui.Cmd, "Sacristy")
	if got := h.opts.Selection.PeekKeys(); len(got) != 2 || !h.opts.Selection.PeekHas("Sacristy") {
		t.Fatalf("chose %v", got)
	}
	h.roots.Set(nil)
	tt.Frame()
	if !tt.HasText("No items") {
		t.Fatalf("empty: %q", tt.Texts())
	}
}

func TestTreeBadOptions(t *testing.T) {
	panics(t, "mujica: Tree needs Children and Label", func() {
		show(t, 100, 100, func() { Tree(ui.NewSignal(0), TreeOptions[int]{Roots: always([]int{1})}) })
	})
}

// bigTree has 100 roots of 999 children each: 100,000 nodes.
func bigTree() (roots []int, kids func(int) []int) {
	for r := range 100 {
		roots = append(roots, r*1000)
	}
	cache := map[int][]int{}
	return roots, func(n int) []int {
		if n%1000 != 0 {
			return nil
		}
		if k, ok := cache[n]; ok {
			return k
		}
		var k []int
		for i := 1; i < 1000; i++ {
			k = append(k, n+i)
		}
		cache[n] = k
		return k
	}
}

func TestTreeLargeIsVirtualized(t *testing.T) {
	roots, kids := bigTree()
	built := 0
	open, selected := ui.NewSet[int](), ui.NewSignal(-1)
	tt := show(t, 400, 400, func() {
		Tree(selected, TreeOptions[int]{Roots: always(roots), Children: kids, Open: open, Label: func(n int) string {
			built++
			return fmt.Sprintf("Node %d", n)
		}}).Style(s.Size(320, 360))
	})
	// Two Label calls per row; a jump builds 2×(10 rows + 2 overscan) + 2 edges.
	const bound = 2 * 26
	if built == 0 || built > bound {
		t.Fatalf("collapsed: label calls %d, bound %d", built, bound)
	}
	built = 0
	for _, r := range roots {
		open.Add(r)
	}
	tt.Frame()
	if built > bound || !tt.HasText("Node 1") {
		t.Fatalf("open: label calls %d texts %q", built, tt.Texts())
	}
	built = 0
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if k := selected.Peek(); built > bound || k != 99_999 || !tt.HasText("Node 99999") {
		t.Fatalf("scrolled to %d: label calls %d texts %q", k, built, tt.Texts())
	}
}

func TestTreeSnapshot(t *testing.T) {
	h := newTreeHarness()
	h.opts.Open.Add("Nave")
	h.opts.Open.Add("Crypt")
	h.status["Crypt"] = DataLoading
	h.selected.Set("Pulpit")
	snapshot(t, "tree", 400, 260, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			Tree(h.selected, h.opts).Style(s.Size(360, 228))
		})
	})
}

func TestTreeSelectionFollowsLargeReorder(t *testing.T) {
	all := make([]int, 3000)
	for i := range all {
		all[i] = i
	}
	roots, selected := ui.NewSignalFunc(all, nil), ui.NewSignal(-1)
	tt := showLight(t, 400, 400, func() {
		Tree(selected, TreeOptions[int]{Roots: roots.Get, Children: func(int) []int { return nil },
			Label: func(n int) string { return fmt.Sprintf("Node %d", n) }}).Style(s.Size(320, 360))
	})
	must(t, tt.Click("Node 2"))
	wantSelection(t, tt, "Node 2")
	all = slices.Clone(all)
	slices.Reverse(all)
	roots.Set(all)
	tt.Frame()
	if k := selected.Peek(); k != 2 {
		t.Fatalf("after reversing: selected %d", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := selected.Peek(); k != 1 {
		t.Fatalf("Down after reversing chose %d, want the item now below", k)
	}
}

func TestTreeEmptyClearsSelection(t *testing.T) {
	h := newTreeHarness()
	h.opts.Selection = ui.NewSet[string]()
	tt := showLight(t, 400, 400, h.view)
	must(t, tt.Click("Sacristy"))
	h.roots.Set(nil)
	tt.Frame()
	if got := h.opts.Selection.PeekKeys(); len(got) != 0 {
		t.Fatalf("empty tree still selects %q", got)
	}
	h.roots.Set([]string{"Nave", "Crypt", "Sacristy"})
	tt.Frame()
	if got := h.opts.Selection.PeekKeys(); len(got) != 0 {
		t.Fatalf("selection came back as %q", got)
	}
}

func TestTreeTwins(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic on an item inside itself")
		}
	}()
	open := ui.NewSet("a")
	show(t, 100, 100, func() {
		Tree(ui.NewSignal(""), TreeOptions[string]{Roots: always([]string{"a"}), Open: open,
			Children: func(string) []string { return []string{"a"} }, Label: func(n string) string { return n }})
	})
}
