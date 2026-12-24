package devtools

import (
	"fmt"
	"testing"

	s2 "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var schemaSample = []SchemaNode{{Name: "court", Kind: SchemaDatabase, Children: []SchemaNode{
	{Name: "guests", Kind: SchemaTable, Children: []SchemaNode{
		{Name: "id", Kind: SchemaColumn, Detail: "bigint primary key"},
		{Name: "name", Kind: SchemaColumn, Detail: "text not null"},
		{Name: "guests_name_idx", Kind: SchemaIndex, Detail: "(name)"},
	}},
	{Name: "seating", Kind: SchemaView},
}}}

func schemaTester(t *testing.T, state *ui.Signal[SchemaTreeState], roots []SchemaNode, changes *int) *ui.Tester {
	return showClean(t, 520, 420, func() {
		SchemaTree(state, roots, SchemaTreeOptions{}).OnChange(func() { *changes++ })
	})
}

func TestSchemaTreeKeyboardOpenAndChoose(t *testing.T) {
	s := ui.NewSignal(SchemaTreeState{})
	n := 0
	tt := schemaTester(t, s, schemaSample, &n)
	if _, ok := s.Peek().Selected(); ok || tt.HasText("guests") {
		t.Fatalf("start: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown) // court
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown) // guests
	tt.Key(0, ui.KeyRight)
	for _, s := range []string{"guests", "seating", "bigint primary key", "(name)"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyDown)
	if p, _ := s.Peek().Selected(); p != "court/guests/id" || n == 0 {
		t.Fatalf("selected %q changes %d", p, n)
	}
}

func TestSchemaTreeEmptyRulesMany(t *testing.T) {
	s := ui.NewSignal(SchemaTreeState{})
	n := 0
	tt := schemaTester(t, s, nil, &n)
	if !tt.HasText("No databases") {
		t.Fatal("empty text")
	}
	cols := make([]SchemaNode, 100000)
	for i := range cols {
		cols[i] = SchemaNode{Name: fmt.Sprint("c", i), Kind: SchemaColumn}
	}
	big := []SchemaNode{{Name: "wide", Kind: SchemaTable, Children: cols}}
	tt = schemaTester(t, ui.NewSignal(SchemaTreeState{}), big, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if got := len(tt.Texts()); got > 400 || !tt.HasText("c0") {
		t.Fatalf("%d texts for 100000 columns", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate path did not panic")
		}
	}()
	schemaTester(t, ui.NewSignal(SchemaTreeState{}), []SchemaNode{{Name: "a"}, {Name: "a"}}, &n)
}

func TestSchemaTreeSnapshot(t *testing.T) {
	s := ui.NewSignal(SchemaTreeState{})
	snapshotAfter(t, "schema_tree", 500, 300, func() {
		ui.Column().Style(s2.Padding(16)).Children(func() { SchemaTree(s, schemaSample, SchemaTreeOptions{Height: 260}) })
	}, func(tt *ui.Tester) {
		s.Set(SchemaTreeState{})
		tt.Frame()
		for _, k := range []ui.Key{ui.KeyTab, ui.KeyDown, ui.KeyRight, ui.KeyDown, ui.KeyRight, ui.KeyDown} {
			tt.Key(0, k)
		}
	})
}

func TestSchemaTreeAncestorDisabled(t *testing.T) {
	s := ui.NewSignal(SchemaTreeState{})
	disabled := ui.NewSignal(false)
	changes := 0
	tt := showClean(t, 520, 420, func() {
		ui.Column().Disabled(disabled).Children(func() {
			SchemaTree(s, schemaSample, SchemaTreeOptions{}).OnChange(func() { changes++ })
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	before, _ := s.Peek().Selected()
	old := changes
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if after, _ := s.Peek().Selected(); after != before || changes != old || tt.HasText("guests") {
		t.Fatalf("disabled schema: before=%q after=%q events=%d old=%d texts=%q", before, after, changes, old, tt.Texts())
	}
}

func TestSchemaTreeDisclosureHitArea(t *testing.T) {
	state := ui.NewSignal(SchemaTreeState{})
	changes := 0
	tt := schemaTester(t, state, schemaSample, &changes)
	row, ok := tt.Find("court")
	if !ok {
		t.Fatal("database row missing")
	}
	tt.ClickAt(ui.Point{X: row.X + 31, Y: row.Y + 8})
	if !tt.HasText("guests") {
		t.Fatal("disclosure missed 28 DIP hit area")
	}
}

func TestSchemaTreeClearsSelectionWhenEmpty(t *testing.T) {
	state := ui.NewSignal(SchemaTreeState{})
	roots := ui.NewSignalFunc(schemaSample, nil)
	tt := showClean(t, 520, 420, func() {
		SchemaTree(state, roots, SchemaTreeOptions{})
	})
	if err := tt.Click("court"); err != nil {
		t.Fatal(err)
	}
	if _, ok := state.Peek().Selected(); !ok {
		t.Fatal("database selection missing")
	}
	roots.Set(nil)
	tt.Frame()
	if _, ok := state.Peek().Selected(); ok || !tt.HasText("No databases") {
		t.Fatal("empty schema retained selection")
	}
}

func TestSchemaTreeFollowsOuterChoice(t *testing.T) {
	state := ui.NewSignal(SchemaTreeState{})
	changes := 0
	tt := schemaTester(t, state, schemaSample, &changes)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	chosen := state.Peek()
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("guests") {
		t.Fatal("not opened")
	}
	chosen = state.Peek()
	state.Set(SchemaTreeState{})
	tt.Frame()
	if tt.HasText("guests") {
		t.Fatalf("reset kept the database open: %q", tt.Texts())
	}
	state.Set(chosen)
	tt.Frame()
	if p, _ := state.Peek().Selected(); p != "court" || changes != 1 {
		t.Fatalf("selected %q changes %d", p, changes)
	}
}
