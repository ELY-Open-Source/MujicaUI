package code

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func variablesSample() []Variable {
	return []Variable{
		{Name: "decree", Type: "court.Decree", Value: "{…}", Children: []Variable{
			{Name: "id", Value: "42", Type: "int", Changed: true},
			{Name: "title", Value: `"Of seals"`, Type: "string"},
		}},
		{Name: "count", Value: "7", Type: "int"},
	}
}

type variablesProbe struct {
	vars     *ui.Signal[[]Variable]
	disabled bool
	edits    []VariableEdit
}

func newVariablesProbe() *variablesProbe {
	return &variablesProbe{vars: ui.NewSignalFunc(variablesSample(), nil)}
}

func (p *variablesProbe) view() {
	VariablesPanel(p.vars, VariablesPanelOptions{OnEdit: func(e VariableEdit) { p.edits = append(p.edits, e) }}).
		Disabled(p.disabled).Style(s.Height(300))
}

func TestVariablesPanelExpandAndChanged(t *testing.T) {
	p := newVariablesProbe()
	tt := open(t, 460, 320, p.view)
	if tt.HasText("title") {
		t.Fatal("children shown before expanding")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("title") || !tt.HasText("42") {
		t.Fatalf("Right did not expand: %q", tt.Texts())
	}
	if !slices.ContainsFunc(tt.AccessAll(), func(a ui.AccessInfo) bool { return a.Name == "id" && a.Description == "Changed" }) {
		t.Fatalf("changed flag lost: %+v", tt.AccessAll())
	}
}

func TestVariablesPanelEditLeaf(t *testing.T) {
	p := newVariablesProbe()
	tt := open(t, 460, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyF2)
	if !tt.Focused("Value") {
		t.Fatal("F2 did not open the editor")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("8")
	tt.Key(0, ui.KeyEnter)
	if len(p.edits) != 1 || p.edits[0] != (VariableEdit{"count", "8"}) || tt.Focused("Value") {
		t.Fatalf("edits %v", p.edits)
	}
	// Enter on a branch does not edit it.
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if tt.Focused("Value") {
		t.Fatal("a branch opened the editor")
	}
}

func TestVariablesPanelFollowsOutside(t *testing.T) {
	p := newVariablesProbe()
	tt := open(t, 460, 320, p.view)
	p.vars.Set([]Variable{{Name: "count", Value: "9", Type: "int"}, {Name: "late", Value: "yes"}})
	tt.Frame()
	if !tt.HasText("9") || !tt.HasText("late") || tt.HasText("decree") || len(p.edits) != 0 {
		t.Fatalf("texts %q", tt.Texts())
	}
	p.vars.Set(nil)
	tt.Frame()
	if !tt.HasText("No variables") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestVariablesPanelEscapeAndDisabled(t *testing.T) {
	p := newVariablesProbe()
	tt := open(t, 460, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Value") {
		t.Fatal("Enter did not open the editor")
	}
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	if len(p.edits) != 0 || tt.Focused("Value") {
		t.Fatal("Escape committed")
	}
	p = newVariablesProbe()
	p.disabled = true
	tt = open(t, 460, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF2)
	if tt.Focused("Value") {
		t.Fatal("disabled panel opened the editor")
	}
}

func TestVariablesPanelDuplicatePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate names did not panic")
		}
	}()
	variablesIndex([]Variable{{Name: "a"}, {Name: "a"}})
}

func TestVariablesPanelSnapshot(t *testing.T) {
	snapshot(t, "variables_panel", 420, 180, func() {
		p := newVariablesProbe()
		ui.Column().Style(s.Padding(12)).Children(func() {
			variablesPanel(p.vars, ui.NewSet("decree"), VariablesPanelOptions{}).Style(s.Height(156))
		})
	})
}
