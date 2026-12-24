package chat

import (
	"fmt"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var slashCommandsSample = []SlashCommand{
	{Name: "summarize", Description: "Summarize the thread"},
	{Name: "search", Description: "Search the web"},
	{Name: "translate", Description: "Translate to French"},
}

// slashTester records command choices and prompt submissions.
type slashTester struct {
	text           *ui.Signal[string]
	chosen         []string
	sends, changes int
	off            bool
}

func newSlashTester(text string) *slashTester { return &slashTester{text: ui.NewSignal(text)} }

func (s *slashTester) view() {
	ui.Column().Style(st.Height(st.Fill), st.Justify(st.End), st.Padding(16)).Children(func() {
		p, in := PromptComposer(s.text, func() { s.sends++ }, PromptComposerOptions{Label: "Prompt"})
		p.Disabled(s.off).OnChange(func() { s.changes++ })
		SlashCommandMenu(p, in, s.text, slashCommandsSample, func(cmd SlashCommand) { s.chosen = append(s.chosen, cmd.Name) })
	})
}

func TestSlashCommandMenuFilterAndKeys(t *testing.T) {
	s := newSlashTester("")
	tt := open(t, 500, 400, s.view)
	_ = tt.Click("Prompt")
	tt.Type("/s")
	sr, _ := tt.Find("Search the web")
	tr, ok := tt.Find("Translate to French")
	if !ok || !tt.HasText("/summarize") || tr.Y <= sr.Y {
		t.Fatalf("filter /s does not list prefix matches first: %q", tt.Texts())
	}
	tt.Type("e")
	if tt.HasText("/summarize") || !tt.HasText("/search") {
		t.Fatalf("filter /se: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.text.Peek() != "/search " || len(s.chosen) != 1 || s.chosen[0] != "search" || s.sends != 0 {
		t.Fatalf("Enter: text %q chosen %v sends %d", s.text.Peek(), s.chosen, s.sends)
	}
	if s.changes == 0 {
		t.Fatal("no OnChange for the choice")
	}
	if tt.HasText("/summarize") {
		t.Fatal("menu stays open after choosing")
	}
}

func TestSlashCommandMenuTabCompletesAndEscapeCloses(t *testing.T) {
	s := newSlashTester("")
	tt := open(t, 500, 400, s.view)
	_ = tt.Click("Prompt")
	tt.Type("/tr")
	tt.Key(0, ui.KeyTab)
	if s.text.Peek() != "/translate " || len(s.chosen) != 0 {
		t.Fatalf("Tab: text %q chosen %v", s.text.Peek(), s.chosen)
	}
	s.text.Set("")
	tt.Frame()
	tt.Type("/")
	if !tt.HasText("/summarize") {
		t.Fatal("menu did not open on /")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("/summarize") {
		t.Fatal("Escape did not close the menu")
	}
	tt.Type("t")
	if !tt.HasText("/translate") {
		t.Fatal("menu did not reopen as the filter changed")
	}
}

func TestSlashCommandMenuClickAndEmpty(t *testing.T) {
	s := newSlashTester("")
	tt := open(t, 500, 400, s.view)
	_ = tt.Click("Prompt")
	tt.Type("/zz")
	if !tt.HasText("No matching commands") {
		t.Fatalf("empty state: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if err := tt.Click("/translate"); err != nil {
		t.Fatal(err)
	}
	if len(s.chosen) != 1 || s.chosen[0] != "translate" || !tt.Focused("Prompt") {
		t.Fatalf("click chose %v, composer focused %v", s.chosen, tt.Focused("Prompt"))
	}
}

func TestSlashCommandMenuDisabledComposer(t *testing.T) {
	s := newSlashTester("/s")
	s.off = true
	tt := open(t, 500, 400, s.view)
	_ = tt.Click("Prompt")
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("/search") || len(s.chosen) != 0 {
		t.Fatal("disabled composer shows or uses the menu")
	}
}

func TestSlashCommandMenuSnapshot(t *testing.T) {
	snapshotAfter(t, "slash_command_menu", 520, 360, newSlashTester("").view, func(tt *ui.Tester) {
		_ = tt.Click("Prompt")
		tt.Type("/")
		tt.Key(0, ui.KeyDown)
	})
}

func TestSlashCommandMenuNarrowAndLargeData(t *testing.T) {
	cmds := make([]SlashCommand, 100000)
	for i := range cmds {
		cmds[i] = SlashCommand{Name: fmt.Sprintf("cmd%d", i)}
	}
	text := ui.NewSignal("/")
	tt := open(t, 180, 120, func() {
		p, in := PromptComposer(text, func() {}, PromptComposerOptions{Label: "Prompt"})
		SlashCommandMenu(p, in, text, cmds, func(SlashCommand) {})
	})
	_ = tt.Click("Prompt")
	tt.Frame()
	b, shown := tt.Find("Commands")
	if !shown {
		t.Fatal("menu missing")
	}
	if b.X < 0 || b.Y < 0 || b.X+b.W > 180 || b.Y+b.H > 120 {
		t.Errorf("popup outside window: %v", b)
	}
	if n := len(tt.Texts()); n > 150 {
		t.Errorf("built %d labels for 100000 commands, want <= 150", n)
	}
}

func TestSlashCommandMenuReopensAfterTriggerRemoved(t *testing.T) {
	s := newSlashTester("")
	tt := open(t, 500, 400, s.view)
	_ = tt.Click("Prompt")
	tt.Type("/")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("/")
	if !tt.HasText("/summarize") {
		t.Fatal("retyped slash stayed dismissed")
	}
}

func TestSlashCommandMenuQueryRevealsHighlight(t *testing.T) {
	commands := make([]SlashCommand, 100)
	for i := range commands {
		commands[i] = SlashCommand{Name: fmt.Sprintf("cmd%03d", i)}
	}
	text := ui.NewSignal("/")
	tt := open(t, 500, 400, func() {
		ui.Column().Style(st.Height(st.Fill), st.Justify(st.End)).Children(func() {
			p, in := PromptComposer(text, func() {}, PromptComposerOptions{Label: "Prompt"})
			SlashCommandMenu(p, in, text, commands, func(SlashCommand) {})
		})
	})
	_ = tt.Click("Prompt")
	tt.Scroll(ui.Point{X: 100, Y: 150}, 0, 1500)
	tt.Type("c")
	b, ok := tt.Find("/cmd000")
	if !ok || b.H == 0 || b.Y < 0 || b.Y+b.H > 400 {
		t.Fatalf("highlight outside view: %v found %v", b, ok)
	}
}
