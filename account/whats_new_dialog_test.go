package account

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var releases = []Release{
	{ID: "1.1", Version: "1.1", Date: "2026-10-05", Changes: []ReleaseChange{{"a", ChangeNew, "500 components."}, {"b", ChangeFixed, "Snapshots no longer drift."}}},
	{ID: "1.0", Version: "1.0", Changes: []ReleaseChange{{"c", ChangeImproved, "Court-gothic theme."}}},
}

func TestWhatsNewDialogListsAndHides(t *testing.T) {
	open, hide, n, closed := ui.NewSignal(true), ui.NewSignal(false), 0, 0
	tt := accountTester(t, 700, 600, func() {
		WhatsNewDialog(open, hide, releases, WhatsNewDialogOptions{OnClose: func() { closed++ }, OnAction: func(id string) {
			if id == WhatsNewHide {
				n++
			}
		}})
	})
	for _, want := range []string{"What's new", "1.1", "2026-10-05", "New", "Fixed", "Improved", "Court-gothic theme."} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	_ = tt.Click("Don't show again")
	if !hide.Peek() || n != 1 {
		t.Fatal("hide not set")
	}
	_ = tt.Click("Got it")
	if open.Peek() || closed != 1 {
		t.Fatal("not closed")
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !hide.Peek() || closed != 2 {
		t.Fatal("escape did not close or lost hide")
	}
}

func TestWhatsNewDialogSnapshot(t *testing.T) {
	snapshot(t, "whats_new_dialog", 560, 460, func() {
		WhatsNewDialog(ui.NewSignal(true), ui.NewSignal(false), releases, WhatsNewDialogOptions{})
	})
}

func TestWhatsNewDialogDisabledParentCloses(t *testing.T) {
	open, hide, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	tt := accountTester(t, 700, 600, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { WhatsNewDialog(open, hide, releases, WhatsNewDialogOptions{}) })
	})
	disabled.Set(true)
	tt.Frame()
	if open.Peek() || hide.Peek() || tt.HasText("What's new") {
		t.Fatal("disabled parent retains dialog")
	}
}

func TestWhatsNewDialogInvalidChange(t *testing.T) {
	open, hide := ui.NewSignal(true), ui.NewSignal(false)
	accountPanics(t, func() {
		WhatsNewDialog(open, hide, []Release{{Version: "1", Changes: []ReleaseChange{{Kind: ChangeKind(99), Text: "Change"}}}}, WhatsNewDialogOptions{})
	})
}
