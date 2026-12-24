package chat

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func promptTemplates() []PromptTemplate {
	return []PromptTemplate{
		{ID: "t1", Category: "Letters", Title: "Invitation", Body: "Write an invitation to {{guest}} for the {{event}}."},
		{ID: "t2", Category: "Music", Title: "Recital program", Body: "List pieces for a {{ instrument }} recital, then thank {{guest}}."},
		{ID: "t3", Category: "Letters", Title: "Thank-you note", Body: "Thank the hosts."},
	}
}

func TestPromptLibraryVariables(t *testing.T) {
	if got := PromptLibraryVariables("{{a}} and {{ b }} and {{a}}"); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("variables %q", got)
	}
	if got := PromptLibraryFill("Hi {{ name }}, {{x}}!", map[string]string{"name": "Ann"}); got != "Hi Ann, !" {
		t.Fatalf("fill %q", got)
	}
}

func TestPromptLibraryBrowseFillInsert(t *testing.T) {
	var st PromptLibraryState
	templates := promptTemplates()
	inserted, changes := "", 0
	tt := chatTester(940, 520, func() {
		PromptLibrary(&st, templates, func(text string) { inserted = text }, PromptLibraryOptions{Label: "Prompts"}).OnChange(func() { changes++ })
	})
	_ = tt.Click("Music")
	if tt.HasText("Invitation") || !tt.HasText("Recital program") {
		t.Fatalf("category filter: %q", tt.Texts())
	}
	_ = tt.Click("All")
	_ = tt.Click("Search prompts")
	tt.Type("thank")
	if tt.HasText("Invitation") || !tt.HasText("Thank-you note") || !tt.HasText("Recital program") {
		t.Fatalf("search covers titles and bodies: %q", tt.Texts())
	}
	_ = tt.Click("Recital program")
	if !tt.HasText("[instrument]") {
		t.Fatal("placeholder not previewed")
	}
	_ = tt.Click("Insert")
	if inserted != "" {
		t.Fatal("inserted with empty variables")
	}
	// Each variable's field sits under its label.
	for _, f := range [][2]string{{"instrument", "harp"}, {"guest", "the duke"}} {
		r, _ := tt.Find(f[0])
		tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 18})
		tt.Type(f[1])
	}
	_ = tt.Click("Insert")
	if inserted != "List pieces for a harp recital, then thank the duke." {
		t.Fatalf("inserted %q", inserted)
	}
	if changes == 0 {
		t.Fatal("no OnChange for the user's edits")
	}
}

func TestPromptLibraryKeyboardAndDisabled(t *testing.T) {
	var st PromptLibraryState
	tt := chatTester(940, 520, func() { PromptLibrary(&st, promptTemplates(), func(string) {}, PromptLibraryOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if st.Category.Peek() != "Letters" {
		t.Fatalf("keys chose category %q", st.Category.Peek())
	}
	var d PromptLibraryState
	tt = chatTester(940, 520, func() { PromptLibrary(&d, promptTemplates(), func(string) {}, PromptLibraryOptions{}).Disabled(true) })
	_ = tt.Click("Invitation")
	_ = tt.Click("Music")
	if d.Selected.Peek() != "" || d.Category.Peek() != "" {
		t.Fatalf("disabled library chose %q %q", d.Selected.Peek(), d.Category.Peek())
	}
}

func TestPromptLibraryFollowsOutsideSet(t *testing.T) {
	var st PromptLibraryState
	changes := 0
	tt := chatTester(940, 520, func() {
		PromptLibrary(&st, promptTemplates(), func(string) {}, PromptLibraryOptions{}).OnChange(func() { changes++ })
	})
	st.Query.Set("invit")
	tt.Frame()
	if _, ok := tt.Find("Invitation"); !ok || tt.HasText("Thank-you note") || changes != 0 {
		t.Fatalf("changes %d texts %q", changes, tt.Texts())
	}
}

func TestPromptLibraryFillsNilValues(t *testing.T) {
	st := PromptLibraryState{Selected: ui.NewSignal("t1"), Values: ui.NewSignalFunc(map[string]string(nil), nil)}
	tt := chatTester(940, 520, func() { PromptLibrary(&st, promptTemplates(), func(string) {}, PromptLibraryOptions{}) })
	r, _ := tt.Find("guest")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 18})
	tt.Type("Ann")
	if got := st.Values.Peek()["guest"]; got != "Ann" {
		t.Fatalf("guest %q", got)
	}
}

func TestPromptLibrarySnapshot(t *testing.T) {
	snapshot(t, "prompt_library", 900, 360, func() {
		st := &PromptLibraryState{Selected: ui.NewSignal("t1"), Values: ui.NewSignalFunc(map[string]string{"guest": "Lady Ann"}, nil)}
		ui.Column().Style(s.Padding(16)).Children(func() { PromptLibrary(st, promptTemplates(), func(string) {}, PromptLibraryOptions{}) })
	})
}
