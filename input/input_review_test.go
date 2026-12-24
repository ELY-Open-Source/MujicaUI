package input

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestButtonLoadingKeepsWidth(t *testing.T) {
	for _, icon := range []*ui.SVG{nil, icons.Must("check")} {
		loading := ui.NewSignal(false)
		var b ui.Element
		tt := open(t, 300, 200, func() {
			ui.Row().Children(func() { b = Button("Save", func() {}, ButtonOptions{Icon: fixed(icon), Loading: loading.Get}) })
		})
		before := b.Bounds().W
		loading.Set(true)
		tt.Frame()
		if w := b.Bounds().W; before == 0 || w != before || !tt.HasText("Save") {
			t.Fatalf("icon %v: width %v -> %v, texts %q", icon != nil, before, w, tt.Texts())
		}
	}
}

func TestIconOnlyButtonsNeedNames(t *testing.T) {
	panics(t, "mujica: Button without a label needs Label to name it", func() {
		Button("", func() {}, ButtonOptions{Icon: fixed(icons.Must("x"))})
	})
	panics(t, "mujica: icon-only ButtonGroupItem needs a Name", func() {
		ButtonGroup([]ButtonGroupItem{{ID: "bold", Icon: icons.Must("bold")}}, func(string) {}, ButtonGroupOptions{})
	})
}

func TestTextInputDisabledWhileFocused(t *testing.T) {
	text, off, events := ui.NewSignal(""), ui.NewSignal(false), 0
	tt := open(t, 400, 200, func() {
		root, _ := TextInput(text, TextInputOptions{Label: "Name", OnSubmit: func() { events++ }})
		root.OnChange(func() { events++ }).Disabled(off)
	})
	must(t, tt.Click("Name"))
	tt.Type("a")
	off.Set(true)
	tt.Type("b")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if text.Peek() != "a" || events != 1 || tt.Focused("Name") {
		t.Fatalf("value %q events %d focused %v", text.Peek(), events, tt.Focused("Name"))
	}
}

func TestTextAreaDisabledWhileFocused(t *testing.T) {
	text, off := ui.NewSignal(""), ui.NewSignal(false)
	tt := open(t, 400, 300, func() {
		root, _ := TextArea(text, TextAreaOptions{Label: "Notes"})
		root.Disabled(off)
	})
	must(t, tt.Click("Notes"))
	if !tt.Focused("Notes") {
		t.Fatal("area not focused")
	}
	off.Set(true)
	tt.Type("late")
	if text.Peek() != "" {
		t.Fatalf("disabled area took %q", text.Peek())
	}
}

func TestRadioGroupDisabledWhileFocused(t *testing.T) {
	v, off := ui.NewSignal("a"), ui.NewSignal(false)
	items := []RadioItem[string]{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}
	tt := open(t, 300, 200, func() { RadioGroup(v, items, RadioGroupOptions{}).Disabled(off) })
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("A") {
		t.Fatal("A not focused")
	}
	off.Set(true)
	keys(tt, ui.KeyDown, ui.KeySpace)
	if v.Peek() != "a" {
		t.Fatalf("disabled group chose %q", v.Peek())
	}
}

func TestTextAreaPlainEnterSubmits(t *testing.T) {
	text, submits := ui.NewSignal(""), 0
	tt := open(t, 400, 300, func() {
		TextArea(text, TextAreaOptions{Label: "Chat", SubmitKey: ui.KeyEnter, OnSubmit: func() { submits++ }})
	})
	must(t, tt.Click("Chat"))
	tt.Type("hi")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if submits != 1 || text.Peek() != "hi\n" {
		t.Fatalf("submits %d value %q", submits, text.Peek())
	}
}

func TestRadioGroupFocusFollowsValue(t *testing.T) {
	a, b := RadioItem[string]{Value: "a", Label: "A"}, RadioItem[string]{Value: "b", Label: "B"}
	v, items := ui.NewSignal(""), ui.NewSignalFunc([]RadioItem[string]{a, b}, nil)
	tt := open(t, 300, 200, func() { RadioGroup(v, items, RadioGroupOptions{}) })
	tt.Key(0, ui.KeyTab)
	items.Set([]RadioItem[string]{b, a})
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if v.Peek() != "a" {
		t.Fatalf("Space after reordering chose %q, want a", v.Peek())
	}
}

// inputReviewStates renders view on a dark desktop plain, hovered and pressed at the named element.
func inputReviewStates(t *testing.T, name string, view func()) (plain, hover, pressed []byte) {
	t.Helper()
	tt := snaptest.Open(t, 300, 200, core.Settings{}, ui.TesterOptions{Dark: true, ReduceMotion: true}, view)
	at := baselineAt(t, tt, name)
	plain = picture(t, tt)
	tt.MoveTo(at)
	hover = picture(t, tt)
	tt.Press(at, 0)
	return plain, hover, picture(t, tt)
}

func TestCheckedMarksShowHoverAndPress(t *testing.T) {
	for name, view := range map[string]func(){
		"Sync": func() { Checkbox(ui.NewSignal(true), "Sync", CheckboxOptions{}) },
		"A": func() {
			RadioGroup(ui.NewSignal("a"), []RadioItem[string]{{Value: "a", Label: "A"}}, RadioGroupOptions{})
		},
	} {
		plain, hover, pressed := inputReviewStates(t, name, view)
		if bytes.Equal(plain, hover) || bytes.Equal(hover, pressed) {
			t.Errorf("%s: checked state hides hover (%v) or press (%v)", name, bytes.Equal(plain, hover), bytes.Equal(hover, pressed))
		}
	}
}
