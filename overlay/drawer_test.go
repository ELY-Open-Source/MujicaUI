package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type drawerApp struct {
	open            *ui.Signal[bool]
	clicked, closed int
}

func newDrawerApp(t *testing.T, opts DrawerOptions) (*drawerApp, *ui.Tester) {
	t.Helper()
	a := &drawerApp{open: ui.NewSignal(false)}
	opts.Title = fixed("Filters panel")
	opts.OnClose = func() { a.closed++ }
	tt := open(t, 800, 500, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			opener("Filters", a.open)
			input.Button("Behind", func() { a.clicked++ }, input.ButtonOptions{})
		})
		Drawer(a.open, opts, func() { button("Apply", input.Primary) })
	})
	must(t, tt.Click("Filters"))
	tt.Frame()
	return a, tt
}

func TestDrawerSides(t *testing.T) {
	for _, tc := range []struct {
		side DrawerSide
		want ui.Rect
	}{
		{DrawerRight, ui.Rect{X: 440, W: 360, H: 500}},
		{DrawerLeft, ui.Rect{W: 360, H: 500}},
		{DrawerTop, ui.Rect{W: 800, H: 280}},
		{DrawerBottom, ui.Rect{Y: 220, W: 800, H: 280}},
	} {
		for _, nonModal := range []bool{false, true} {
			_, tt := newDrawerApp(t, DrawerOptions{Side: tc.side, NonModal: nonModal})
			if got := bounds(t, tt, ui.RoleDialog, "Filters panel"); got != tc.want {
				t.Errorf("side %d nonModal %v: panel %+v", tc.side, nonModal, got)
			}
		}
	}
}

func TestDrawerSizeLimits(t *testing.T) {
	_, tt := newDrawerApp(t, DrawerOptions{Size: 5000})
	if w := bounds(t, tt, ui.RoleDialog, "Filters panel").W; w != 720 {
		t.Errorf("oversize width %v, want 720 (90%%)", w)
	}
	tt.Resize(400, 500)
	if w := bounds(t, tt, ui.RoleDialog, "Filters panel").W; w != 360 {
		t.Errorf("oversize width %v in a window of 400, want 360 (90%%)", w)
	}
	_, tt = newDrawerApp(t, DrawerOptions{Size: 40})
	if w := bounds(t, tt, ui.RoleDialog, "Filters panel").W; w != 160 {
		t.Errorf("undersize width %v, want 160", w)
	}
}

func TestDrawerModalTrapsAndRestores(t *testing.T) {
	a, tt := newDrawerApp(t, DrawerOptions{})
	_ = tt.Click("Behind")
	if a.clicked != 0 {
		t.Fatal("modal drawer let a click through")
	}
	a.open.Set(true)
	tt.Frame()
	if !tt.Focused("Close") {
		t.Fatal("focus not in the drawer")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Close") {
		t.Fatal("tab left the modal drawer")
	}
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || !tt.Focused("Filters") {
		t.Fatalf("Escape: open %v, opener focused %v", a.open.Peek(), tt.Focused("Filters"))
	}
}

func TestDrawerNonModalLeavesWindowUsable(t *testing.T) {
	a, tt := newDrawerApp(t, DrawerOptions{NonModal: true})
	must(t, tt.Click("Behind"))
	if a.clicked != 1 || !a.open.Peek() {
		t.Fatalf("clicked %d open %v", a.clicked, a.open.Peek())
	}
	must(t, tt.Click("Close"))
	if a.open.Peek() || a.closed != 1 {
		t.Fatalf("close button: open %v closed %d", a.open.Peek(), a.closed)
	}
	a.open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || a.closed != 2 {
		t.Fatal("Escape did not close the non-modal drawer")
	}
}

func TestDrawerChecksItsInput(t *testing.T) {
	shown := ui.NewSignal(true)
	viewPanics(t, "mujica: Drawer needs a Title", func() { Drawer(shown, DrawerOptions{}, nil) })
	viewPanics(t, "mujica: Drawer Side out of range", func() { Drawer(shown, DrawerOptions{Title: fixed("T"), Side: 9}, nil) })
	viewPanics(t, "mujica: Drawer Size is negative", func() { Drawer(shown, DrawerOptions{Title: fixed("T"), Size: -1}, nil) })
}

func TestDrawerSnapshot(t *testing.T) {
	snapshot(t, "drawer", 640, 360, func() {
		padded(24, 0, func() { ui.Text("The gallery behind") })
		Drawer(ui.NewSignal(true), DrawerOptions{Title: fixed("Seating chart"), Size: 300, Actions: func() {
			button("Reset", input.Secondary)
			button("Apply", input.Primary)
		}}, func() {
			ui.Text("Guests are placed by rank, then by arrival.").Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}
