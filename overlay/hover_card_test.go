package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

const hoverCardTestDelay = 150 * time.Millisecond

type hoverCardApp struct{ follows, next int }

func (a *hoverCardApp) card() {
	ui.Column().Style(s.Gap(80), s.Align(s.Start)).Children(func() {
		HoverCard(button("Lady Sakiko", input.Ghost), HoverCardOptions{OpenDelay: hoverCardTestDelay, CloseDelay: hoverCardTestDelay}, func() {
			ui.Text("Keyboardist of the court")
			input.Button("Follow", func() { a.follows++ }, input.ButtonOptions{})
		})
		input.Button("Next", func() { a.next++ }, input.ButtonOptions{})
	})
}

func newHoverCardApp(t *testing.T) (*hoverCardApp, *ui.Tester) {
	t.Helper()
	a := &hoverCardApp{}
	return a, open(t, 500, 400, func() { padded(40, 0, a.card) })
}

func hoverCardShown(tt *ui.Tester) func() bool {
	return func() bool { return tt.HasText("Keyboardist of the court") }
}

// hoverCardSettle waits past both delays so any pending open or close has happened.
func hoverCardSettle(tt *ui.Tester) {
	tt.Advance(hoverCardTestDelay + 30*time.Millisecond)
}

func TestHoverCardPointerCanEnterCard(t *testing.T) {
	a, tt := newHoverCardApp(t)
	near(t, tt, "Lady Sakiko")
	tt.Advance(hoverCardTestDelay / 2)
	if tt.HasText("Keyboardist of the court") {
		t.Fatal("opened before the delay")
	}
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatalf("card did not open: %q", tt.Texts())
	}
	// The pointer inside the card keeps it open past the close delay.
	near(t, tt, "Keyboardist of the court")
	hoverCardSettle(tt)
	if !tt.HasText("Follow") {
		t.Fatal("card closed with the pointer inside it")
	}
	must(t, tt.Click("Follow"))
	if a.follows != 1 || !tt.Focused("Follow") {
		t.Fatalf("follows %d, Follow focused %v", a.follows, tt.Focused("Follow"))
	}
	// With the focus inside, leaving keeps it; a click outside closes it.
	tt.MoveTo(ui.Point{X: 490, Y: 390})
	hoverCardSettle(tt)
	if !tt.HasText("Follow") {
		t.Fatal("card closed with the focus inside it")
	}
	tt.ClickAt(ui.Point{X: 490, Y: 390})
	if tt.HasText("Follow") {
		t.Fatal("outside click did not close the card")
	}
}

func TestHoverCardCloseDelay(t *testing.T) {
	_, tt := newHoverCardApp(t)
	near(t, tt, "Lady Sakiko")
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatal("card did not open")
	}
	tt.MoveTo(ui.Point{X: 490, Y: 390})
	tt.Advance(hoverCardTestDelay / 2)
	if !tt.HasText("Follow") {
		t.Fatal("closed without the close delay")
	}
	if !overlayUntil(tt, func() bool { return !tt.HasText("Follow") }) {
		t.Fatal("card stayed open after the close delay")
	}
	near(t, tt, "Lady Sakiko")
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatal("card did not open again")
	}
}

func TestHoverCardKeyboardEntersAndEscapes(t *testing.T) {
	a, tt := newHoverCardApp(t)
	tt.Key(0, ui.KeyTab)
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatal("no card on keyboard focus")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Follow") {
		t.Fatal("Tab did not enter the card")
	}
	tt.Key(0, ui.KeyEnter)
	if a.follows != 1 {
		t.Fatalf("follows %d", a.follows)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Follow") || !tt.Focused("Lady Sakiko") {
		t.Fatalf("Escape: card shown %v, anchor focused %v", tt.HasText("Follow"), tt.Focused("Lady Sakiko"))
	}
	hoverCardSettle(tt)
	if tt.HasText("Follow") {
		t.Fatal("dismissed card came back while focused")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") || a.next != 0 {
		t.Fatal("Tab after the card did not reach Next")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatal("card stayed dismissed after the focus left")
	}
}

func TestHoverCardInsideDialog(t *testing.T) {
	a := &hoverCardApp{}
	tt := open(t, 600, 500, func() {
		Dialog(ui.NewSignal(true), DialogOptions{Title: fixed("Court"), HideClose: yes}, a.card)
	})
	near(t, tt, "Lady Sakiko")
	if !overlayUntil(tt, hoverCardShown(tt)) {
		t.Fatal("card did not open in the dialog")
	}
	must(t, tt.Click("Follow"))
	if a.follows != 1 || !tt.Focused("Follow") {
		t.Fatalf("follows %d, focus kept on Follow %v", a.follows, tt.Focused("Follow"))
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Lady Sakiko") {
		t.Fatal("Shift+Tab from the card did not reach its anchor in the dialog")
	}
}

func TestHoverCardChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: HoverCard needs an anchor", func() { HoverCard(ui.Element{}, HoverCardOptions{}, nothing) })
	viewPanics(t, "mujica: HoverCard delays must not be negative", func() { HoverCard(ui.Box(), HoverCardOptions{OpenDelay: -1}, nothing) })
}

func TestHoverCardSnapshot(t *testing.T) {
	snapshotAfterZero(t, "hover_card", 420, 240, func() {
		padded(24, 0, func() {
			HoverCard(button("Lady Uika", input.Ghost), HoverCardOptions{OpenDelay: time.Millisecond}, func() {
				ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text("Lady Uika").Style(s.FontWeight(600))
					ui.Text("Vocalist and guitarist; keeps the ledger of the masquerade.").Style(s.TextColor(s.Palette.TextMuted))
					button("Follow", input.Outline)
				})
			})
		})
	}, func(tt *ui.Tester) {
		near(t, tt, "Lady Uika")
		if !overlayUntil(tt, func() bool { return tt.HasText("Follow") }) {
			t.Fatal("card did not open")
		}
	})
}
