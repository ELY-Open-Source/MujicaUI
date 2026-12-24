package agent

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fileChangeSample = FileChange{Path: "court/ledger.md",
	Old: "# Ledger\nGuests: 40\nWine: claret\nMusic: none\n",
	New: "# Ledger\nGuests: 42\nWine: claret\nMusic: quartet\nFlowers: lilies\n"}

type changeEvent struct{ Decided, OpenDiff bool }

func fileChangeTester(d *ui.Signal[FileDecision], ch FileChange, opts FileChangeCardOptions, got *[]changeEvent, disabled bool) *ui.Tester {
	opts.OnOpenDiff = func() { *got = append(*got, changeEvent{OpenDiff: true}) }
	return ui.NewTester(view(func() {
		FileChangeCard(d, func() FileChange { return ch }, opts).Disabled(disabled).
			OnChange(func() { *got = append(*got, changeEvent{Decided: true}) })
	}), 560, 400)
}

func TestFileChangeCardStatsPreviewAndDecide(t *testing.T) {
	sig := ui.NewSignal(FilePending)
	d := sig.Peek
	var got []changeEvent
	tt := fileChangeTester(sig, fileChangeSample, FileChangeCardOptions{}, &got, false)
	for _, s := range []string{"court/ledger.md", "+3", "−2", "Pending", "Guests: 40", "Guests: 42", "Flowers: lilies"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("Open diff")
	if len(got) != 1 || !got[0].OpenDiff || d() != FilePending {
		t.Fatalf("open diff: %+v", got)
	}
	_ = tt.Click("Accept")
	if d() != FileAccepted || !got[1].Decided || !tt.HasText("Accepted") {
		t.Fatalf("accept: %v", d())
	}
	_ = tt.Click("Undo")
	if d() != FilePending {
		t.Fatalf("undo: %v", d())
	}
	tt = fileChangeTester(sig, fileChangeSample, FileChangeCardOptions{}, &got, false)
	for range 3 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Reject") {
			break
		}
	}
	tt.Key(0, ui.KeyEnter)
	if d() != FileRejected || !tt.HasText("Rejected") {
		t.Fatalf("keyboard reject: %v", d())
	}
	sig.Set(FilePending)
	tt.Frame()
	if !tt.HasText("Pending") || tt.HasText("Rejected") {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestFileChangeCardPreviewLimitAndNewFile(t *testing.T) {
	sig := ui.NewSignal(FilePending)
	var got []changeEvent
	tt := fileChangeTester(sig, FileChange{Path: "a.txt", New: "1\n2\n3\n4\n5\n"}, FileChangeCardOptions{Preview: 2}, &got, false)
	if !tt.HasText("New file") || !tt.HasText("+5") || !tt.HasText("2") || tt.HasText("3") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFileChangeCardDisabled(t *testing.T) {
	sig := ui.NewSignal(FilePending)
	d := sig.Peek
	var got []changeEvent
	tt := fileChangeTester(sig, fileChangeSample, FileChangeCardOptions{}, &got, true)
	_ = tt.Click("Accept")
	_ = tt.Click("Open diff")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 0 || d() != FilePending {
		t.Fatalf("disabled card acted: %+v %v", got, d())
	}
}

func TestFileChangeCardSnapshot(t *testing.T) {
	snapshot(t, "file_change_card", 520, 330, func() {
		d := ui.NewSignal(FilePending)
		ui.Column().Style(s.Padding(16)).Children(func() { FileChangeCard(d, func() FileChange { return fileChangeSample }, FileChangeCardOptions{}) })
	})
}
