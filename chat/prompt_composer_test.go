package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func promptTester(t *testing.T, text *ui.Signal[string], sends *int, off bool, opts PromptComposerOptions) *ui.Tester {
	return open(t, 500, 400, func() {
		root, _ := PromptComposer(text, func() { *sends++ }, opts)
		root.Disabled(off)
	})
}

func TestPromptComposerEnterSendsShiftEnterBreaks(t *testing.T) {
	text, sends := ui.NewSignal(""), 0
	tt := promptTester(t, text, &sends, false, PromptComposerOptions{Label: "Prompt"})
	_ = tt.Click("Prompt")
	tt.Key(0, ui.KeyEnter)
	if sends != 0 {
		t.Fatal("blank prompt sent")
	}
	tt.Type("Bonjour")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("Madame")
	tt.Key(0, ui.KeyEnter)
	if sends != 1 || text.Peek() != "Bonjour\nMadame" {
		t.Fatalf("sends %d text %q", sends, text.Peek())
	}
}

func TestPromptComposerCmdEnterMode(t *testing.T) {
	text, sends := ui.NewSignal(""), 0
	tt := promptTester(t, text, &sends, false, PromptComposerOptions{Label: "Prompt", CmdEnterSends: true})
	_ = tt.Click("Prompt")
	tt.Type("a")
	tt.Key(0, ui.KeyEnter)
	tt.Type("b")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if sends != 1 || text.Peek() != "a\nb" {
		t.Fatalf("sends %d text %q", sends, text.Peek())
	}
}

func TestPromptComposerSlotsAndDisabled(t *testing.T) {
	text, sends := ui.NewSignal("hello"), 0
	tt := promptTester(t, text, &sends, true, PromptComposerOptions{Label: "Prompt"})
	_ = tt.Click("Prompt")
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if sends != 0 || text.Peek() != "hello" {
		t.Fatalf("disabled composer: sends %d text %q", sends, text.Peek())
	}
	tt = open(t, 500, 400, func() {
		PromptComposer(text, func() {}, PromptComposerOptions{
			Attachments: func() { ui.Text("report.pdf") },
			Tools:       func() { ui.Text("Web search") },
			Actions:     func() { ui.Text("Send it") },
		})
	})
	for _, want := range []string{"report.pdf", "Web search", "Send it", "Message"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("missing %q", want)
		}
	}
}

func TestPromptComposerSnapshot(t *testing.T) {
	text := ui.NewSignal("Draft the invitation for the spring ball,\nin the style of the court.")
	snapshot(t, "prompt_composer", 520, 220, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			PromptComposer(text, func() {}, PromptComposerOptions{
				Attachments: func() {
					AttachmentChip(func() Attachment { return Attachment{Name: "guests.csv", Size: 4096} }, AttachmentChipOptions{})
				},
				Tools:   func() { core.IconAction(icons.Must("paperclip"), "Attach", func() {}) },
				Actions: func() { SendButton(func() {}, SendButtonOptions{Shortcut: "Enter"}) },
			})
		})
	})
}

func TestPromptComposerCompositionDoesNotSend(t *testing.T) {
	text, sends := ui.NewSignal("draft"), 0
	composing := false
	tt := promptTester(t, text, &sends, false, PromptComposerOptions{Label: "Prompt", Composing: func() bool { return composing }})
	_ = tt.Click("Prompt")
	composing = true
	tt.Frame()
	tt.Compose("邀请", 2)
	tt.Key(0, ui.KeyEnter)
	if sends != 0 || text.Peek() != "draft" {
		t.Fatalf("composition submitted: sends %d text %q", sends, text.Peek())
	}
	tt.Type("邀请")
	composing = false
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if sends != 1 || text.Peek() != "draft邀请" {
		t.Fatalf("committed input: sends %d text %q", sends, text.Peek())
	}
}

func TestPromptComposerOnChangeAndOutsideSet(t *testing.T) {
	text, changes := ui.NewSignal(""), 0
	tt := open(t, 500, 400, func() {
		root, _ := PromptComposer(text, func() {}, PromptComposerOptions{Label: "Prompt"})
		root.OnChange(func() { changes++ })
	})
	_ = tt.Click("Prompt")
	tt.Type("a")
	if changes != 1 {
		t.Fatalf("changes %d", changes)
	}
	text.Set("from the app")
	tt.Frame()
	if !tt.HasText("from the app") || changes != 1 {
		t.Fatalf("outside set: texts %q changes %d", tt.Texts(), changes)
	}
}
