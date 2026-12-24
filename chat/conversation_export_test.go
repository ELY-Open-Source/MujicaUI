package chat

import (
	"encoding/json"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestExportConversationFormats(t *testing.T) {
	msgs := chatMessages()
	md := ExportConversation("Banquet", msgs, ExportMarkdown)
	want := "# Banquet\n\n**User** · (2026-10-05 15:20)\n\nHow should guests be seated at the banquet?\n"
	if !strings.HasPrefix(md, want) || !strings.Contains(md, "**Lady Ann**") {
		t.Fatalf("markdown %q", md)
	}
	var doc struct {
		Title    string
		Messages []struct{ Role, Author, Text, Time string }
	}
	if err := json.Unmarshal([]byte(ExportConversation("Banquet", msgs, ExportJSON)), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Banquet" || len(doc.Messages) != 3 || doc.Messages[1].Role != "assistant" || doc.Messages[2].Author != "Lady Ann" ||
		doc.Messages[0].Time != "2026-10-05T15:20:00Z" {
		t.Fatalf("json %+v", doc)
	}
	txt := ExportConversation("Banquet", msgs[:1], ExportText)
	if txt != "Banquet\n\nUser (2026-10-05 15:20):\nHow should guests be seated at the banquet?\n" {
		t.Fatalf("text %q", txt)
	}
	if got := ExportConversation("Empty", nil, ExportJSON); !strings.Contains(got, `"messages": []`) {
		t.Fatalf("empty json %q", got)
	}
}

func TestConversationExportRangeAndExport(t *testing.T) {
	var st ConversationExportState
	var content string
	var format ExportFormat
	exports, changes := 0, 0
	tt := chatTester(560, 600, func() {
		ConversationExport(&st, chatMessages(), func(c string, f ExportFormat) { content, format, exports = c, f, exports+1 },
			ConversationExportOptions{Title: "Banquet", Selected: []int{2}}).OnChange(func() { changes++ })
	})
	_ = tt.Click("JSON")
	_ = tt.Click("Selected (1)")
	_ = tt.Click("Export")
	if exports != 1 || changes != 2 || format != ExportJSON || !strings.Contains(content, "And the musicians?") ||
		strings.Contains(content, "banquet?") {
		t.Fatalf("export %d changes %d %q", exports, changes, content)
	}
	_ = tt.Click("Plain text")
	_ = tt.Click("Last")
	st.Last.Set(2)
	tt.Frame()
	_ = tt.Click("Export")
	if format != ExportText || strings.Contains(content, "banquet?") || !strings.Contains(content, "Seat by rank") {
		t.Fatalf("last-2 export %q", content)
	}
	st.Format.Set(ExportMarkdown)
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "# Banquet") {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
}

func TestConversationExportDisabledAndChecks(t *testing.T) {
	var st ConversationExportState
	exported := false
	tt := chatTester(560, 600, func() {
		ConversationExport(&st, chatMessages(), func(string, ExportFormat) { exported = true }, ConversationExportOptions{Title: "T"}).
			Disabled(func() bool { return true })
	})
	_ = tt.Click("JSON")
	_ = tt.Click("Export")
	if exported || st.Format.Peek() != ExportMarkdown {
		t.Fatalf("disabled export acted: %v %v", exported, st.Format.Peek())
	}
	mustPanic(t, "mujica: ConversationExport Selected index out of range", func() {
		render(func() {
			ConversationExport(&ConversationExportState{}, chatMessages(), func(string, ExportFormat) {}, ConversationExportOptions{Title: "T", Selected: []int{9}})
		})
	})
}

func TestConversationExportSnapshot(t *testing.T) {
	snapshot(t, "conversation_export", 560, 470, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ConversationExport(&ConversationExportState{}, chatMessages(), func(string, ExportFormat) {},
				ConversationExportOptions{Title: "Banquet seating", Selected: []int{0, 2}})
		})
	})
}
