package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type overlayApp struct {
	open           *ui.Signal[bool]
	behind, closed int
}

func newOverlayApp(t *testing.T, opts OverlayOptions) (*overlayApp, *ui.Tester) {
	t.Helper()
	a := &overlayApp{open: ui.NewSignal(false)}
	opts.Label = "Panel"
	opts.OnClose = func() { a.closed++ }
	tt := open(t, 600, 400, func() {
		ui.Row().Style(s.Padding(20), s.Gap(8)).Children(func() {
			opener("Show", a.open)
			input.Button("Behind", func() { a.behind++ }, input.ButtonOptions{})
		})
		Overlay(a.open, opts, func() {
			ui.Text("Layer")
			input.Button("Done", func() { a.open.Set(false) }, input.ButtonOptions{})
		})
	})
	must(t, tt.Click("Show"))
	tt.Frame()
	return a, tt
}

func TestOverlayPlaces(t *testing.T) {
	for _, modal := range []bool{false, true} {
		for _, tc := range []struct {
			place  OverlayPlace
			fx, fy float32
		}{{OverlayCenter, 0.5, 0.5}, {OverlayTopLeft, 0, 0}, {OverlayBottomRight, 1, 1}, {OverlayTop, 0.5, 0}} {
			_, tt := newOverlayApp(t, OverlayOptions{Place: tc.place, Modal: modal})
			p := bounds(t, tt, ui.RoleDialog, "Panel")
			wantX := 16 + (600-32-p.W)*tc.fx
			wantY := 16 + (400-32-p.H)*tc.fy
			if p.W == 0 || abs(p.X-wantX) > 1 || abs(p.Y-wantY) > 1 {
				t.Errorf("modal %v place %d: panel %+v, want at (%v, %v)", modal, tc.place, p, wantX, wantY)
			}
		}
	}
}

func abs(v float32) float32 { return max(v, -v) }

func TestOverlayModal(t *testing.T) {
	a, tt := newOverlayApp(t, OverlayOptions{Modal: true, Dim: true})
	if !tt.Focused("Done") {
		t.Fatal("modal overlay did not take the focus")
	}
	r, ok := tt.Find("Behind")
	if !ok {
		t.Fatal("no Behind button")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) // the backdrop covers it
	if a.behind != 0 || a.open.Peek() || a.closed != 1 {
		t.Fatalf("backdrop: behind %d open %v closed %d", a.behind, a.open.Peek(), a.closed)
	}
	if !tt.Focused("Show") {
		t.Fatal("focus not restored")
	}
}

func TestOverlayNonModal(t *testing.T) {
	a, tt := newOverlayApp(t, OverlayOptions{Place: OverlayBottomRight})
	must(t, tt.Click("Behind"))
	if a.behind != 1 || !a.open.Peek() {
		t.Fatalf("behind %d open %v", a.behind, a.open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || a.closed != 1 {
		t.Fatal("Escape did not close")
	}
}

func TestOverlayEscapeClosesTopNonModalLayerFirst(t *testing.T) {
	bottom, top := ui.NewSignal(false), ui.NewSignal(false)
	tt := open(t, 600, 400, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Right(10), s.Top(10)).Children(func() {
			input.Button("Show", func() {
				top.Set(bottom.Peek())
				bottom.Set(true)
			}, input.ButtonOptions{})
		})
		Overlay(top, OverlayOptions{Place: OverlayBottomRight}, func() { ui.Text("Top layer") })
		Drawer(bottom, DrawerOptions{Title: fixed("Bottom layer"), NonModal: true, Side: DrawerLeft}, nil)
	})
	must(t, tt.Click("Show"))
	must(t, tt.Click("Show")) // the overlay opens after the drawer, though built before it
	if !bottom.Peek() || !top.Peek() {
		t.Fatalf("bottom %v top %v", bottom.Peek(), top.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if top.Peek() || !bottom.Peek() {
		t.Fatalf("first Escape: top %v bottom %v", top.Peek(), bottom.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if bottom.Peek() {
		t.Fatal("second Escape did not close the drawer")
	}
}

func TestOverlayNonModalRestoresFocusToItsPlace(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, 600, 400, func() {
		ui.Column().Children(func() {
			button("First", input.Primary)
			Overlay(shown, OverlayOptions{}, func() { button("Inside", input.Primary) })
			button("Next", input.Primary)
		})
	})
	must(t, tt.Click("Inside"))
	tt.Key(0, ui.KeyEscape)
	if shown.Peek() {
		t.Fatal("Escape did not close")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("focus lost on close instead of staying at the overlay's place")
	}
}

func TestOverlayChecksItsInput(t *testing.T) {
	shown := ui.NewSignal(true)
	viewPanics(t, "mujica: Overlay Dim requires Modal", func() { Overlay(shown, OverlayOptions{Dim: true}, nothing) })
	viewPanics(t, "mujica: Overlay Place out of range", func() { Overlay(shown, OverlayOptions{Place: 20}, nothing) })
	viewPanics(t, `overlay: Overlay "Now playing" requires non-nil content`, func() { Overlay(shown, OverlayOptions{Label: "Now playing"}, nil) })
}

func TestOverlaySnapshot(t *testing.T) {
	snapshot(t, "overlay", 480, 260, func() {
		padded(24, 0, func() { ui.Text("Score of the second act") })
		Overlay(ui.NewSignal(true), OverlayOptions{Place: OverlayBottomRight, Label: "Now playing"}, func() {
			ui.Text("Now playing").Style(s.FontWeight(600))
			ui.Text("Symbol I: △").Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}
