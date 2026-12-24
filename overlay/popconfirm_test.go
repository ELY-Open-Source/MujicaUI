package overlay

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type popconfirmApp struct {
	open                *ui.Signal[bool]
	confirmed, canceled int
}

func newPopconfirmApp(t *testing.T, opts PopconfirmOptions) (*popconfirmApp, *ui.Tester) {
	t.Helper()
	a := &popconfirmApp{open: ui.NewSignal(false)}
	opts.Title, opts.Description = fixed("Archive this letter?"), fixed("It leaves the inbox.")
	opts.OnAction = func(id string) {
		if id != ActionConfirm {
			t.Errorf("action %q", id)
		}
		a.confirmed++
	}
	opts.OnClose = func() { a.canceled++ }
	return a, open(t, 400, 300, func() {
		padded(30, 0, func() { Popconfirm(opener("Archive", a.open), a.open, opts) })
	})
}

func TestPopconfirmConfirmByKeyboard(t *testing.T) {
	a, tt := newPopconfirmApp(t, PopconfirmOptions{})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !a.open.Peek() || !tt.Focused("Confirm") {
		t.Fatalf("open %v, Confirm focused %v", a.open.Peek(), tt.Focused("Confirm"))
	}
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 1 || a.canceled != 0 || a.open.Peek() {
		t.Fatalf("confirmed %d canceled %d open %v", a.confirmed, a.canceled, a.open.Peek())
	}
	if !tt.Focused("Archive") {
		t.Fatal("focus not restored to the anchor")
	}
}

func TestPopconfirmDangerFocusesCancel(t *testing.T) {
	a, tt := newPopconfirmApp(t, PopconfirmOptions{Danger: true})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !a.open.Peek() || !tt.Focused("Cancel") {
		t.Fatalf("open %v, Cancel focused %v", a.open.Peek(), tt.Focused("Cancel"))
	}
	tt.Key(0, ui.KeyEnter)
	if a.confirmed != 0 || a.open.Peek() {
		t.Fatalf("second Enter: confirmed %d open %v", a.confirmed, a.open.Peek())
	}
}

func TestPopconfirmCancelPaths(t *testing.T) {
	a, tt := newPopconfirmApp(t, PopconfirmOptions{})
	must(t, tt.Click("Archive"))
	must(t, tt.Click("Cancel"))
	must(t, tt.Click("Archive"))
	tt.Key(0, ui.KeyEscape)
	must(t, tt.Click("Archive"))
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	if a.canceled != 3 || a.confirmed != 0 || a.open.Peek() {
		t.Fatalf("canceled %d confirmed %d open %v", a.canceled, a.confirmed, a.open.Peek())
	}
}

func TestPopconfirmKeepsActionsInWindow(t *testing.T) {
	long := strings.Repeat("The east gate stays unwatched tonight. ", 60)
	tt := open(t, 400, 300, func() {
		padded(30, 0, func() {
			Popconfirm(button("Archive", input.Primary), ui.NewSignal(true), PopconfirmOptions{Title: fixed("Archive?"), Description: fixed(long)})
		})
	})
	tt.Frame()
	overlayInWindow(t, tt, 400, 300, "Confirm", "Cancel")
}

func TestPopconfirmChecksItsInput(t *testing.T) {
	shown := ui.NewSignal(true)
	viewPanics(t, "mujica: Popconfirm needs an anchor", func() { Popconfirm(ui.Element{}, shown, PopconfirmOptions{}) })
	viewPanics(t, "mujica: Popconfirm needs a Title", func() { Popconfirm(ui.Box(), shown, PopconfirmOptions{}) })
}

func TestPopconfirmSnapshot(t *testing.T) {
	snapshot(t, "popconfirm", 420, 220, func() {
		padded(24, 0, func() {
			Popconfirm(button("Dismiss the guard", input.Secondary), ui.NewSignal(true),
				PopconfirmOptions{Title: fixed("Dismiss the guard?"), Description: fixed("The east gate stays unwatched tonight."), Danger: true})
		})
	})
}
