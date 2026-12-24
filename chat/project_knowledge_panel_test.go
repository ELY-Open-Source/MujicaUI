package chat

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func knowledgeFiles() []KnowledgeFile {
	return []KnowledgeFile{{ID: "1", Name: "etiquette.pdf", Tokens: 120000}, {ID: "2", Name: "menu.md", Tokens: 50000}}
}

func TestProjectKnowledgePanelAddRemove(t *testing.T) {
	list := ui.NewSignalFunc(knowledgeFiles(), nil)
	adds := 0
	tt := chatTester(420, 400, func() {
		ProjectKnowledgePanel(list, func() { adds++ }, func(id string) {
			list.Set(slices.DeleteFunc(slices.Clone(list.Peek()), func(f KnowledgeFile) bool { return f.ID == id }))
		}, ProjectKnowledgePanelOptions{Capacity: 400000})
	})
	if !tt.HasText("170000 of 400000 tokens (42%)") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Add files")
	if adds != 1 {
		t.Fatalf("adds %d", adds)
	}
	if err := tt.Click("Remove menu.md"); err != nil {
		t.Fatal(err)
	}
	if files := list.Peek(); len(files) != 1 || files[0].ID != "1" || !tt.HasText("120000 of 400000 tokens (30%)") {
		t.Fatalf("files %v texts %q", files, tt.Texts())
	}
}

func TestProjectKnowledgePanelCapacityStates(t *testing.T) {
	for _, tc := range []struct {
		capacity int
		note     string
	}{{200000, "Nearly full"}, {150000, "Over capacity"}} {
		tt := chatTester(420, 400, func() {
			ProjectKnowledgePanel(knowledgeFiles(), func() {}, func(string) {}, ProjectKnowledgePanelOptions{Capacity: tc.capacity})
		})
		if !tt.HasText(tc.note) {
			t.Errorf("%d: texts %q", tc.capacity, tt.Texts())
		}
	}
	tt := chatTester(420, 400, func() {
		ProjectKnowledgePanel([]KnowledgeFile(nil), func() {}, func(string) {}, ProjectKnowledgePanelOptions{Capacity: 10})
	})
	if !tt.HasText("No files yet") {
		t.Fatal("empty state missing")
	}
}

func TestProjectKnowledgePanelDisabledAndKeys(t *testing.T) {
	removed := ""
	tt := chatTester(420, 400, func() {
		ProjectKnowledgePanel(knowledgeFiles(), func() {}, func(id string) { removed = id }, ProjectKnowledgePanelOptions{Capacity: 400000}).Disabled(true)
	})
	_ = tt.Click("Remove menu.md")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if removed != "" {
		t.Fatalf("disabled panel removed %q", removed)
	}
	tt = chatTester(420, 400, func() {
		ProjectKnowledgePanel(knowledgeFiles(), func() {}, func(id string) { removed = id }, ProjectKnowledgePanelOptions{Capacity: 400000})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if removed != "2" {
		t.Fatalf("keys removed %q", removed)
	}
}

func TestProjectKnowledgePanelRejectsBadCapacity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		ProjectKnowledgePanel([]KnowledgeFile(nil), func() {}, func(string) {}, ProjectKnowledgePanelOptions{})
	})
}

func TestProjectKnowledgePanelSnapshot(t *testing.T) {
	snapshot(t, "project_knowledge_panel", 420, 240, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ProjectKnowledgePanel(knowledgeFiles(), func() {}, func(string) {}, ProjectKnowledgePanelOptions{Capacity: 200000})
		})
	})
}
