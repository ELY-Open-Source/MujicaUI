package chat

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// chatSearchBackend answers each query change, as an async caller does.
type chatSearchBackend struct {
	query   *ui.Signal[string]
	hits    *ui.Signal[[]ConversationSearchHit]
	err     *ui.Signal[string]
	queries []string
	chosen  string
	retries int
}

func newSearchBackend(query string, hits ...ConversationSearchHit) *chatSearchBackend {
	return &chatSearchBackend{query: ui.NewSignal(query), hits: ui.NewSignalFunc(hits, nil), err: ui.NewSignal("")}
}

func (b *chatSearchBackend) answer() {
	b.queries = append(b.queries, b.query.Peek())
	var hits []ConversationSearchHit
	for _, conv := range chatConversations() {
		if strings.Contains(strings.ToLower(conv.Title), strings.ToLower(b.query.Peek())) {
			hits = append(hits, ConversationSearchHit{ID: conv.ID, Title: conv.Title, Snippet: "about " + conv.Title})
		}
	}
	b.hits.Set(hits)
}

func (b *chatSearchBackend) view(label string, off bool) func() {
	return func() {
		ConversationSearch(b.query, b.hits, func(id string) { b.chosen = id },
			ConversationSearchOptions{Label: label, Error: b.err.Get, OnRetry: func() { b.retries++ }}).
			Disabled(func() bool { return off }).OnChange(b.answer)
	}
}

func TestConversationSearchAsyncAndChoose(t *testing.T) {
	b := newSearchBackend("")
	tt := chatTester(420, 400, b.view("Search conversations", false))
	tt.Key(0, ui.KeyTab)
	tt.Type("garden")
	tt.Frame()
	if len(b.queries) == 0 || b.queries[len(b.queries)-1] != "garden" {
		t.Fatalf("queries %q", b.queries)
	}
	if !tt.HasText("Garden maze") {
		t.Fatalf("results %q", tt.Texts())
	}
	r, ok := tt.Find("Garden maze") // the list row; its inner clickable row takes the press
	if !ok {
		t.Fatal("no Garden maze row")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if b.chosen != "f" {
		t.Fatalf("chose %q", b.chosen)
	}
}

func TestConversationSearchKeyboard(t *testing.T) {
	b := newSearchBackend("")
	tt := chatTester(420, 400, b.view("Search conversations", false))
	tt.Key(0, ui.KeyTab)
	tt.Type("o")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if hits := b.hits.Peek(); b.chosen == "" || b.chosen != hits[1].ID {
		t.Fatalf("keys chose %q of %v", b.chosen, hits)
	}
}

func TestConversationSearchStates(t *testing.T) {
	b := newSearchBackend("zzz")
	tt := chatTester(420, 400, b.view("", false))
	if !tt.HasText("No conversations match") {
		t.Fatalf("texts %q", tt.Texts())
	}
	b.err.Set("Search is down")
	tt.Frame()
	if !tt.HasText("Search is down") {
		t.Fatal("error missing")
	}
	_ = tt.Click("Retry")
	if b.retries != 1 {
		t.Fatalf("retries %d", b.retries)
	}
	b.err.Set("")
	b.query.Set("seat")
	tt.Frame()
	if !tt.HasText("No conversations match") || len(b.queries) != 0 {
		t.Fatalf("set from outside: %q queries %q", tt.Texts(), b.queries)
	}
}

func TestConversationSearchHighlights(t *testing.T) {
	got := conversationSearchMatches("Ballroom SEATING and seats", "seat")
	if !slices.Equal(got, [][2]int{{9, 13}, {21, 25}}) {
		t.Fatalf("matches %v", got)
	}
	if got := conversationSearchMatches("宫廷礼仪与宫廷音乐", "宫廷"); !slices.Equal(got, [][2]int{{0, 2}, {5, 7}}) {
		t.Fatalf("CJK matches %v", got)
	}
	if conversationSearchMatches("abc", "") != nil {
		t.Fatal("empty query matched")
	}
}

func TestConversationSearchDisabled(t *testing.T) {
	b := newSearchBackend("o", ConversationSearchHit{ID: "x", Title: "Royal"})
	tt := chatTester(420, 400, b.view("", true))
	_ = tt.Click("Royal")
	tt.Key(0, ui.KeyTab)
	tt.Type("q")
	if b.chosen != "" || b.query.Peek() != "o" || len(b.queries) != 0 {
		t.Fatalf("disabled search acted: %q %q %v", b.chosen, b.query.Peek(), b.queries)
	}
}

func TestConversationSearchSnapshot(t *testing.T) {
	snapshot(t, "conversation_search", 420, 260, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ConversationSearch(ui.NewSignal("seat"), []ConversationSearchHit{
				{ID: "b", Title: "Ballroom seating plan", Snippet: "…where to seat the duke…"},
				{ID: "c", Title: "Theatre seats", Snippet: "Box seats for the opera"},
			}, func(string) {}, ConversationSearchOptions{})
		})
	})
}
