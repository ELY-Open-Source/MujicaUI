package feedback

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func undoTester(t *testing.T, open *ui.Signal[bool], life time.Duration, undos, expired *int) *ui.Tester {
	return motionFrames(t, func() {
		ui.Button("Delete").OnClick(func() { open.Set(true) })
		UndoToast(open, "File deleted", UndoToastOptions{Duration: life, OnUndo: func() { *undos++ }, OnExpire: func() { *expired++ }})
	}, 600, 400)
}

func TestUndoToastUndoAndFocus(t *testing.T) {
	open, undos, expired := ui.NewSignal(false), 0, 0
	tt := undoTester(t, open, 0, &undos, &expired)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("File deleted") || !tt.HasText("Undo (5)") || !tt.Focused("Delete") {
		t.Fatalf("shown %q, focus kept %v", tt.Texts(), tt.Focused("Delete"))
	}
	if !slices.Contains(tt.Announcements(), "File deleted") {
		t.Fatal("not announced")
	}
	if err := tt.Click("Undo (5)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if undos != 1 || open.Peek() || expired != 0 || tt.HasText("File deleted") {
		t.Fatalf("undo: %d %v %d", undos, open.Peek(), expired)
	}
}

func TestUndoToastCountdownPauseAndClose(t *testing.T) {
	open, undos, expired := ui.NewSignal(false), 0, 0
	tt := undoTester(t, open, 60*time.Millisecond, &undos, &expired)
	_ = tt.Click("Delete")
	r, _ := tt.Find("File deleted")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hovered countdown ran out")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	if open.Peek() || expired != 1 || undos != 0 {
		t.Fatalf("expiry: %v %d %d", open.Peek(), expired, undos)
	}
	tt.Advance(time.Second)
	_ = tt.Click("Delete")
	_ = tt.Click("Dismiss notification")
	if open.Peek() || expired != 2 || undos != 0 {
		t.Fatalf("close: %v %d", open.Peek(), expired)
	}
}

func TestUndoToastRejects(t *testing.T) {
	open := ui.NewSignal(true)
	for name, f := range map[string]func(){
		"no undo":  func() { UndoToast(open, "x", UndoToastOptions{}) },
		"negative": func() { UndoToast(open, "x", UndoToastOptions{OnUndo: func() {}, Duration: -1}) },
		"nil open": func() { UndoToast(nil, "x", UndoToastOptions{OnUndo: func() {}}) },
	} {
		mustPanic(t, name, f)
	}
}

func TestUndoToastSnapshot(t *testing.T) {
	open := ui.NewSignal(true)
	snapshot(t, "undo_toast", 520, 160, func() {
		UndoToast(open, "3 messages archived", UndoToastOptions{OnUndo: func() {}, Duration: time.Hour})
	})
}
