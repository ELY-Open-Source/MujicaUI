package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func messageEditorTester(draft *ui.Signal[string], saves, cancels, changes *int) *ui.Tester {
	return chatTester(400, 300, func() {
		MessageEditor(draft, MessageEditorOptions{Original: "Hello", OnSave: func() { *saves++ }, OnCancel: func() { *cancels++ }}).
			OnChange(func() { *changes++ })
	})
}

func TestMessageEditorSaveRules(t *testing.T) {
	draft, saves, cancels, changes := ui.NewSignal("Hello"), 0, 0, 0
	tt := messageEditorTester(draft, &saves, &cancels, &changes)
	_ = tt.Click("Save")
	_ = tt.Click("Edit message")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if saves != 0 {
		t.Fatal("saved unchanged text")
	}
	tt.Type(" there")
	tt.Key(ui.Cmd, ui.KeyEnter)
	_ = tt.Click("Save")
	if saves != 2 || draft.Peek() != "Hello there" || changes != 1 {
		t.Fatalf("saves %d draft %q changes %d", saves, draft.Peek(), changes)
	}
	_ = tt.Click("Edit message")
	tt.Command("selectAll")
	tt.Type("   ")
	_ = tt.Click("Save")
	if saves != 2 {
		t.Fatal("saved blank text")
	}
}

func TestMessageEditorOutsideSet(t *testing.T) {
	draft, saves, cancels, changes := ui.NewSignal("Hello"), 0, 0, 0
	tt := messageEditorTester(draft, &saves, &cancels, &changes)
	draft.Set("Goodbye")
	tt.Frame()
	_ = tt.Click("Save")
	if saves != 1 || changes != 0 || !tt.HasText("Goodbye") {
		t.Fatalf("saves %d changes %d texts %q", saves, changes, tt.Texts())
	}
}

func TestMessageEditorCancel(t *testing.T) {
	draft, saves, cancels, changes := ui.NewSignal("Hello"), 0, 0, 0
	tt := messageEditorTester(draft, &saves, &cancels, &changes)
	_ = tt.Click("Cancel")
	_ = tt.Click("Edit message")
	tt.Key(0, ui.KeyEscape)
	if cancels != 2 || saves != 0 {
		t.Fatalf("cancels %d saves %d", cancels, saves)
	}
	mustPanic(t, "mujica: MessageEditor needs a draft", func() { render(func() { MessageEditor(nil, MessageEditorOptions{}) }) })
}

func TestMessageEditorSnapshot(t *testing.T) {
	snapshot(t, "message_editor", 420, 200, func() {
		draft := ui.NewSignal("Could you seat the ambassador nearer the throne?")
		ui.Column().Style(s.Padding(16)).Children(func() { MessageEditor(draft, MessageEditorOptions{Original: "Seat the ambassador."}) })
	})
}
