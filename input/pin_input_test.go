package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type pinInputProbe struct {
	value              *ui.Signal[string]
	off                *ui.Signal[bool]
	changes, completes int
	// seen is the value OnComplete found.
	seen string
}

func newPinInputProbe(value string) *pinInputProbe {
	return &pinInputProbe{value: ui.NewSignal(value), off: ui.NewSignal(false)}
}

func (p *pinInputProbe) open(t *testing.T, opts PinInputOptions) *ui.Tester {
	t.Helper()
	opts.OnComplete = func() {
		p.completes++
		p.seen = p.value.Peek()
	}
	return open(t, 480, 120, func() {
		PinInput(p.value, opts).OnChange(func() { p.changes++ }).Disabled(p.off)
	})
}

func TestPinInputTypingAndBackspace(t *testing.T) {
	p := newPinInputProbe("")
	tt := p.open(t, PinInputOptions{Length: 4, Label: "Code"})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Code") {
		t.Fatal("not focusable")
	}
	tt.Type("0")
	tt.Type("a")
	if p.value.Peek() != "0" || p.changes != 1 {
		t.Fatalf("a letter: value %q changes %d", p.value.Peek(), p.changes)
	}
	tt.Type("07")
	if p.value.Peek() != "007" || p.completes != 0 {
		t.Fatalf("value %q completes %d", p.value.Peek(), p.completes)
	}
	tt.Type("9")
	tt.Type("5")
	if p.value.Peek() != "0079" || p.completes != 1 || p.seen != "0079" || p.changes != 3 {
		t.Fatalf("full: value %q completes %d with %q changes %d", p.value.Peek(), p.completes, p.seen, p.changes)
	}
	keys(tt, ui.KeyBackspace, ui.KeyBackspace)
	if p.value.Peek() != "00" || p.changes != 5 {
		t.Fatalf("backspace: %q changes %d", p.value.Peek(), p.changes)
	}
	tt.Type("12")
	if p.value.Peek() != "0012" || p.completes != 2 {
		t.Fatalf("refill: %q completes %d", p.value.Peek(), p.completes)
	}
	for range 5 {
		tt.Key(0, ui.KeyBackspace)
	}
	if p.value.Peek() != "" || p.changes != 10 {
		t.Fatalf("emptied: %q changes %d", p.value.Peek(), p.changes)
	}
}

func TestPinInputPasteAndCompose(t *testing.T) {
	p := newPinInputProbe("1")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	tt.SetClipboard(" 012-345 9")
	tt.Command("paste")
	if p.value.Peek() != "012345" || p.completes != 1 || p.changes != 1 {
		t.Fatalf("paste: %q completes %d changes %d", p.value.Peek(), p.completes, p.changes)
	}
	// One full code pasted over another fills no last cell.
	tt.SetClipboard("543210")
	tt.Command("paste")
	if p.value.Peek() != "543210" || p.completes != 1 || p.changes != 2 {
		t.Fatalf("paste over a full code: %q completes %d changes %d", p.value.Peek(), p.completes, p.changes)
	}
	tt.SetClipboard("012345")
	tt.Command("paste")
	tt.Key(0, ui.KeyBackspace)
	tt.Compose("4", 1)
	if p.value.Peek() != "01234" || !tt.HasExactText("4") {
		t.Fatalf("compose committed early: %q", p.value.Peek())
	}
	tt.Type("8")
	if p.value.Peek() != "012348" {
		t.Fatalf("commit: %q", p.value.Peek())
	}
}

func TestPinInputPasteKey(t *testing.T) {
	p := newPinInputProbe("")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	tt.SetClipboard("4-2")
	tt.Key(ui.Cmd, ui.KeyV)
	if p.value.Peek() != "42" || p.changes != 1 || p.completes != 0 {
		t.Fatalf("paste key: %q changes %d completes %d", p.value.Peek(), p.changes, p.completes)
	}
}

func TestPinInputShowsTheComposition(t *testing.T) {
	p := newPinInputProbe("12")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	tt.Compose("7", 1)
	if !tt.HasExactText("7") || p.value.Peek() != "12" {
		t.Fatalf("composing: texts %q value %q", tt.Texts(), p.value.Peek())
	}
	tt.Compose("", 0)
	if tt.HasExactText("7") {
		t.Fatalf("canceled composition still shows: %q", tt.Texts())
	}
	tt.Compose("7", 1)
	p.off.Set(true)
	tt.Frame()
	p.off.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Code") || tt.HasExactText("7") || p.value.Peek() != "12" {
		t.Fatalf("turning off kept the composition: %q value %q", tt.Texts(), p.value.Peek())
	}
}

func TestPinInputCandidatesFollowTheCell(t *testing.T) {
	p := newPinInputProbe("")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	r := access(t, tt, "Code").Bounds
	first, ok := tt.TextCaret()
	if !ok || first.X != r.X || first.H != r.H {
		t.Fatalf("caret at %v, %v, want the first cell of %v", first, ok, r)
	}
	tt.Type("12")
	if third, _ := tt.TextCaret(); third.X <= first.X+first.W || third.W != first.W {
		t.Fatalf("caret at %v after two digits, the first cell is %v", third, first)
	}
}

func TestPinInputDisabled(t *testing.T) {
	p := newPinInputProbe("12")
	p.off.Set(true)
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	tt.Type("3")
	if tt.Focused("Code") || p.value.Peek() != "12" {
		t.Fatalf("disabled took input: %q", p.value.Peek())
	}
}

func TestPinInputDisabledAfterFocus(t *testing.T) {
	p := newPinInputProbe("12")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	tt.Key(0, ui.KeyTab)
	p.off.Set(true)
	tt.Type("3")
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if p.value.Peek() != "12" || p.changes != 0 {
		t.Fatalf("value %q changes %d", p.value.Peek(), p.changes)
	}
}

func TestPinInputFollows(t *testing.T) {
	p, bad := newPinInputProbe("12"), ui.NewSignal(false)
	tt := p.open(t, PinInputOptions{Label: "Code", Invalid: bad.Get})
	if got := access(t, tt, "Code").Description; got != "2 of 6 digits entered" {
		t.Fatalf("described as %q", got)
	}
	plain := picture(t, tt)
	p.value.Set("987")
	tt.Frame()
	if got := access(t, tt, "Code").Description; got != "3 of 6 digits entered" || !tt.HasExactText("9") || p.changes != 0 {
		t.Fatalf("set from outside: described as %q, texts %q, %d changes", got, tt.Texts(), p.changes)
	}
	p.value.Set("12")
	bad.Set(true)
	tt.Frame()
	if bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("invalid does not show")
	}
	bad.Set(false)
	tt.Frame()
	if !bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("valid again looks different")
	}
}

// The ring and the caret stand in the cell the next digit goes to.
func TestPinInputFocusMovesWithTheCode(t *testing.T) {
	p := newPinInputProbe("")
	tt := p.open(t, PinInputOptions{Label: "Code"})
	bare := picture(t, tt)
	tt.Key(0, ui.KeyTab)
	first := picture(t, tt)
	p.value.Set("1")
	tt.Frame()
	second := picture(t, tt)
	p.value.Set("")
	tt.Frame()
	if back := picture(t, tt); bytes.Equal(bare, first) || bytes.Equal(first, second) || !bytes.Equal(first, back) {
		t.Fatal("the focus does not follow the value")
	}
	p.off.Set(true)
	tt.Frame()
	p.off.Set(false)
	tt.Frame()
	if !bytes.Equal(bare, picture(t, tt)) {
		t.Fatal("the ring stays after the focus left")
	}
}

func TestPinInputRejectsBadValue(t *testing.T) {
	panics(t, `mujica: PinInput "Code" requires non-nil value signal`, func() { PinInput(nil, PinInputOptions{Label: "Code"}) })
	const letters, long = `mujica: PinInput value "12a" does not fit 6 digits`, `mujica: PinInput value "12345" does not fit 4 digits`
	panics(t, letters, func() { PinInput(ui.NewSignal("12a"), PinInputOptions{}) })
	panics(t, long, func() { PinInput(ui.NewSignal("12345"), PinInputOptions{Length: 4}) })
	panics(t, `mujica: PinInput value "" does not fit -1 digits`, func() { PinInput(ui.NewSignal(""), PinInputOptions{Length: -1}) })
	p := newPinInputProbe("12")
	panicsLater(t, p.open(t, PinInputOptions{}), letters, func() { p.value.Set("12a") })
}

func TestPinInputSnapshot(t *testing.T) {
	snapshot(t, "pin_input", 420, 150, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			PinInput(ui.NewSignal("0420"), PinInputOptions{})
			PinInput(ui.NewSignal("13"), PinInputOptions{Length: 4, Invalid: fixed(true)})
		})
	})
}
