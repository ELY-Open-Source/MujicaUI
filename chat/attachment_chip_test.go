package chat

import (
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func fixedFile(a Attachment) func() Attachment { return func() Attachment { return a } }

func TestAttachmentChipStatesAndActions(t *testing.T) {
	file := ui.NewSignalFunc(Attachment{Name: "guests.csv", Size: 4096, Uploading: true, Progress: 0.4}, func(a, b Attachment) bool { return false })
	removed, retried := 0, 0
	tt := open(t, 400, 120, func() {
		AttachmentChip(file.Get, AttachmentChipOptions{OnRemove: func() { removed++ }, OnRetry: func() { retried++ }})
	})
	if !tt.HasText("Uploading 40%") {
		t.Fatalf("progress: %q", tt.Texts())
	}
	if _, ok := tt.Find("Retry upload of guests.csv"); ok {
		t.Fatal("retry shown while uploading")
	}
	a := file.Peek()
	a.Uploading, a.Err = false, errors.New("413")
	file.Set(a)
	tt.Frame()
	_ = tt.Click("Retry upload of guests.csv")
	_ = tt.Click("Remove guests.csv")
	if retried != 1 || removed != 1 || !tt.HasText("Upload failed") {
		t.Fatalf("retried %d removed %d texts %q", retried, removed, tt.Texts())
	}
	a.Err = nil
	file.Set(a)
	tt.Frame()
	if !tt.HasText("4.0 KB") {
		t.Fatalf("size: %q", tt.Texts())
	}
}

func TestAttachmentChipBadProgress(t *testing.T) {
	mustPanic(t, "mujica: Attachment Progress must be from 0 to 1", func() {
		render(func() {
			AttachmentChip(fixedFile(Attachment{Name: "a", Uploading: true, Progress: 2}), AttachmentChipOptions{})
		})
	})
}

func TestAttachmentChipSnapshot(t *testing.T) {
	snapshot(t, "attachment_chip", 520, 80, func() {
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			AttachmentChip(fixedFile(Attachment{Name: "guests.csv", Size: 4096}), AttachmentChipOptions{})
			AttachmentChip(fixedFile(Attachment{Name: "portrait.png", Size: 812000, Uploading: true, Progress: 0.62}), AttachmentChipOptions{})
		})
	})
}

func TestAttachmentChipKeyboardAndDisabled(t *testing.T) {
	off, removed, retried := ui.NewSignal(false), 0, 0
	tt := open(t, 400, 160, func() {
		ui.Row().Disabled(off).Children(func() {
			AttachmentChip(fixedFile(Attachment{Name: "guests.csv", Size: 0, Err: errors.New("upload failed")}),
				AttachmentChipOptions{OnRemove: func() { removed++ }, OnRetry: func() { retried++ }})
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if retried != 1 || removed != 1 {
		t.Fatalf("retry %d remove %d", retried, removed)
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Retry upload of guests.csv")
	if retried != 1 || removed != 1 {
		t.Fatal("disabled attachment handled input")
	}
}
