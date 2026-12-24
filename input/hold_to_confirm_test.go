package input

import (
	"bytes"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHoldToConfirmStep(t *testing.T) {
	var s holdToConfirmState
	t0 := time.Unix(0, 0)
	d := time.Second
	if p, ok := s.step(true, t0, d); p != 0 || ok {
		t.Fatalf("start: %v %v", p, ok)
	}
	if p, ok := s.step(true, t0.Add(d/2), d); p != 0.5 || ok {
		t.Fatalf("half: %v %v", p, ok)
	}
	if _, ok := s.step(true, t0.Add(d), d); !ok {
		t.Fatal("full hold did not confirm")
	}
	if _, ok := s.step(true, t0.Add(2*d), d); ok {
		t.Fatal("one hold confirmed twice")
	}
	s.step(false, t0.Add(2*d), d)
	if p, _ := s.step(true, t0.Add(3*d), d); p != 0 {
		t.Fatalf("release did not restart: %v", p)
	}
}

// holdProbe shows one HoldToConfirm and counts what it confirmed.
type holdProbe struct {
	lasts *ui.Signal[time.Duration]
	off   *ui.Signal[bool]
	n     int
}

func (h *holdProbe) open(t *testing.T) *ui.Tester {
	t.Helper()
	return open(t, 400, 200, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			HoldToConfirm("Delete repo", func() { h.n++ }, HoldToConfirmOptions{Duration: h.lasts.Get}).Disabled(h.off)
		})
	})
}

func newHoldProbe(d time.Duration) *holdProbe {
	return &holdProbe{lasts: ui.NewSignal(d), off: ui.NewSignal(false)}
}

// holdAt is the middle of the button.
func holdAt(t *testing.T, tt *ui.Tester) ui.Point {
	t.Helper()
	return access(t, tt, "Delete repo").Bounds.Center()
}

func TestHoldToConfirmPointerHold(t *testing.T) {
	h := newHoldProbe(60 * time.Millisecond)
	tt := h.open(t)
	at := holdAt(t, tt)
	must(t, tt.Click("Delete repo"))
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if h.n != 0 {
		t.Fatalf("a click or key tap confirmed: %d", h.n)
	}
	tt.Press(at, 0)
	tt.Advance(20 * time.Millisecond)
	tt.Release(at)
	tt.Advance(60 * time.Millisecond)
	if h.n != 0 {
		t.Fatal("an early release confirmed")
	}
	tt.Press(at, 0)
	tt.Advance(80 * time.Millisecond)
	if got := tt.Announcements(); h.n != 1 || len(got) != 1 || got[0] != "Confirmed" {
		t.Fatalf("full hold confirmed %d times, announced %q", h.n, got)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Release(at)
	if h.n != 1 {
		t.Fatalf("one hold confirmed %d times", h.n)
	}
	h.off.Set(true)
	tt.Frame()
	tt.Press(at, 0)
	tt.Advance(80 * time.Millisecond)
	tt.Release(at)
	if h.n != 1 {
		t.Fatal("disabled hold confirmed")
	}
}

func TestHoldToConfirmSpaceHold(t *testing.T) {
	h := newHoldProbe(time.Nanosecond)
	tt := h.open(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if h.n != 0 {
		t.Fatal("Enter confirmed")
	}
	tt.KeyPress(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	tt.KeyRelease(0, ui.KeyEnter)
	if h.n != 0 {
		t.Fatal("a held Enter confirmed")
	}
	tt.Key(0, ui.KeySpace)
	if h.n != 0 {
		t.Fatal("a Space tap confirmed with no time held")
	}
	tt.KeyPress(0, ui.KeySpace)
	// Long enough for one frame to pass.
	tt.Advance(100 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if h.n != 1 {
		t.Fatalf("Space hold confirmed %d times", h.n)
	}
}

// What ends a hold early: nothing is confirmed, however long the pointer or key stays down.
func TestHoldToConfirmHoldEndsEarly(t *testing.T) {
	const lasts = 200 * time.Millisecond
	ran := 0
	for name, c := range map[string]struct {
		space bool
		end   func(tt *ui.Tester, h *holdProbe, at ui.Point)
	}{
		"the pointer leaves": {false, func(tt *ui.Tester, _ *holdProbe, at ui.Point) { tt.MoveTo(ui.Point{X: at.X, Y: 190}) }},
		"turned off":         {false, func(_ *ui.Tester, h *holdProbe, _ ui.Point) { h.off.Set(true) }},
		"Space, turned off":  {true, func(_ *ui.Tester, h *holdProbe, _ ui.Point) { h.off.Set(true) }},
		"Space, window left": {true, func(tt *ui.Tester, _ *holdProbe, _ ui.Point) { tt.SetFocused(false) }},
	} {
		h := newHoldProbe(lasts)
		tt := h.open(t)
		at := holdAt(t, tt)
		if c.space {
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
		} else {
			tt.Press(at, 0)
		}
		tt.Advance(lasts / 2)
		c.end(tt, h, at)
		tt.Advance(2 * lasts)
		if h.n != 0 || tt.Timers() != 0 {
			t.Errorf("%s: confirmed %d times, %d timers left", name, h.n, tt.Timers())
		}
		ran++
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestHoldToConfirmPointerComesBack(t *testing.T) {
	h := newHoldProbe(200 * time.Millisecond)
	tt := h.open(t)
	at := holdAt(t, tt)
	tt.Press(at, 0)
	tt.Advance(150 * time.Millisecond)
	tt.MoveTo(ui.Point{X: at.X, Y: 190})
	tt.MoveTo(at)
	tt.Advance(100 * time.Millisecond)
	if h.n != 0 {
		t.Fatal("the hold went on from before the pointer left")
	}
	tt.Advance(120 * time.Millisecond)
	if h.n != 1 {
		t.Fatalf("a new full hold confirmed %d times", h.n)
	}
}

func TestHoldToConfirmFillGrows(t *testing.T) {
	h := newHoldProbe(time.Second)
	tt := h.open(t)
	r := access(t, tt, "Delete repo").Bounds
	at := r.Center()
	// The inked part of a row of pixels below the text.
	filled := func() int {
		img, y, n := tt.Image(), int(r.Y+r.H)-4, 0
		bare := img.RGBAAt(int(r.X+r.W)-6, y)
		for x := int(r.X) + 6; x < int(r.X+r.W)-6; x++ {
			if img.RGBAAt(x, y) != bare {
				n++
			}
		}
		return n
	}
	tt.MoveTo(at)
	tt.Advance(settle)
	if n := filled(); n != 0 {
		t.Fatalf("filled at rest: %d", n)
	}
	tt.Press(at, 0)
	tt.Advance(250 * time.Millisecond)
	quarter := filled()
	tt.Advance(500 * time.Millisecond)
	if most := filled(); quarter == 0 || most < 2*quarter {
		t.Fatalf("fill %d after a quarter, %d after three", quarter, most)
	}
	tt.Release(at)
	tt.Advance(settle)
	if n := filled(); n != 0 {
		t.Fatalf("filled after the release: %d", n)
	}
}

func TestHoldToConfirmReducedMotionCountdown(t *testing.T) {
	h := newHoldProbe(time.Second)
	tt := h.open(t)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	r := access(t, tt, "Delete repo").Bounds
	at := r.Center()
	tt.MoveTo(at)
	tt.Press(at, 0)
	left := func() string {
		for _, s := range tt.Texts() {
			if strings.HasPrefix(s, "Keep holding… ") {
				return s
			}
		}
		return ""
	}
	if got := left(); got != "Keep holding… 1.0 s" {
		t.Fatalf("no countdown text: %q", tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
	if got := left(); got != "Keep holding… 0.5 s" || h.n != 0 {
		t.Fatalf("half way: %q, confirmed %d", got, h.n)
	}
	if now := access(t, tt, left()).Bounds; now != r {
		t.Fatalf("the countdown moved the button from %v to %v", r, now)
	}
	tt.Advance(600 * time.Millisecond)
	if h.n != 1 || left() != "" || !tt.HasText("Delete repo") {
		t.Fatalf("at the end: confirmed %d, texts %q", h.n, tt.Texts())
	}
}

func TestHoldToConfirmFollowsDuration(t *testing.T) {
	h := newHoldProbe(0)
	tt := h.open(t)
	at := holdAt(t, tt)
	tt.Press(at, 0)
	tt.Advance(1450 * time.Millisecond)
	if h.n != 0 {
		t.Fatal("confirmed before the default 1.5 s")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Release(at)
	if h.n != 1 {
		t.Fatalf("after 1.5 s confirmed %d times", h.n)
	}
	// A new duration holds for the hold under way too.
	h.lasts.Set(4 * time.Second)
	tt.Frame()
	tt.Press(at, 0)
	tt.Advance(time.Second)
	h.lasts.Set(1100 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if h.n != 2 {
		t.Fatalf("after a shorter duration confirmed %d times", h.n)
	}
}

func TestHoldToConfirmPanics(t *testing.T) {
	run := func() {}
	panics(t, "mujica: HoldToConfirm needs a label", func() { HoldToConfirm("", run, HoldToConfirmOptions{}) })
	panics(t, `mujica: HoldToConfirm "Wipe" requires non-nil onConfirm`, func() { HoldToConfirm("Wipe", nil, HoldToConfirmOptions{}) })
	const negative = "mujica: negative HoldToConfirm Duration"
	panics(t, negative, func() { HoldToConfirm("Wipe", run, HoldToConfirmOptions{Duration: fixed(-time.Second)}) })
	h := newHoldProbe(time.Second)
	panicsLater(t, h.open(t), negative, func() { h.lasts.Set(-time.Second) })
}

func TestHoldToConfirmHover(t *testing.T) {
	h := newHoldProbe(time.Second)
	tt := h.open(t)
	plain := picture(t, tt)
	tt.MoveTo(holdAt(t, tt))
	if bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("hover does not show")
	}
}

func TestHoldToConfirmSnapshot(t *testing.T) {
	snapshot(t, "hold_to_confirm", 400, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			HoldToConfirm("Delete project", func() {}, HoldToConfirmOptions{})
			HoldToConfirm("Wipe", func() {}, HoldToConfirmOptions{}).Disabled(true)
		})
	})
}
