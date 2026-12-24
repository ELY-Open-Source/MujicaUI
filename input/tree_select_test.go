package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var treeSelectTestNodes = []TreeSelectNode{
	{ID: "court", Label: "Court", Children: []TreeSelectNode{
		{ID: "king", Label: "King"},
		{ID: "queen", Label: "Queen"},
		{ID: "jester", Label: "Jester", Disabled: true},
	}},
	{ID: "church", Label: "Church", Children: []TreeSelectNode{
		{ID: "bishop", Label: "Bishop"},
	}},
	{ID: "guard", Label: "Guard"},
}

func treeSelectValues(v ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(v, slices.Equal[[]string])
}

func treeSelectTester(t *testing.T, sel *ui.Signal[[]string], opts TreeSelectOptions, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 500, 500, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			TreeSelect(sel, treeSelectTestNodes, opts).OnChange(func() { *changes++ })
		})
	})
}

// treeSelectAt fails t unless the keys are on the row named label.
func treeSelectAt(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok || !row.Focused {
		t.Fatalf("the keys are not on %q: found %v", label, ok)
	}
}

// treeSelectReads fails t unless assistive technology reads the row named label so.
func treeSelectReads(t *testing.T, tt *ui.Tester, label string, chosen bool, about string) {
	t.Helper()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, label); !ok || row.Selected != chosen || row.Description != about {
		t.Fatalf("%q: found %v chosen %v about %q, want %v %q", label, ok, row.Selected, row.Description, chosen, about)
	}
}

func TestTreeSelectSingle(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{}, &changes)
	must(t, tt.Click("Select…"))
	if tt.HasText("King") {
		t.Fatal("collapsed children shown")
	}
	must(t, tt.Click("Expand Court"))
	must(t, tt.Click("Queen"))
	if !slices.Equal(sel.Peek(), []string{"queen"}) || changes != 1 || tt.HasText("King") {
		t.Fatalf("sel %v changes %d open %v", sel.Peek(), changes, tt.HasText("King"))
	}
	// The open branches outlive the popup, and the same choice is no edit.
	must(t, tt.Click("Queen"))
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Queen")
	if !ok {
		t.Fatal("Court is closed again")
	}
	tt.ClickAt(row.Bounds.Center())
	if changes != 1 || tt.HasText("King") {
		t.Fatalf("chosen again: changes %d open %v", changes, tt.HasText("King"))
	}
}

func TestTreeSelectCascade(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true}, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Expand Court"))
	must(t, tt.Click("Court"))
	// The disabled Jester stays out.
	if !slices.Equal(sel.Peek(), []string{"king", "queen"}) {
		t.Fatalf("cascade checked %v", sel.Peek())
	}
	// The chosen labels also show as tags: reach King with the keys.
	keys(tt, ui.KeyRight, ui.KeySpace)
	if !slices.Equal(sel.Peek(), []string{"queen"}) {
		t.Fatalf("after unchecking King: %v", sel.Peek())
	}
	if got := treeSelectCheck(&treeSelectTestNodes[0], sel.Peek(), TreeSelectOptions{Multiple: true}); got != 2 {
		t.Fatalf("Court state %v, want mixed", got)
	}
	treeSelectReads(t, tt, "Court", false, "partly selected")
	treeSelectReads(t, tt, "King", false, "")
	treeSelectReads(t, tt, "Queen", true, "")
	must(t, tt.Click("Court"))
	if !slices.Equal(sel.Peek(), []string{"king", "queen"}) || changes != 3 {
		t.Fatalf("mixed parent click: %v changes %d", sel.Peek(), changes)
	}
	treeSelectReads(t, tt, "Court", true, "")
	if row, _ := tt.AccessByRole(ui.RoleTreeItem, "Jester"); !row.Disabled {
		t.Fatal("Jester is not read as disabled")
	}
	must(t, tt.Click("Jester"))
	if len(sel.Peek()) != 2 || changes != 3 {
		t.Fatalf("a disabled node was chosen: %v", sel.Peek())
	}
}

func TestTreeSelectIndependent(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true, Rule: TreeSelectIndependent}, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Court"))
	if !slices.Equal(sel.Peek(), []string{"court"}) {
		t.Fatalf("independent %v", sel.Peek())
	}
}

func TestTreeSelectTagRemovalIsHeardOnce(t *testing.T) {
	sel, changes := treeSelectValues("king", "guard"), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true}, &changes)
	must(t, tt.Click("Remove King"))
	if !slices.Equal(sel.Peek(), []string{"guard"}) || changes != 1 {
		t.Fatalf("sel %v changes %d", sel.Peek(), changes)
	}
}

func TestTreeSelectSearch(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true}, &changes)
	must(t, tt.Click("Select…"))
	tt.Type("bish")
	if !tt.HasText("Church") || !tt.HasText("Bishop") || tt.HasText("Court") || tt.HasText("Guard") {
		t.Fatalf("search shows %v", tt.Texts())
	}
	tt.Type("zz")
	if !tt.HasText("No results") {
		t.Fatal("no-results missing")
	}
	for range 6 {
		tt.Key(0, ui.KeyBackspace)
	}
	if !tt.HasText("Court") || tt.HasText("Bishop") {
		t.Fatalf("the search left its branches open: %q", tt.Texts())
	}
}

func TestTreeSelectSearchKeys(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true}, &changes)
	must(t, tt.Click("Select…"))
	tt.Type("queen")
	tt.Key(0, ui.KeyDown)
	treeSelectAt(t, tt, "Court")
	tt.Key(0, ui.KeyRight)
	treeSelectAt(t, tt, "Queen")
}

func TestTreeSelectKeyboard(t *testing.T) {
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{Multiple: true, Label: "Roles"}, &changes)
	keys(tt, ui.KeyTab, ui.KeyEnter, ui.KeyDown)
	treeSelectAt(t, tt, "Court")
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("King") {
		t.Fatal("Right did not expand")
	}
	tt.Key(0, ui.KeyRight)
	treeSelectAt(t, tt, "King")
	keys(tt, ui.KeySpace, ui.KeyLeft)
	treeSelectAt(t, tt, "Court")
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Queen") {
		t.Fatal("Left did not collapse")
	}
	if !slices.Equal(sel.Peek(), []string{"king"}) || changes != 1 {
		t.Fatalf("sel %v changes %d", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Church") || !tt.Focused("Roles") {
		t.Fatalf("Escape: open %v, focus back %v", tt.HasText("Church"), tt.Focused("Roles"))
	}
}

func TestTreeSelectEntrySkipsDisabledFirstRow(t *testing.T) {
	nodes := []TreeSelectNode{{ID: "a", Label: "Archived", Disabled: true}, {ID: "b", Label: "Brass"}, {ID: "c", Label: "Copper"}}
	tt := open(t, 500, 500, func() { TreeSelect(treeSelectValues(), nodes, TreeSelectOptions{Label: "Metal"}) })
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown)
	treeSelectAt(t, tt, "Brass")
	tt.Key(0, ui.KeyDown)
	treeSelectAt(t, tt, "Copper")
}

func TestTreeSelectFollowsSelectedAndNodes(t *testing.T) {
	sel, nodes, changes := treeSelectValues("guard"), ui.NewSignalFunc(treeSelectTestNodes, nil), 0
	tt := open(t, 500, 500, func() { TreeSelect(sel, nodes, TreeSelectOptions{}).OnChange(func() { changes++ }) })
	sel.Set([]string{"king"})
	tt.Frame()
	if !tt.HasText("King") || tt.HasText("Guard") || changes != 0 {
		t.Fatalf("outside choice: %q changes %d", tt.Texts(), changes)
	}
	must(t, tt.Click("King"))
	nodes.Set([]TreeSelectNode{{ID: "king", Label: "Emperor"}})
	tt.Frame()
	treeSelectReads(t, tt, "Emperor", true, "")
	if tt.HasText("King") || tt.HasText("Court") {
		t.Fatalf("new nodes: %q", tt.Texts())
	}
	panicsLater(t, tt, "mujica: TreeSelect duplicate key x (keys must be unique)", func() {
		nodes.Set([]TreeSelectNode{{ID: "x", Label: "X", Children: []TreeSelectNode{{ID: "x", Label: "Y"}}}})
	})
}

func TestTreeSelectDisabledClosesPopup(t *testing.T) {
	sel, off := treeSelectValues(), ui.NewSignal(false)
	tt := open(t, 500, 500, func() { TreeSelect(sel, treeSelectTestNodes, TreeSelectOptions{}).Disabled(off) })
	must(t, tt.Click("Select…"))
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Guard")
	if len(sel.Peek()) != 0 || tt.HasText("Guard") {
		t.Fatalf("a disabled field took %v or kept its popup", sel.Peek())
	}
}

func TestTreeSelectRejects(t *testing.T) {
	const many = "mujica: single TreeSelect holds more than one ID"
	panics(t, many, func() { TreeSelect(treeSelectValues("king", "queen"), treeSelectTestNodes, TreeSelectOptions{}) })
	panics(t, `mujica: TreeSelect "Roles" requires non-nil value signal`, func() { TreeSelect(nil, treeSelectTestNodes, TreeSelectOptions{Label: "Roles"}) })
	panics(t, "mujica: TreeSelect requires non-nil nodes", func() { TreeSelect(treeSelectValues(), (*ui.Signal[[]TreeSelectNode])(nil), TreeSelectOptions{}) })
	sel, n := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, TreeSelectOptions{}, &n)
	panicsLater(t, tt, many, func() { sel.Set([]string{"king", "queen"}) })
}

func TestTreeSelectSnapshot(t *testing.T) {
	snapshot(t, "tree_select", 460, 110, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			TreeSelect(treeSelectValues("bishop"), treeSelectTestNodes, TreeSelectOptions{})
			TreeSelect(treeSelectValues("king", "queen", "bishop", "guard"), treeSelectTestNodes, TreeSelectOptions{Multiple: true, MaxTags: 2})
		})
	})
}
