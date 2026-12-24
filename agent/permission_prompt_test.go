package agent

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func permissionTester(open *ui.Signal[bool], got *[]string) *ui.Tester {
	return ui.NewTester(view(func() {
		input.Button("Ask", func() { open.Set(true) }, input.ButtonOptions{})
		PermissionPrompt(open, PermissionPromptOptions{Title: "Write to the ledger?", Scope: "Write access to ~/court/ledger",
			OnAction: func(id string) { *got = append(*got, id) }})
	}), 600, 400)
}

func TestPermissionPromptChoices(t *testing.T) {
	for _, tc := range []struct {
		tabs int
		want string
	}{{0, PermissionDeny}, {1, PermissionAllowAlways}, {2, PermissionAllowOnce}} {
		open := ui.NewSignal(false)
		var got []string
		tt := permissionTester(open, &got)
		_ = tt.Click("Ask")
		if !tt.Focused("Deny") || !tt.HasText("Write access to ~/court/ledger") {
			t.Fatalf("Deny focused %v, texts %q", tt.Focused("Deny"), tt.Texts())
		}
		for range tc.tabs {
			tt.Key(0, ui.KeyTab)
		}
		tt.Key(0, ui.KeyEnter)
		if len(got) != 1 || got[0] != tc.want || open.Peek() {
			t.Fatalf("tabs %d: got %v open %v", tc.tabs, got, open.Peek())
		}
	}
}

func TestPermissionPromptEscapeAndBackdrop(t *testing.T) {
	open := ui.NewSignal(false)
	var got []string
	tt := permissionTester(open, &got)
	_ = tt.Click("Ask")
	tt.ClickAt(ui.Point{X: 5, Y: 395})
	if !open.Peek() || len(got) != 0 {
		t.Fatal("backdrop acted")
	}
	tt.Key(0, ui.KeyEscape)
	if len(got) != 1 || got[0] != PermissionDeny {
		t.Fatalf("Escape gave %v", got)
	}
}

func TestPermissionPromptNeedsScope(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	open := ui.NewSignal(true)
	ui.NewTester(view(func() {
		PermissionPrompt(open, PermissionPromptOptions{Title: "x"})
	}), 200, 200)
}

func TestPermissionPromptSnapshot(t *testing.T) {
	snapshot(t, "permission_prompt", 600, 340, func() {
		open := ui.NewSignal(true)
		PermissionPrompt(open, PermissionPromptOptions{Title: "Write to the ledger?",
			Description: "The agent wants to record tonight's guests.", Scope: "Write access to ~/court/ledger and its subfolders"})
	})
}
