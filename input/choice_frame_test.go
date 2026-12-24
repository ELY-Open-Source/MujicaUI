package input

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Keys delivered in the frame a control or option turns disabled must change nothing.

func TestMultiSelectBackspaceAsItDisables(t *testing.T) {
	values, off := multiSelectValues(1, 2), ui.NewSignal(false)
	tt := choiceBetween(t, func() {
		MultiSelect(values, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"}).Disabled(off)
	})
	must(t, tt.Click("Before"))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Flowers") {
		t.Fatal("field not focused")
	}
	off.Set(true)
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(values.Peek(), []int{1, 2}) {
		t.Fatalf("Backspace removed a value: %v", values.Peek())
	}
}

func TestComboboxEnterAsItDisables(t *testing.T) {
	r := comboboxTester(t, "", ComboboxOptions{AllowCustom: true})
	must(t, r.tt.Click("Other"))
	r.tt.Key(0, ui.KeyTab)
	r.tt.Type("Caslon")
	r.tt.Key(0, ui.KeyEscape)
	r.off.Set(true)
	r.tt.Key(0, ui.KeyEnter)
	if r.value.Peek() != "" || r.changes != 0 {
		t.Fatalf("Enter submitted %q, changes %d", r.value.Peek(), r.changes)
	}
}

func TestCascaderRightAsRowDisables(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, true, &changes)
	keys(tt, ui.KeyTab, ui.KeyDown)
	if !tt.Focused("Europe") {
		t.Fatal("Europe not focused")
	}
	roots := f.levels.Peek()[""]
	roots.Nodes = slices.Clone(roots.Nodes)
	roots.Nodes[0].Disabled = true
	f.finish("", roots)
	tt.Key(0, ui.KeyRight)
	if len(path.Peek()) != 0 || len(f.loads) != 0 || changes != 0 {
		t.Fatalf("Right on a disabled row chose %v, loaded %v, changes %d", path.Peek(), f.loads, changes)
	}
}

func TestSelectEnterOnOptionAsItDisables(t *testing.T) {
	v, options := ui.NewSignal("apple"), ui.NewSignalFunc(selectTestOptions, nil)
	tt := open(t, 400, 400, func() { Select(v, options, SelectOptions{Label: "Fruit"}) })
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown)
	if !tt.Focused("Banana") {
		t.Fatal("Banana not focused")
	}
	now := slices.Clone(selectTestOptions)
	now[1].Disabled = true
	options.Set(now)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != "apple" {
		t.Fatalf("Enter chose the disabled option: %q", v.Peek())
	}
}

func TestEntryFocusSkipsDisabledFirstRow(t *testing.T) {
	changes, f := 0, newCascaderFake()
	f.finish("", CascaderLevel{Nodes: []CascaderNode{{Value: "aq", Label: "Antarctica", Disabled: true}, {Value: "eu", Label: "Europe", Leaf: true}}})
	tt := cascaderTester(t, cascaderPath(), f, false, &changes)
	keys(tt, ui.KeyTab, ui.KeyDown)
	if !tt.Focused("Europe") {
		t.Fatal("cascader entry did not reach the first enabled row")
	}
	nodes := []TreeSelectNode{{ID: "a", Label: "Archived", Disabled: true}, {ID: "b", Label: "Brass"}, {ID: "c", Label: "Copper"}}
	tt = open(t, 500, 500, func() { TreeSelect(treeSelectValues(), nodes, TreeSelectOptions{Label: "Metal"}) })
	keys(tt, ui.KeyTab, ui.KeyEnter, ui.KeyDown)
	treeSelectAt(t, tt, "Brass")
	tt.Key(0, ui.KeyDown)
	treeSelectAt(t, tt, "Copper")
}
