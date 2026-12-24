package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type dialogApp struct {
	open          *ui.Signal[bool]
	saved, closed int
}

func newDialogApp(t *testing.T, opts DialogOptions) (*dialogApp, *ui.Tester) {
	t.Helper()
	a := &dialogApp{open: ui.NewSignal(false)}
	name := ui.NewSignal("")
	opts.Title = fixed("Rename")
	opts.OnClose = func() { a.closed++ }
	opts.Actions = func() {
		input.Button("Cancel", func() { a.open.Set(false) }, input.ButtonOptions{Variant: variant(input.Secondary)})
		input.Button("Save", func() {
			a.saved++
			a.open.Set(false)
		}, input.ButtonOptions{})
	}
	return a, open(t, 600, 400, func() {
		opener("Rename", a.open)
		Dialog(a.open, opts, func() { ui.TextInput(name).Label("Name") })
	})
}

func TestDialogOpenFocusTrapRestore(t *testing.T) {
	a, tt := newDialogApp(t, DialogOptions{Description: fixed("Pick a new name.")})
	must(t, tt.Click("Rename"))
	if !a.open.Peek() || !tt.HasText("Pick a new name.") {
		t.Fatalf("open %v, texts %q", a.open.Peek(), tt.Texts())
	}
	if !tt.Focused("Close") {
		t.Fatalf("focus did not move into the dialog")
	}
	// Tab cycles Close, input, Cancel, Save and back to Close.
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Save") {
		t.Fatalf("tab order left the dialog")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Close") {
		t.Fatalf("tab did not wrap inside the dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || a.closed != 1 {
		t.Fatalf("Escape: open %v closed %d", a.open.Peek(), a.closed)
	}
	if !tt.Focused("Rename") {
		t.Fatal("focus not restored to the opener")
	}
}

func TestDialogActionsAndClose(t *testing.T) {
	a, tt := newDialogApp(t, DialogOptions{})
	must(t, tt.Click("Rename"))
	must(t, tt.Click("Save"))
	if a.saved != 1 || a.open.Peek() || a.closed != 0 {
		t.Fatalf("saved %d open %v closed %d", a.saved, a.open.Peek(), a.closed)
	}
	must(t, tt.Click("Rename"))
	must(t, tt.Click("Close"))
	if a.open.Peek() || a.saved != 1 || a.closed != 1 {
		t.Fatalf("close button: open %v saved %d closed %d", a.open.Peek(), a.saved, a.closed)
	}
}

func TestDialogCloseRules(t *testing.T) {
	a, tt := newDialogApp(t, DialogOptions{})
	must(t, tt.Click("Rename"))
	tt.ClickAt(ui.Point{X: 10, Y: 390})
	if a.open.Peek() || a.closed != 1 {
		t.Fatal("backdrop click did not close")
	}
	for _, tc := range []struct{ backdrop, escape bool }{{true, true}, {true, false}, {false, true}} {
		a, tt = newDialogApp(t, DialogOptions{KeepOnBackdrop: func() bool { return tc.backdrop }, KeepOnEscape: func() bool { return tc.escape }, HideClose: yes})
		must(t, tt.Click("Rename"))
		if _, ok := tt.Find("Close"); ok || tt.HasText("Close") {
			t.Fatal("close button present with HideClose")
		}
		tt.ClickAt(ui.Point{X: 10, Y: 390})
		if a.open.Peek() != tc.backdrop {
			t.Fatalf("%+v: backdrop click left open %v", tc, a.open.Peek())
		}
		a.open.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		if a.open.Peek() != tc.escape {
			t.Fatalf("%+v: Escape left open %v", tc, a.open.Peek())
		}
	}
}

func TestDialogEscapeGoesToNestedPopoverFirst(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(false)
	tt := open(t, 600, 400, func() {
		Dialog(outer, DialogOptions{Title: fixed("Outer")}, func() {
			Popover(opener("More", inner), inner, PopoverOptions{}, func() { ui.Text("Inner") })
		})
	})
	must(t, tt.Click("More"))
	if !inner.Peek() {
		t.Fatal("popover did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if inner.Peek() || !outer.Peek() {
		t.Fatalf("after one Escape inner %v outer %v", inner.Peek(), outer.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if outer.Peek() {
		t.Fatal("second Escape did not close the dialog")
	}
}

func TestDialogChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: Dialog needs a Title", func() { Dialog(ui.NewSignal(true), DialogOptions{}, nil) })
	viewPanics(t, `overlay: Dialog "Court" requires non-nil open signal`, func() { Dialog(nil, DialogOptions{Title: fixed("Court")}, nil) })
}

func TestDialogEscapeHidesTooltipBeforeClosing(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, 600, 400, func() {
		Dialog(shown, DialogOptions{Title: fixed("Outer"), HideClose: yes}, func() {
			Tooltip(button("Seal", input.Primary), "Seal with wax", TooltipOptions{Delay: time.Millisecond})
		})
	})
	tt.Key(0, ui.KeyTab) // keyboard focus on Seal
	if !overlayUntil(tt, func() bool { return tt.HasText("Seal with wax") }) {
		t.Fatal("tooltip did not show in the dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Seal with wax") || !shown.Peek() {
		t.Fatalf("first Escape: tip shown %v, dialog open %v", tt.HasText("Seal with wax"), shown.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if shown.Peek() {
		t.Fatal("second Escape did not close the dialog")
	}
}

func TestDialogFocusFallsBackWhenOpenerIsGone(t *testing.T) {
	shown, here := ui.NewSignal(false), ui.NewSignal(true)
	tt := open(t, 600, 400, func() {
		ui.Column().Children(func() {
			button("First", input.Primary)
			ui.Show(here, func() {
				input.Button("Open", func() {
					shown.Set(true)
					here.Set(false)
				}, input.ButtonOptions{})
			})
			Dialog(shown, DialogOptions{Title: fixed("Gone")}, nil)
			button("Next", input.Primary)
		})
	})
	must(t, tt.Click("Open"))
	tt.Key(0, ui.KeyEscape)
	if shown.Peek() {
		t.Fatal("Escape did not close")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("focus did not fall back to the dialog's place in the window")
	}
}

func TestDialogFollowsItsTexts(t *testing.T) {
	title, description := ui.NewSignal("First"), ui.NewSignal("")
	tt := open(t, 600, 400, func() {
		Dialog(ui.NewSignal(true), DialogOptions{Title: title.Get, Description: description.Get}, nil)
	})
	title.Set("Second")
	description.Set("Now told")
	tt.Frame()
	if tt.HasText("First") || !tt.HasText("Second") || !tt.HasText("Now told") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func dialogSnapshotView(decorated bool) func() {
	return func() {
		padded(24, 0, func() { ui.Text("Behind the dialog") })
		Dialog(ui.NewSignal(true), DialogOptions{
			Title: fixed("Rename the chamber"), Description: fixed("The new name shows in every hall."), Decorated: decorated,
			Actions: func() {
				button("Cancel", input.Secondary)
				button("Rename", input.Primary)
			},
		}, func() { ui.TextInput(ui.NewSignal("Ophelia")).Label("Name") })
	}
}

func TestDialogSnapshot(t *testing.T) {
	snapshot(t, "dialog", 560, 360, dialogSnapshotView(true))
	snapshotAfter(t, "dialog-compact", 560, 360, core.Settings{Density: theme.Compact}, dialogSnapshotView(false), nil)
	snapshotAfter(t, "dialog-comfortable", 560, 400, core.Settings{Density: theme.Comfortable}, dialogSnapshotView(true), nil)
}
