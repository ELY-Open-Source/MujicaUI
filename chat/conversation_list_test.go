package chat

import (
	"bytes"
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// conversationListView shows a list of items, 560 DIPs high.
func conversationListView(selected *ui.Signal[string], items []ChatConversation, opts ConversationListOptions) ui.Element {
	opts.Now = chatNow
	e := ConversationList(selected, items, opts, nil)
	e.Style(s.Height(560))
	return e
}

func TestConversationListGroups(t *testing.T) {
	items := chatConversations()
	tt := chatTester(400, 600, func() { conversationListView(ui.NewSignal(""), items, ConversationListOptions{}) })
	want := []string{"Pinned", "Royal letters", "Today", "Garden maze", "Court etiquette notes", "Yesterday",
		"Ballroom seating plan", "Previous 7 days", "Harpsichord repair", "Older", "Coronation menu"}
	// The first header sticks and is painted last, so the order is read off the places.
	var got []string
	for _, text := range tt.Texts() {
		if slices.Contains(want, text) && !slices.Contains(got, text) {
			got = append(got, text)
		}
	}
	y := func(text string) float32 { r, _ := tt.Find(text); return r.Y }
	slices.SortStableFunc(got, func(a, b string) int { return cmp.Compare(y(a), y(b)) })
	if !slices.Equal(got, want) {
		t.Fatalf("rows %q", got)
	}
}

func TestConversationListSelectAndKeys(t *testing.T) {
	selected := ui.NewSignal("")
	items := chatConversations()
	changes, opened := 0, 0
	tt := chatTester(400, 600, func() {
		conversationListView(selected, items, ConversationListOptions{Label: "History", OnSubmit: func(string) { opened++ }}).
			OnChange(func() { changes++ })
	})
	if err := tt.Click("Garden maze"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "f" || changes != 1 {
		t.Fatalf("selected %q changes %d", selected.Peek(), changes)
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "a" {
		t.Fatalf("Down chose %q", selected.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "b" {
		t.Fatalf("Down over a header chose %q", selected.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if opened != 1 {
		t.Fatalf("Enter opened %d", opened)
	}
	before := encode(t, tt.Image())
	selected.Set("d")
	tt.Advance(time.Second)
	if string(before) == string(encode(t, tt.Image())) || changes != 3 {
		t.Fatalf("set from outside: no new look, or changes %d", changes)
	}
}

func TestConversationListDisabled(t *testing.T) {
	selected := ui.NewSignal("")
	tt := chatTester(400, 600, func() {
		conversationListView(selected, chatConversations(), ConversationListOptions{}).Disabled(func() bool { return true })
	})
	_ = tt.Click("Garden maze")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "" {
		t.Fatalf("disabled list chose %q", selected.Peek())
	}
}

func TestConversationListVirtualizesAndGroupsOnce(t *testing.T) {
	items := make([]ChatConversation, 100000)
	for i := range items {
		items[i] = ChatConversation{ID: fmt.Sprint(i), Title: fmt.Sprintf("Conversation %d", i), Updated: chatNow.Add(-time.Duration(i) * time.Minute)}
	}
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	tt := chatTester(400, 600, func() { conversationListView(ui.NewSignal(""), items, ConversationListOptions{}) })
	if n := len(tt.Texts()); n > 80 {
		t.Fatalf("built %d texts for 100000 conversations", n)
	}
	// Frames that bring no new data regroup nothing.
	tt.Frame()
	if n := strings.Count(log.String(), "conversation_list regroup"); n != 1 {
		t.Fatalf("regrouped %d times without a data change", n)
	}
	// Today, Yesterday, Previous 7 days and Older head the rows.
	if rows := conversationListPlanRows(items, core.DateOf(chatNow)); len(rows) != len(items)+4 {
		t.Fatalf("%d rows", len(rows))
	}
}

func TestConversationListSnapshot(t *testing.T) {
	items := chatConversations()
	snapshot(t, "conversation_list", 360, 420, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ConversationList(ui.NewSignal("b"), items, ConversationListOptions{Now: chatNow, Label: "History"}, nil).Style(s.Height(380))
		})
	})
}
