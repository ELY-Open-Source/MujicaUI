package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormCheckWaitsForTheButton(t *testing.T) {
	ran := 0
	for name, c := range map[string]struct {
		button string
		on     bool
		calls  int
	}{
		"clicked":         {"Submit", true, 1},
		"let go outside":  {"Submit", false, 1},
		"reset":           {"Reset", true, 0},
		"reset let go of": {"Reset", false, 1},
	} {
		p := newFormProbe("Uika", "", "x")
		p.useAsync = true
		tt := p.open(t)
		must(t, tt.Click("Email"))
		tt.Type("a@b")
		at := access(t, tt, c.button).Bounds
		tt.Press(at.Center(), 0)
		if tt.HasText("Checking…") || len(p.asyncCalls) != 0 || access(t, tt, c.button).Bounds != at {
			t.Fatalf("%s: checked %q while the button is held, texts %q", name, p.asyncValues, tt.Texts())
		}
		end := at.Center()
		if !c.on {
			end = ui.Point{X: 590, Y: 490}
			tt.MoveTo(end)
		}
		tt.Release(end)
		if len(p.asyncCalls) != c.calls || tt.HasText("Checking…") != (c.calls > 0) {
			t.Fatalf("%s: checks %q, want %d, texts %q", name, p.asyncValues, c.calls, tt.Texts())
		}
		if c.calls > 0 {
			p.st.Resolve("email", p.asyncCalls[0], "")
			tt.Frame()
		}
		if want := name == "clicked"; (p.submits == 1) != want {
			t.Fatalf("%s: %d submits", name, p.submits)
		}
		ran++
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestFormPopupIsNoBlur(t *testing.T) {
	var st FormState
	pick, next := ui.NewSignal(""), ui.NewSignal("")
	tt := open(t, 400, 400, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			FormItem(f, "pick", pick, FormItemOptions[string]{Label: "Pick", Required: true}, func() ui.Element {
				return Select(pick, []SelectOption[string]{{Value: "x", Label: "Ex"}}, SelectOptions{})
			})
			FormItem(f, "next", next, FormItemOptions[string]{Label: "Next"}, groupIn(next, InputGroupOptions{}))
		})
	})
	must(t, tt.Click("Select…"))
	if !tt.HasExactText("Ex") || tt.HasText("Required") {
		t.Fatalf("open: texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.SetFocused(false)
	tt.SetFocused(true)
	if tt.HasExactText("Ex") || tt.HasText("Required") || !tt.Focused("Pick") {
		t.Fatalf("closed: texts %q", tt.Texts())
	}
	must(t, tt.Click("Next"))
	if !tt.HasText("Required") {
		t.Fatal("leaving the field does not check it")
	}
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Ex"))
	if pick.Peek() != "x" || tt.HasText("Required") {
		t.Fatalf("chosen %q, texts %q", pick.Peek(), tt.Texts())
	}
}

func TestFormLeftForAButtonBeside(t *testing.T) {
	var st FormState
	v, left := ui.NewSignal(""), 0
	tt := open(t, 400, 300, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			FormItem(f, "site", v, FormItemOptions[string]{Label: "Site", Required: true}, func() ui.Element {
				_, in := InputGroup(v, InputGroupOptions{Buttons: []InputGroupButton{{ID: "open", Label: "Open"}}, OnAction: func(string) {}})
				return in.OnFocusLeave(func() { left++ })
			})
		})
	})
	must(t, tt.Focus("Open"))
	must(t, tt.Focus("Reset"))
	if tt.HasText("Required") || left != 0 {
		t.Fatalf("the button left the input, texts %q", tt.Texts())
	}
	must(t, tt.Click("Site"))
	must(t, tt.Focus("Open"))
	if !tt.HasText("Required") || left != 1 {
		t.Fatalf("the input is not left, texts %q, its own func ran %d times", tt.Texts(), left)
	}
}

func TestFormFieldTurnedOffUnderTheFocus(t *testing.T) {
	var st FormState
	v, off := ui.NewSignal(""), ui.NewSignal(false)
	tt := open(t, 400, 300, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			FormItem(f, "name", v, FormItemOptions[string]{Label: "Name", Required: true}, func() ui.Element {
				root, in := InputGroup(v, InputGroupOptions{})
				root.Disabled(off)
				return in
			})
		})
	})
	must(t, tt.Click("Name"))
	off.Set(true)
	tt.Frame()
	if !tt.HasText("Required") {
		t.Fatalf("texts %q", tt.Texts())
	}
}
