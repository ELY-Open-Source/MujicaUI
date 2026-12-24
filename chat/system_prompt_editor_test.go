package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSystemPromptEditorEditSaveRestore(t *testing.T) {
	value, saved := ui.NewSignal("Be brief."), ui.NewSignal("Be brief.")
	saves, restores, changes := 0, 0, 0
	tt := chatTester(520, 360, func() {
		SystemPromptEditor(value, SystemPromptEditorOptions{
			Default: "You are helpful.", Saved: saved.Get,
			OnSave:    func() { saves++; saved.Set(value.Peek()) },
			OnRestore: func() { restores++ },
		}).OnChange(func() { changes++ })
	})
	if tt.HasText("Unsaved changes") || !tt.HasText("9 characters") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type(" Be kind.")
	if !tt.HasText("Unsaved changes") || !tt.HasText("18 characters") || changes != 1 {
		t.Fatalf("changes %d texts %q", changes, tt.Texts())
	}
	tt.Key(chatMod(), ui.KeyS)
	if saves != 1 || saved.Peek() != "Be brief. Be kind." || tt.HasText("Unsaved changes") {
		t.Fatalf("saves %d saved %q", saves, saved.Peek())
	}
	_ = tt.Click("Restore default")
	if value.Peek() != "You are helpful." || restores != 1 || changes != 2 || !tt.HasText("Unsaved changes") {
		t.Fatalf("restore gave %q changes %d", value.Peek(), changes)
	}
	_ = tt.Click("Save")
	if saves != 2 {
		t.Fatalf("saves %d", saves)
	}
	value.Set("Abc")
	tt.Frame()
	if !tt.HasText("3 characters") || !tt.HasText("Unsaved changes") || changes != 2 {
		t.Fatalf("outside Set: changes %d texts %q", changes, tt.Texts())
	}
}

func TestSystemPromptEditorLimitAndDisabled(t *testing.T) {
	value, saves := ui.NewSignal("abc"), 0
	tt := chatTester(520, 360, func() {
		SystemPromptEditor(value, SystemPromptEditorOptions{MaxLength: 5, OnSave: func() { saves++ }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("defgh")
	tt.Key(chatMod(), ui.KeyS)
	_ = tt.Click("Save")
	if saves != 0 || !tt.HasText("3 characters over the limit") {
		t.Fatalf("over the limit: saves %d, texts %q", saves, tt.Texts())
	}
	value.Set("abcde")
	tt = chatTester(520, 360, func() {
		SystemPromptEditor(value, SystemPromptEditorOptions{Saved: func() string { return "x" }, OnSave: func() { saves++ }}).
			Disabled(func() bool { return true })
	})
	_ = tt.Click("Save")
	tt.Key(chatMod(), ui.KeyS)
	_ = tt.Click("Restore default")
	if saves != 0 || value.Peek() != "abcde" {
		t.Fatalf("disabled editor acted: %d %q", saves, value.Peek())
	}
	mustPanic(t, "mujica: SystemPromptEditor needs a value", func() { render(func() { SystemPromptEditor(nil, SystemPromptEditorOptions{}) }) })
}

func TestSystemPromptEditorSavingBlocks(t *testing.T) {
	value, saving, saves, restores := ui.NewSignal("abc"), ui.NewSignal(true), 0, 0
	tt := chatTester(520, 360, func() {
		SystemPromptEditor(value, SystemPromptEditorOptions{Default: "x", Saving: saving.Get, OnSave: func() { saves++ }, OnRestore: func() { restores++ }})
	})
	_ = tt.Click("System prompt")
	tt.Type("d")
	tt.Key(chatMod(), ui.KeyS)
	_ = tt.Click("Restore default")
	if value.Peek() != "abc" || saves != 0 || restores != 0 {
		t.Fatalf("saving editor acted: %q %d %d", value.Peek(), saves, restores)
	}
	saving.Set(false)
	tt.Frame()
	_ = tt.Click("Restore default")
	if value.Peek() != "x" || restores != 1 {
		t.Fatalf("after saving: %q %d", value.Peek(), restores)
	}
}

func TestSystemPromptEditorSnapshot(t *testing.T) {
	snapshot(t, "system_prompt_editor", 520, 280, func() {
		v := ui.NewSignal("You are a courtly assistant.")
		ui.Column().Style(s.Padding(16)).Children(func() {
			SystemPromptEditor(v, SystemPromptEditorOptions{Default: "You are helpful.", Saved: func() string { return "x" }, MaxLength: 2000})
		})
	})
}
