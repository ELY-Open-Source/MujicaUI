package code

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func completionSample() []Completion {
	return []Completion{
		{ID: "seal", Label: "Seal", Kind: SymbolMethod, Detail: "func(d Decree) error", Doc: "Seal stamps a decree."},
		{ID: "search", Label: "Search", Kind: SymbolFunction, Detail: "func(q string) []Decree"},
		{ID: "season", Label: "Season", Kind: SymbolConstant, Detail: "= 4"},
	}
}

type completionProbe struct {
	text     *ui.Signal[string]
	open     *ui.Signal[bool]
	chosen   *ui.Signal[string]
	disabled bool
	accepted []string
}

func newCompletionProbe(text string, shown, disabled bool) *completionProbe {
	return &completionProbe{text: ui.NewSignal(text), open: ui.NewSignal(shown), chosen: ui.NewSignal(""), disabled: disabled}
}

func (p *completionProbe) view() {
	ui.Column().Style(s.Padding(16)).Children(func() {
		root, in := input.TextInput(p.text, input.TextInputOptions{Label: "Code"})
		root.OnChange(func() { p.open.Set(strings.HasPrefix(strings.ToLower(p.text.Peek()), "se")) })
		CompletionMenu(in, p.open, completionSample(), p.chosen, func(it Completion) {
			p.accepted = append(p.accepted, it.Label)
			p.text.Set(it.Label)
		}, CompletionMenuOptions{Disabled: func() bool { return p.disabled }})
	})
}

func TestCompletionMenuKeys(t *testing.T) {
	p := newCompletionProbe("", false, false)
	tt := open(t, 480, 400, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Type("se")
	if !p.open.Peek() || !tt.HasText("Seal") || !tt.HasText("Seal stamps a decree.") {
		t.Fatalf("menu did not open: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if p.chosen.Peek() != "seal" {
		t.Fatalf("Down wrapped to %q, want seal", p.chosen.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyTab)
	if len(p.accepted) != 1 || p.accepted[0] != "Season" || p.open.Peek() {
		t.Fatalf("accepted %v open %v", p.accepted, p.open.Peek())
	}
	if !tt.Focused("Code") {
		t.Fatal("accepting moved the focus away from the editor")
	}
}

func TestCompletionMenuEnterClickEscape(t *testing.T) {
	p := newCompletionProbe("", false, false)
	tt := open(t, 480, 400, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Type("se")
	tt.Key(0, ui.KeyEnter)
	if len(p.accepted) != 1 || p.accepted[0] != "Seal" {
		t.Fatalf("Enter accepted %v", p.accepted)
	}
	p.open.Set(true)
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if len(p.accepted) != 2 || p.accepted[1] != "Search" {
		t.Fatalf("click accepted %v", p.accepted)
	}
	p.open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if p.open.Peek() || len(p.accepted) != 2 {
		t.Fatalf("Escape: open %v accepted %v", p.open.Peek(), p.accepted)
	}
}

func TestCompletionMenuDisabledClosed(t *testing.T) {
	p := newCompletionProbe("", true, true)
	tt := open(t, 480, 400, p.view)
	if p.open.Peek() || tt.HasText("Search") {
		t.Fatal("disabled menu shows")
	}
}

func TestCompletionMenuFollowsTheApp(t *testing.T) {
	p := newCompletionProbe("se", true, false)
	tt := open(t, 480, 400, p.view)
	if p.chosen.Peek() != "seal" {
		t.Fatalf("first highlight %q", p.chosen.Peek())
	}
	p.chosen.Set("season")
	tt.Frame()
	if tt.HasText("Seal stamps a decree.") {
		t.Fatal("the doc stayed on the old highlight")
	}
}

func TestCompletionMenuSnapshot(t *testing.T) {
	p := newCompletionProbe("se", true, false)
	snapshot(t, "completion_menu", 420, 260, p.view)
}
