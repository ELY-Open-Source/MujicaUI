package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func TestTextInputTypingAndSubmit(t *testing.T) {
	name, changes, submits := ui.NewSignal(""), 0, 0
	tt := open(t, 400, 200, func() {
		root, _ := TextInput(name, TextInputOptions{Label: "Name", Placeholder: "Your name", OnSubmit: func() { submits++ }})
		root.OnChange(func() { changes++ })
	})
	must(t, tt.Click("Name"))
	tt.Type("Ada")
	tt.Key(0, ui.KeyEnter)
	if name.Peek() != "Ada" || changes != 1 || submits != 1 {
		t.Fatalf("name %q changes %d submits %d", name.Peek(), changes, submits)
	}
	name.Set("Grace")
	tt.Frame()
	if got := access(t, tt, "Name").Value; got != "Grace" || changes != 1 {
		t.Fatalf("set from outside: shows %q, changes %d", got, changes)
	}
}

func TestTextInputUndoClipboardIME(t *testing.T) {
	text := ui.NewSignal("")
	tt := open(t, 400, 200, func() { TextInput(text, TextInputOptions{Label: "Note"}) })
	must(t, tt.Click("Note"))
	tt.Compose("にほ", 2)
	if text.Peek() != "" {
		t.Fatalf("composition leaked into value: %q", text.Peek())
	}
	tt.Type("日本")
	tt.Command("selectAll")
	tt.Command("copy")
	if tt.Clipboard() != "日本" {
		t.Fatalf("clipboard %q", tt.Clipboard())
	}
	tt.Type("x")
	tt.Command("undo")
	if text.Peek() != "日本" {
		t.Fatalf("after undo %q", text.Peek())
	}
}

func TestTextInputClear(t *testing.T) {
	text, changes, escapes := ui.NewSignal("draft"), 0, 0
	tt := open(t, 400, 200, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			root, _ := TextInput(text, TextInputOptions{Label: "Draft", Clearable: true})
			root.OnChange(func() { changes++ })
		})
	})
	must(t, tt.Click("Clear"))
	if text.Peek() != "" || changes != 1 || !tt.Focused("Draft") {
		t.Fatalf("after clear %q, changes %d, focused %v", text.Peek(), changes, tt.Focused("Draft"))
	}
	if _, ok := tt.Find("Clear"); ok {
		t.Fatal("clear button stays on an empty field")
	}
	tt.Type("again")
	tt.Key(0, ui.KeyEscape)
	if text.Peek() != "" || changes != 3 || escapes != 0 {
		t.Fatalf("after Escape %q, changes %d, Escape went on %d times", text.Peek(), changes, escapes)
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 || changes != 3 {
		t.Fatalf("Escape in an empty field: went on %d times, changes %d", escapes, changes)
	}
}

func TestTextInputReadOnlyAndDisabled(t *testing.T) {
	ro, off, changes := ui.NewSignal("fixed"), ui.NewSignal("locked"), 0
	tt := open(t, 400, 200, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			a, _ := TextInput(ro, TextInputOptions{Label: "RO", ReadOnly: fixed(true), Clearable: true})
			b, _ := TextInput(off, TextInputOptions{Label: "Off", Clearable: true})
			a.OnChange(func() { changes++ })
			b.OnChange(func() { changes++ }).Disabled(true)
		})
	})
	must(t, tt.Click("RO"))
	tt.Command("selectAll")
	tt.Command("copy")
	tt.Type("zz")
	keys(tt, ui.KeyBackspace, ui.KeyEscape)
	if ro.Peek() != "fixed" || tt.Clipboard() != "fixed" {
		t.Fatalf("read-only value %q clipboard %q", ro.Peek(), tt.Clipboard())
	}
	if _, ok := tt.Find("Clear"); ok {
		t.Fatal("a read-only or disabled field offers clear")
	}
	must(t, tt.Click("Off"))
	tt.Type("zz")
	if off.Peek() != "locked" || tt.Focused("Off") || changes != 0 {
		t.Fatalf("disabled value %q focused %v changes %d", off.Peek(), tt.Focused("Off"), changes)
	}
}

func TestTextInputFollowsReadOnlyAndError(t *testing.T) {
	text, ro, problem := ui.NewSignal("x"), ui.NewSignal(false), ui.NewSignal("")
	tt := open(t, 400, 200, func() {
		TextInput(text, TextInputOptions{Label: "Price", ReadOnly: ro.Get, Error: problem.Get})
	})
	must(t, tt.Click("Price"))
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	plain := picture(t, tt)
	problem.Set("Not a price")
	if wrong := picture(t, tt); bytes.Equal(plain, wrong) || !tt.HasText("Not a price") || !access(t, tt, "Price").Invalid {
		t.Fatalf("the error does not show: %q", tt.Texts())
	}
	problem.Set("")
	ro.Set(true)
	if locked := picture(t, tt); bytes.Equal(plain, locked) || tt.HasText("Not a price") {
		t.Fatalf("read-only looks editable, or the error stays: %q", tt.Texts())
	}
	tt.Type("zz")
	ro.Set(false)
	tt.Type("y")
	if text.Peek() != "xy" || !tt.Focused("Price") {
		t.Fatalf("value %q focused %v", text.Peek(), tt.Focused("Price"))
	}
}

func TestTextInputClearableDisabledWhileFocused(t *testing.T) {
	text, off, changes := ui.NewSignal("x"), ui.NewSignal(false), 0
	tt := open(t, 400, 200, func() {
		root, _ := TextInput(text, TextInputOptions{Label: "Price", Clearable: true})
		root.OnChange(func() { changes++ }).Disabled(off)
	})
	must(t, tt.Click("Price"))
	off.Set(true)
	tt.Type("zz")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if text.Peek() != "x" || changes != 0 || tt.Focused("Price") {
		t.Fatalf("value %q changes %d focused %v", text.Peek(), changes, tt.Focused("Price"))
	}
	if _, ok := tt.Find("Clear"); ok {
		t.Fatal("clear stays as the field turns off")
	}
}

func TestTextInputPressOnTheFrameFocuses(t *testing.T) {
	tt := open(t, 400, 200, func() {
		TextInput(ui.NewSignal(""), TextInputOptions{Label: "Price", Leading: func() { ui.Text("¥") }})
	})
	must(t, tt.Click("¥"))
	if !tt.Focused("Price") {
		t.Fatal("a click beside the text does not focus it")
	}
}

func TestTextInputSlotsAndError(t *testing.T) {
	tt := open(t, 400, 200, func() {
		TextInput(ui.NewSignal("x"), TextInputOptions{
			Label:    "Price",
			Leading:  func() { ui.Text("¥") },
			Trailing: func() { ui.Text("CNY") },
			Error:    fixed("Not a price"),
		})
	})
	for _, want := range []string{"¥", "CNY", "Not a price"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestTextInputNilValuePanics(t *testing.T) {
	panics(t, "mujica: TextInput needs a value", func() { TextInput(nil, TextInputOptions{}) })
	panics(t, "mujica: TextArea needs a value", func() { TextArea(nil, TextAreaOptions{}) })
	panics(t, "mujica: PasswordInput needs a value", func() { PasswordInput(nil, PasswordInputOptions{}) })
	panics(t, `mujica: InputGroup "Site" requires non-nil value signal`, func() { InputGroup(nil, InputGroupOptions{Label: "Site"}) })
}

func TestTextInputSnapshot(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(360)).Children(func() {
			TextInput(ui.NewSignal(""), TextInputOptions{Placeholder: "Placeholder", Label: "A"})
			TextInput(ui.NewSignal("Elisabeth"), TextInputOptions{Label: "B", Clearable: true, Leading: func() {
				ui.Icon(icons.Must("user")).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
			}})
			TextInput(ui.NewSignal("1789-13-01"), TextInputOptions{Label: "E", Error: fixed("No such date")})
			TextInput(ui.NewSignal("Read only"), TextInputOptions{Label: "R", ReadOnly: fixed(true)})
			root, _ := TextInput(ui.NewSignal("Disabled"), TextInputOptions{Label: "D"})
			root.Disabled(true)
		})
	}
	snapshot(t, "text_input", 420, 320, view)
	buttonDensitySnapshots(t, "text_input", 420, 360, view)
}
