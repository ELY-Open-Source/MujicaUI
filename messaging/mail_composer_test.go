package messaging

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func draftSignal(d MailDraft) *ui.Signal[MailDraft] { return ui.NewSignalFunc(d, composerSame) }

func TestMailComposerDisabledDefersSave(t *testing.T) {
	draft := draftSignal(MailDraft{To: []string{"a@example.com"}})
	disabled, saves := ui.NewSignal(false), 0
	tt := mediaOpen(t, 600, 600, func() {
		ui.Column().Disabled(disabled).Children(func() {
			MailComposer(draft, MailComposerOptions{OnSaveDraft: func(MailDraft) { saves++ }})
		})
	})
	if err := tt.Click("Subject"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Draft")
	disabled.Set(true)
	tt.Advance(10 * time.Second)
	if saves != 0 {
		t.Fatalf("disabled save callbacks: %d", saves)
	}
	disabled.Set(false)
	tt.Advance(3 * time.Second)
	if saves != 1 {
		t.Fatalf("resumed save callbacks: %d", saves)
	}
}

func TestMailComposerManualSaveAndFocus(t *testing.T) {
	draft := draftSignal(MailDraft{To: []string{"a@example.com"}})
	saves, sent := 0, 0
	tt := mediaOpen(t, 600, 700, func() {
		MailComposer(draft, MailComposerOptions{OnSaveDraft: func(MailDraft) { saves++ }, OnSend: func() { sent++ }})
		input.TextInput(ui.NewSignal(""), input.TextInputOptions{Label: "Other"})
	})
	if err := tt.Click("Subject"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if saves != 1 {
		t.Fatalf("manual save callbacks: %d", saves)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if sent != 1 {
		t.Fatalf("Cmd+Enter in Subject sent %d", sent)
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if sent != 1 {
		t.Fatalf("composer submitted from another field: %d", sent)
	}
}

func TestMailComposerAutosaveAndSend(t *testing.T) {
	d := draftSignal(MailDraft{To: []string{"uika@example.com"}})
	var saves []MailDraft
	sent, changes := 0, 0
	tt := mediaOpen(t, 700, 700, func() {
		ui.Column().Style(s.Padding(20), s.Width(560)).Children(func() {
			MailComposer(d, MailComposerOptions{OnSaveDraft: func(m MailDraft) { saves = append(saves, m) }, OnSend: func() { sent++ }}).
				OnChange(func() { changes++ })
		})
	})
	if err := tt.Click("Subject"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Second act")
	if len(saves) != 0 || !tt.HasText("Unsaved changes") || changes == 0 {
		t.Fatalf("saved %d before the draft rested, changes %d", len(saves), changes)
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if len(saves) != 1 || saves[0].Subject != "Second act" {
		t.Fatalf("Cmd+S saves %+v", saves)
	}
	if err := tt.Click("Cc"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("The score is attached.")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if sent != 1 || d.Peek().Body != "The score is attached." {
		t.Fatalf("sent %d body %q", sent, d.Peek().Body)
	}
	tt.Advance(3 * time.Second)
	if len(saves) != 2 || saves[1].Body != "The score is attached." {
		t.Fatalf("autosave %+v", saves)
	}
}

func TestMailComposerNeedsRecipientsAndDisabled(t *testing.T) {
	d := draftSignal(MailDraft{Subject: "x"})
	sent := 0
	tt := mediaOpen(t, 700, 700, func() {
		MailComposer(d, MailComposerOptions{OnSaveDraft: func(MailDraft) {}, OnSend: func() { sent++ }})
	})
	_ = tt.Click("Send")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if sent != 0 {
		t.Fatal("sent without recipients")
	}
	mediaPanics(t, "mujica: MailComposer needs OnSaveDraft", func() { MailComposer(d, MailComposerOptions{}) })
}

func TestMailComposerSnapshot(t *testing.T) {
	d := draftSignal(MailDraft{To: []string{"Uika Misumi <uika@example.com>"}, Subject: "The second act", Body: "The score is attached.",
		Attachments: []MailAttachment{{Name: "score.pdf", Size: 2048}}})
	snapshot(t, "mail_composer", 600, 460, func() {
		ui.Column().Style(s.Padding(20), s.Width(560)).Children(func() {
			MailComposer(d, MailComposerOptions{OnSaveDraft: func(MailDraft) {}, OnAttach: func() {}})
		})
	})
}

func TestMailComposerAttachmentsAndAddressFields(t *testing.T) {
	d := draftSignal(MailDraft{To: []string{"uika@example.com"}})
	attachments, discards := 0, 0
	tt := mediaOpen(t, 700, 700, func() {
		MailComposer(d, MailComposerOptions{OnSaveDraft: func(MailDraft) {}, OnDiscard: func() { discards++ }, OnAttach: func() {
			next := composerCopy(d.Peek())
			next.Attachments = append(next.Attachments, MailAttachment{Name: "score.pdf", Size: 2048})
			d.Set(next)
			attachments++
		}})
	})
	for _, label := range []string{"Cc", "Bcc", "Attach"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if attachments != 1 || len(d.Peek().Attachments) != 1 {
		t.Fatal("attachment callback did not update draft")
	}
	if err := tt.Click("Cc"); err != nil {
		t.Fatal(err)
	}
	tt.Type("cc@example.com")
	tt.Key(0, ui.KeyEnter)
	if err := tt.Click("Bcc"); err != nil {
		t.Fatal(err)
	}
	tt.Type("bcc@example.com")
	tt.Key(0, ui.KeyEnter)
	if got := d.Peek(); !slices.Equal(got.Cc, []string{"cc@example.com"}) || !slices.Equal(got.Bcc, []string{"bcc@example.com"}) {
		t.Fatalf("address fields did not commit: %+v", got)
	}
	if err := tt.Click("Remove score.pdf"); err != nil {
		t.Fatal(err)
	}
	if len(d.Peek().Attachments) != 0 {
		t.Fatal("attachment removal failed")
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if discards != 1 {
		t.Fatalf("discard events=%d", discards)
	}
}

func TestMailComposerLoadedAddressFields(t *testing.T) {
	d := draftSignal(MailDraft{})
	tt := mediaOpen(t, 700, 700, func() { MailComposer(d, MailComposerOptions{OnSaveDraft: func(MailDraft) {}}) })
	d.Set(MailDraft{Cc: []string{"cc@example.com"}, Bcc: []string{"bcc@example.com"}})
	tt.Frame()
	if !tt.HasText("cc@example.com") || !tt.HasText("bcc@example.com") {
		t.Fatal("loaded recipients remain hidden")
	}
}
