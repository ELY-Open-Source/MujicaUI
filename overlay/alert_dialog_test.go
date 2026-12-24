package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type alertApp struct {
	open                *ui.Signal[bool]
	confirmed, canceled int
}

func newAlertApp(t *testing.T, opts AlertDialogOptions) (*alertApp, *ui.Tester) {
	t.Helper()
	a := &alertApp{open: ui.NewSignal(false)}
	opts.Title = fixed("Delete the archive?")
	opts.OnAction = func(id string) {
		if id != ActionConfirm {
			t.Errorf("action %q", id)
		}
		a.confirmed++
	}
	opts.OnClose = func() { a.canceled++ }
	tt := open(t, 600, 400, func() {
		opener("Remove", a.open)
		AlertDialog(a.open, opts)
	})
	must(t, tt.Click("Remove"))
	return a, tt
}

func TestAlertDialogFocusesCancelAndEnterCancels(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{Description: fixed("This cannot be undone.")})
	if !a.open.Peek() || !tt.Focused("Cancel") {
		t.Fatalf("open %v, Cancel focused %v", a.open.Peek(), tt.Focused("Cancel"))
	}
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 0 || a.canceled != 1 || a.open.Peek() {
		t.Fatalf("Enter: confirmed %d canceled %d open %v", a.confirmed, a.canceled, a.open.Peek())
	}
	if !tt.Focused("Remove") {
		t.Fatal("focus not restored")
	}
}

func TestAlertDialogIgnoresBackdropEscapeCancels(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{})
	tt.ClickAt(ui.Point{X: 8, Y: 392})
	if !a.open.Peek() || a.canceled != 0 {
		t.Fatalf("backdrop click: open %v canceled %d", a.open.Peek(), a.canceled)
	}
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || a.canceled != 1 || a.confirmed != 0 {
		t.Fatalf("Escape: open %v canceled %d confirmed %d", a.open.Peek(), a.canceled, a.confirmed)
	}
}

func TestAlertDialogConfirmOnce(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{ConfirmLabel: fixed("Erase")})
	must(t, tt.Click("Erase"))
	if a.confirmed != 1 || a.canceled != 0 || a.open.Peek() {
		t.Fatalf("confirmed %d canceled %d open %v", a.confirmed, a.canceled, a.open.Peek())
	}
}

func TestAlertDialogConfirmTextGatesEnter(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{ConfirmText: fixed("archive")})
	_ = tt.Click("Delete") // locked
	if a.confirmed != 0 || !a.open.Peek() {
		t.Fatal("locked Delete confirmed")
	}
	must(t, tt.Click("Type “archive” to confirm"))
	tt.Type("archiv")
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 0 || !a.open.Peek() {
		t.Fatalf("before the target matched: confirmed %d open %v", a.confirmed, a.open.Peek())
	}
	tt.Type("e")
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 0 || !a.open.Peek() {
		t.Fatalf("Enter in the field confirmed: %d", a.confirmed)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Delete") {
		t.Fatal("Delete not reachable once unlocked")
	}
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 1 || a.open.Peek() {
		t.Fatalf("typed target: confirmed %d open %v", a.confirmed, a.open.Peek())
	}
}

func TestAlertDialogForgetsTheTypedText(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{ConfirmText: fixed("archive")})
	must(t, tt.Click("Type “archive” to confirm"))
	tt.Type("archive")
	tt.Key(0, ui.KeyEscape)
	must(t, tt.Click("Remove"))
	_ = tt.Click("Delete")
	if a.confirmed != 0 || !a.open.Peek() {
		t.Fatalf("reopened unlocked: confirmed %d open %v", a.confirmed, a.open.Peek())
	}
}

func TestAlertDialogEnterDuringCompositionDoesNotConfirm(t *testing.T) {
	a, tt := newAlertApp(t, AlertDialogOptions{ConfirmText: fixed("archive")})
	must(t, tt.Click("Type “archive” to confirm"))
	tt.Compose("archive", 7)
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 0 || !a.open.Peek() {
		t.Fatalf("Enter while composing confirmed: %d", a.confirmed)
	}
}

func TestAlertDialogIgnoresAHeldEnter(t *testing.T) {
	shown, canceled := ui.NewSignal(false), 0
	tt := open(t, 600, 400, func() {
		input.Button("Remove", func() { shown.Set(true) }, input.ButtonOptions{})
		AlertDialog(shown, AlertDialogOptions{Title: fixed("Delete?"), OnClose: func() { canceled++ }})
	})
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	if !shown.Peek() || canceled != 0 {
		t.Fatalf("held Enter: open %v canceled %d", shown.Peek(), canceled)
	}
}

func TestAlertDialogChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: AlertDialog needs a Title", func() { AlertDialog(ui.NewSignal(true), AlertDialogOptions{}) })
}

func TestAlertDialogSnapshot(t *testing.T) {
	snapshot(t, "alert_dialog", 560, 320, func() {
		AlertDialog(ui.NewSignal(true), AlertDialogOptions{
			Title: fixed("Burn the old letters?"), Description: fixed("Twelve letters will be destroyed. This cannot be undone."),
			ConfirmText: fixed("letters"),
		})
	})
}
