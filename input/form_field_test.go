package input

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// groupIn is the input of an InputGroup, as the control of a field.
func groupIn(v *ui.Signal[string], opts InputGroupOptions) func() ui.Element {
	return func() ui.Element {
		_, in := InputGroup(v, opts)
		return in
	}
}

// tagsIn is the input of a TagsInput, as the control of a field.
func tagsIn(v *ui.Signal[[]string], opts TagsInputOptions) func() ui.Element {
	return func() ui.Element {
		_, in := TagsInput(v, opts)
		return in
	}
}

func tagsOf(tags ...string) *ui.Signal[[]string] { return ui.NewSignalFunc(tags, slices.Equal) }

func TestFormFieldLabelFocusesControl(t *testing.T) {
	name := ui.NewSignal("")
	tt := open(t, 400, 200, func() {
		FormField("Name", FormFieldOptions{Required: true, Description: fixed("As on your seal.")}, groupIn(name, InputGroupOptions{}))
	})
	must(t, tt.Click("Name"))
	tt.Type("Sakiko")
	if name.Peek() != "Sakiko" {
		t.Fatalf("label click did not focus the control: %q", name.Peek())
	}
	if !tt.Focused("Name") || !tt.HasText("As on your seal.") || !tt.HasText("*") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

// The label goes to the returned input, not the first focusable element before it.
func TestFormFieldTargetsReturnedControl(t *testing.T) {
	tags, site := tagsOf("rose"), ui.NewSignal("")
	tt := open(t, 500, 300, func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			FormField("Flowers", FormFieldOptions{Error: fixed("Too few.")}, tagsIn(tags, TagsInputOptions{}))
			FormField("Site", FormFieldOptions{}, groupIn(site, InputGroupOptions{Buttons: []InputGroupButton{{ID: "back", Label: "Back", Leading: true}}, OnAction: func(string) {}}))
		})
	})
	must(t, tt.Click("Flowers"))
	tt.Type("ivy")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tags.Peek(), []string{"rose", "ivy"}) || !tt.Focused("Flowers") {
		t.Fatalf("tags %q", tags.Peek())
	}
	if _, ok := tt.Find("Remove rose"); !ok {
		t.Fatal("remove button lost its own name")
	}
	must(t, tt.Click("Site"))
	tt.Type("court")
	if site.Peek() != "court" || tt.Focused("Back") {
		t.Fatalf("site %q", site.Peek())
	}
}

func TestFormFieldErrorAndLayout(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		tt := open(t, 500, 200, func() {
			FormField("Email", FormFieldOptions{Error: fixed("Enter an email address."), Horizontal: horizontal}, groupIn(ui.NewSignal(""), InputGroupOptions{Prefix: "mailto:"}))
		})
		if !tt.HasText("Enter an email address.") {
			t.Fatal("error not shown")
		}
		label, _ := tt.Find("Email")
		input, _ := tt.Find("mailto:")
		if !horizontal && !(input.Y > label.Y+label.H/2) {
			t.Fatalf("vertical: label %v input %v", label, input)
		}
		if horizontal && (!(input.X > label.X+label.W) || input.Y > label.Y+label.H) {
			t.Fatalf("horizontal: label %v input %v", label, input)
		}
	}
}

func TestFormFieldTellsTheControl(t *testing.T) {
	help, problem := ui.NewSignal("For receipts."), ui.NewSignal("")
	tt := open(t, 400, 200, func() {
		FormField("Email", FormFieldOptions{Required: true, Description: help.Get, Error: problem.Get}, groupIn(ui.NewSignal(""), InputGroupOptions{}))
	})
	field := func() ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
		if !ok {
			t.Fatalf("no field named Email in %q", tt.Texts())
		}
		return info
	}
	if got := field(); got.Description != "For receipts.\nRequired" || got.Invalid {
		t.Fatalf("described as %q, invalid %v", got.Description, got.Invalid)
	}
	help.Set("")
	problem.Set("Too short.")
	tt.Frame()
	if got := field(); got.Description != "Too short.\nRequired" || !got.Invalid || tt.HasText("For receipts.") || !tt.HasText("Too short.") {
		t.Fatalf("after a change described as %q, invalid %v, texts %q", got.Description, got.Invalid, tt.Texts())
	}
	problem.Set("")
	tt.Frame()
	if got := field(); got.Description != "Required" || got.Invalid || tt.HasText("Too short.") {
		t.Fatalf("valid again described as %q, invalid %v, texts %q", got.Description, got.Invalid, tt.Texts())
	}
}

// The label of a control that is off is muted, and a click on it focuses nothing.
func TestFormFieldControlTurnedOff(t *testing.T) {
	off := ui.NewSignal(false)
	tt := open(t, 400, 200, func() {
		FormField("Name", FormFieldOptions{}, func() ui.Element {
			root, in := TextInput(ui.NewSignal(""), TextInputOptions{})
			root.Disabled(off)
			return in
		})
	})
	label, _ := tt.Find("Name")
	ink := func() []byte {
		t.Helper()
		tt.Frame()
		img := tt.Image()
		var b bytes.Buffer
		for y := int(label.Y); y < int(label.Y+label.H); y++ {
			for x := int(label.X); x < int(label.X+label.W); x++ {
				px := img.RGBAAt(x, y)
				b.Write([]byte{px.R, px.G, px.B})
			}
		}
		return b.Bytes()
	}
	on := ink()
	off.Set(true)
	tt.Frame()
	if bytes.Equal(on, ink()) {
		t.Fatal("the label of a disabled control looks the same")
	}
	tt.ClickAt(label.Center())
	if tt.Focused("Name") {
		t.Fatal("the label focused a disabled control")
	}
	off.Set(false)
	tt.Frame()
	if !bytes.Equal(on, ink()) {
		t.Fatal("the label stays muted")
	}
	tt.ClickAt(label.Center())
	if !tt.Focused("Name") {
		t.Fatal("the label focuses nothing after it")
	}
}

// Tab goes to the control alone, not to its label.
func TestFormFieldLabelIsNoStop(t *testing.T) {
	name, after := ui.NewSignal(""), ui.NewSignal("")
	tt := open(t, 400, 300, func() {
		FormField("Name", FormFieldOptions{}, groupIn(name, InputGroupOptions{}))
		FormField("After", FormFieldOptions{}, groupIn(after, InputGroupOptions{}))
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("a")
	tt.Key(0, ui.KeyTab)
	tt.Type("b")
	if name.Peek() != "a" || after.Peek() != "b" {
		t.Fatalf("typed %q and %q", name.Peek(), after.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Name"); ok {
		t.Fatal("the label reads as a button")
	}
}

func TestFormFieldPanics(t *testing.T) {
	box := func() ui.Element { return ui.Box() }
	panics(t, "mujica: FormField needs a label", func() { FormField("", FormFieldOptions{}, box) })
	panics(t, `mujica: FormField "Name" requires non-nil control`, func() { FormField("Name", FormFieldOptions{}, nil) })
	panics(t, "mujica: FormField Name: control returned nil", func() {
		FormField("Name", FormFieldOptions{Horizontal: true}, func() ui.Element { return ui.Element{} })
	})
}

func TestFormFieldSnapshot(t *testing.T) {
	a, b := ui.NewSignal("Sakiko Togawa"), ui.NewSignal("uika@")
	snapshot(t, "form_field", 520, 260, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			FormField("Name", FormFieldOptions{Required: true, Description: fixed("As written on the invitation.")}, groupIn(a, InputGroupOptions{}))
			FormField("Email", FormFieldOptions{Horizontal: true, Error: fixed("Enter a full email address.")}, groupIn(b, InputGroupOptions{Invalid: fixed(true)}))
		})
	})
}
