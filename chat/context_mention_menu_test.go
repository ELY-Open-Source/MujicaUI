package chat

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mentionSample = []ContextItem{
	{ID: "w1", Label: "Versailles — Wikipedia", Detail: "en.wikipedia.org", Kind: ContextWeb},
	{ID: "f1", Label: "guests.csv", Detail: "~/ball", Kind: ContextFile},
	{ID: "d1", Label: "Protocol", Detail: "Notion", Kind: ContextDoc},
	{ID: "f2", Label: "seating.xlsx", Detail: "~/ball", Kind: ContextFile},
}

// contextMentionTester supplies filtered results as each query opens or changes.
type contextMentionTester struct {
	text    *ui.Signal[string]
	items   *ui.Signal[[]ContextItem]
	loading *ui.Signal[bool]
	chosen  []string
	changes int
	queries []string
}

func newMentionTester(items []ContextItem) *contextMentionTester {
	return &contextMentionTester{text: ui.NewSignal(""), items: ui.NewSignalFunc(items, nil), loading: ui.NewSignal(false)}
}

func (m *contextMentionTester) view() {
	ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
		p, in := PromptComposer(m.text, func() {}, PromptComposerOptions{Label: "Prompt"})
		p.OnChange(func() { m.changes++ })
		ContextMentionMenu(p, in, m.text, m.items, func(it ContextItem) { m.chosen = append(m.chosen, it.ID) },
			ContextMentionOptions{Loading: m.loading.Get, OnQuery: func(q string) {
				m.queries = append(m.queries, q)
				var found []ContextItem
				for _, it := range mentionSample {
					if strings.Contains(strings.ToLower(it.Label), strings.ToLower(q)) {
						found = append(found, it)
					}
				}
				m.items.Set(found)
			}})
	})
}

func TestContextMentionMenuGroupsAndChooses(t *testing.T) {
	m := newMentionTester(nil)
	tt := open(t, 600, 500, m.view)
	_ = tt.Click("Prompt")
	tt.Type("Read @")
	tt.Frame()
	files, _ := tt.Find("Files")
	docs, _ := tt.Find("Documents")
	web, ok := tt.Find("Web pages")
	if !ok || !(files.Y < docs.Y && docs.Y < web.Y) {
		t.Fatalf("groups not in file, doc, web order: %q", tt.Texts())
	}
	tt.Type("s")
	tt.Frame()
	if len(m.queries) < 2 || m.queries[len(m.queries)-1] != "s" {
		t.Fatalf("queries %q", m.queries)
	}
	typed := m.changes
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if m.changes != typed+1 {
		t.Fatalf("choosing ran OnChange %d times", m.changes-typed)
	}
	if len(m.chosen) != 1 || m.text.Peek() != "Read " {
		t.Fatalf("chosen %v text %q", m.chosen, m.text.Peek())
	}
}

func TestContextMentionMenuOnlyAfterSpaceAndLoading(t *testing.T) {
	m := newMentionTester(nil)
	m.loading.Set(true)
	tt := open(t, 600, 500, m.view)
	_ = tt.Click("Prompt")
	tt.Type("mail@host")
	if tt.HasText("Files") || len(m.queries) != 0 {
		t.Fatal("an @ inside a word opened the menu")
	}
	tt.Type(" @x")
	m.items.Set(nil)
	tt.Frame()
	if !tt.HasText("Searching…") {
		t.Fatalf("loading state missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(m.chosen) != 0 {
		t.Fatal("Enter chose from an empty list")
	}
}

func TestContextMentionMenuBadItem(t *testing.T) {
	m := newMentionTester([]ContextItem{{Label: "x"}})
	mustPanic(t, "mujica: ContextItem needs ID and Label", func() { render(m.view) })
}

func TestContextMentionMenuSnapshot(t *testing.T) {
	m := newMentionTester(mentionSample)
	snapshotAfter(t, "context_mention_menu", 560, 420, m.view, func(tt *ui.Tester) {
		m.text.Set("")
		tt.Frame()
		_ = tt.Click("Prompt")
		tt.Type("Compare @")
		tt.Frame()
	})
}

func TestContextMentionMenuAsyncFirstChoiceAndDisabledQuery(t *testing.T) {
	text, off := ui.NewSignal("@"), ui.NewSignal(false)
	items := ui.NewSignalFunc([]ContextItem(nil), nil)
	picked, queries := "", 0
	tt := open(t, 400, 300, func() {
		p, in := PromptComposer(text, func() {}, PromptComposerOptions{Label: "Prompt"})
		p.Disabled(off.Get)
		ContextMentionMenu(p, in, text, items, func(it ContextItem) { picked = it.ID },
			ContextMentionOptions{Loading: func() bool { return len(items.Get()) == 0 }, OnQuery: func(string) { queries++ }})
	})
	_ = tt.Click("Prompt")
	items.Set([]ContextItem{{ID: "first", Label: "First", Kind: ContextDoc}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if picked != "first" || text.Peek() != "" {
		t.Errorf("async first choice: %q text %q", picked, text.Peek())
	}
	off.Set(true)
	text.Set("@other")
	before := queries
	tt.Frame()
	if queries != before {
		t.Errorf("disabled menu issued %d queries", queries-before)
	}
}
