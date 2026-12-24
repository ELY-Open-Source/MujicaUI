package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestMaskFormat(t *testing.T) {
	for _, tc := range [][3]string{
		{"(999) 999-9999", "555123", "(555) 123-____"},
		{"9999 9999 9999 9999", "", "____ ____ ____ ____"},
		{"aa-99", "AB12", "AB-12"},
	} {
		if got := MaskFormat(tc[0], tc[1]); got != tc[2] {
			t.Errorf("MaskFormat(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}

// maskedRun is a MaskedInput and what its caller hears.
type maskedRun struct {
	value, mask      *ui.Signal[string]
	off              *ui.Signal[bool]
	changes, submits int
}

func maskedTester(t *testing.T, mask, value string) (*ui.Tester, *maskedRun) {
	t.Helper()
	r := &maskedRun{value: ui.NewSignal(value), mask: ui.NewSignal(mask), off: ui.NewSignal(false)}
	return open(t, 400, 120, func() {
		root, _ := MaskedInput(r.value, MaskedInputOptions{Mask: r.mask.Get, Label: "Phone", OnSubmit: func() { r.submits++ }})
		root.Disabled(r.off).OnChange(func() { r.changes++ })
	}), r
}

func (r *maskedRun) want(t *testing.T, when, value string, changes int) {
	t.Helper()
	if r.value.Peek() != value || r.changes != changes {
		t.Fatalf("%s: %q after %d changes, want %q after %d", when, r.value.Peek(), r.changes, value, changes)
	}
}

func TestMaskedInputTypingEditingAndPaste(t *testing.T) {
	tt, r := maskedTester(t, "(999) 999-9999", "")
	tt.Key(0, ui.KeyTab)
	for _, ch := range "55x5-12" {
		tt.Type(string(ch))
	}
	r.want(t, "typed", "55512", 5)
	keys(tt, ui.KeyBackspace, ui.KeyLeft, ui.KeyLeft)
	tt.Type("9")
	r.want(t, "insert at caret", "55951", 7)
	keys(tt, ui.KeyHome, ui.KeyBackspace, ui.KeyDelete)
	r.want(t, "Delete at start", "5951", 8)
	tt.Key(0, ui.KeyEnd)
	tt.SetClipboard("123-456-789")
	tt.Command("paste")
	r.want(t, "paste fills to the end", "5951123456", 9)
	tt.Type("7")
	keys(tt, ui.KeyDelete)
	r.want(t, "typed past the mask", "5951123456", 9)
	tt.Command("copy")
	if tt.Clipboard() != "5951123456" {
		t.Fatalf("copied %q", tt.Clipboard())
	}
	tt.Key(0, ui.KeyEnter)
	if r.submits != 1 {
		t.Fatalf("submits %d", r.submits)
	}
	if got := access(t, tt, "Phone"); got.Role != ui.RoleTextField || got.Description != "(595) 112-3456" {
		t.Fatalf("role %v, description %q", got.Role, got.Description)
	}
}

func TestMaskedInputCompositionAndDisabled(t *testing.T) {
	tt, r := maskedTester(t, "(999) 999-9999", "12")
	tt.Key(0, ui.KeyTab)
	tt.Compose("3", 1)
	if r.want(t, "composing", "12", 0); !tt.HasExactText("3") {
		t.Fatalf("composition does not show: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace) // the input method's, while composing
	r.want(t, "Backspace during composition", "12", 0)
	tt.Type("3")
	r.want(t, "commit", "123", 1)
	if tt.HasExactText("3") {
		t.Fatal("the composition stays after its commit")
	}
	r.off.Set(true)
	tt.Frame()
	tt.Type("4")
	keys(tt, ui.KeyBackspace, ui.KeyEnter)
	if r.want(t, "disabled", "123", 1); r.submits != 0 {
		t.Fatal("disabled field submitted")
	}
}

// TestMaskedInputKeepsCharactersInTheirSlots edits in the middle, where v0.8.3 moved a digit to a letter's slot and panicked.
func TestMaskedInputKeepsCharactersInTheirSlots(t *testing.T) {
	tt, r := maskedTester(t, "aa-9999", "AB12")
	tt.Key(0, ui.KeyTab)
	keys(tt, ui.KeyHome, ui.KeyDelete)
	tt.Type("C")
	r.want(t, "Delete and a letter at the start", "AB12", 0)
	keys(tt, ui.KeyRight, ui.KeyRight, ui.KeyDelete)
	r.want(t, "Delete of the first digit", "AB2", 1)
}

func TestMaskedInputFollowsTheCaller(t *testing.T) {
	tt, r := maskedTester(t, "999-999", "123")
	tt.Key(0, ui.KeyTab)
	before := picture(t, tt)
	r.value.Set("9")
	tt.Frame()
	if got := access(t, tt, "Phone").Description; got != "9__-___" || bytes.Equal(before, picture(t, tt)) {
		t.Fatalf("after the caller's value: %q", got)
	}
	r.value.Set("987")
	tt.Type("6")
	r.want(t, "typing after the caller shortened the value", "9687", 1)
	r.value.Set("")
	r.mask.Set("aa")
	if tt.Frame(); access(t, tt, "Phone").Description != "__" {
		t.Fatalf("after another mask: %q", access(t, tt, "Phone").Description)
	}
	if tt.Type("1x"); r.value.Peek() != "x" {
		t.Fatalf("typed %q into the new mask", r.value.Peek())
	}
}

// TestMaskedInputCaretStandsBeforeTheNextSlot reads the place told to input methods.
func TestMaskedInputCaretStandsBeforeTheNextSlot(t *testing.T) {
	tt, r := maskedTester(t, "(999) 999-9999", "555")
	tt.Key(0, ui.KeyTab)
	var style s.Attr
	ui.Render(func() { style = s.Of(s.Font(ui.Untrack(ui.Current().Theme).Font), s.FontSize(theme.BodySize)) }, 10, 10, 1)
	wide := func(text string) float32 { return ui.ShapeText(text, style, 0).Width }
	at := func() float32 { return float32(tt.TextInputState().Caret.X) }
	end := at()
	keys(tt, ui.KeyHome)
	// A space that ends a text has no width of its own.
	want := wide("(555) |") - wide("|") - wide("(")
	if got := end - at(); got < want-1.5 || got > want+1.5 {
		t.Fatalf("from the first to the fourth slot %v, want %v", got, want)
	}
	r.want(t, "moving", "555", 0)
}

// TestMaskedInputTextStaysAsTheCaretMoves has a space of the mask end the part before the caret, then the part after it.
func TestMaskedInputTextStaysAsTheCaretMoves(t *testing.T) {
	tt := open(t, 300, 120, func() {
		MaskedInput(ui.NewSignal("4111"), MaskedInputOptions{Mask: fixed("9999 9999"), Label: "Card"})
		Button("Next", func() {}, ButtonOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	before := picture(t, tt)
	tt.Key(ui.Shift, ui.KeyTab)
	if !access(t, tt, "Card").Focused {
		t.Fatal("the field has no focus")
	}
	if h := tt.TextInputState().Caret.H; h <= 0 {
		t.Fatalf("caret height %v", h)
	}
	keys(tt, ui.KeyLeft, ui.KeyLeft, ui.KeyTab)
	if !bytes.Equal(before, picture(t, tt)) {
		t.Error("the text moved with the caret")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if tt.Key(0, ui.KeyHome); tt.TextInputState().Caret.H <= 0 {
		t.Error("the caret before the first slot has no height")
	}
}

func TestMaskedInputRejects(t *testing.T) {
	for name, tc := range map[string][3]string{
		"no slots":   {"---", "", "mujica: MaskedInput Mask has no slots"},
		"no mask":    {"", "", "mujica: MaskedInput Mask has no slots"},
		"too long":   {"99", "123", "mujica: MaskedInput value is longer than its Mask"},
		"wrong kind": {"99", "1a", "mujica: MaskedInput value does not fit its Mask"},
	} {
		t.Run(name, func(t *testing.T) {
			panics(t, tc[2], func() { MaskedInput(ui.NewSignal(tc[1]), MaskedInputOptions{Mask: fixed(tc[0])}) })
		})
	}
	panics(t, "mujica: MaskedInput Mask has no slots", func() { MaskedInput(ui.NewSignal(""), MaskedInputOptions{}) })
	panics(t, "mujica: MaskedInput needs a value", func() { MaskedInput(nil, MaskedInputOptions{Mask: fixed("9")}) })
	tt, r := maskedTester(t, "99", "")
	panicsLater(t, tt, "mujica: MaskedInput value does not fit its Mask", func() { r.value.Set("a") })
}

func TestMaskedInputError(t *testing.T) {
	problem := ui.NewSignal("")
	tt := open(t, 300, 120, func() {
		MaskedInput(ui.NewSignal(""), MaskedInputOptions{Mask: fixed("99"), Label: "Code", Error: problem.Get})
	})
	if access(t, tt, "Code").Invalid {
		t.Fatal("invalid without an error")
	}
	problem.Set("Too short")
	if tt.Frame(); !access(t, tt, "Code").Invalid || !tt.HasText("Too short") {
		t.Fatalf("the error does not show: %q", tt.Texts())
	}
}

func TestMaskedInputSnapshot(t *testing.T) {
	snapshot(t, "masked_input", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			for _, f := range []struct {
				value, mask string
				width       float32
				off         bool
			}{{"5551234", "(999) 999-9999", 160, false}, {"", "99/99/9999", 130, false}, {"4111111111111111", "9999 9999 9999 9999", 190, true}} {
				root, _ := MaskedInput(ui.NewSignal(f.value), MaskedInputOptions{Mask: fixed(f.mask)})
				root.Style(s.Width(f.width)).Disabled(f.off)
			}
		})
	})
}
