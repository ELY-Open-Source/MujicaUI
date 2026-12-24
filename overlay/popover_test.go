package overlay

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type popoverApp struct {
	open            *ui.Signal[bool]
	behind, applied int
}

func newPopoverApp(t *testing.T, top float32) (*popoverApp, *ui.Tester) {
	t.Helper()
	a := &popoverApp{open: ui.NewSignal(false)}
	return a, open(t, 400, 300, func() {
		ui.Column().Style(s.Padding(top, 0, 0, 40), s.Gap(8)).Children(func() {
			b := input.Button("Filter", func() { a.open.Set(!a.open.Peek()) }, input.ButtonOptions{})
			input.Button("Behind", func() { a.behind++ }, input.ButtonOptions{})
			Popover(b, a.open, PopoverOptions{Title: fixed("Filter rows")}, func() {
				input.Button("Apply", func() {
					a.applied++
					a.open.Set(false)
				}, input.ButtonOptions{})
			})
		})
	})
}

func TestPopoverOpensBelowAndFlips(t *testing.T) {
	a, tt := newPopoverApp(t, 20)
	must(t, tt.Click("Filter"))
	tt.Frame()
	anchor, panel := bounds(t, tt, ui.RoleButton, "Filter"), bounds(t, tt, ui.RolePopup, "Filter rows")
	if !a.open.Peek() || panel.Y < anchor.Y+anchor.H {
		t.Fatalf("below: open %v panel %+v anchor %+v", a.open.Peek(), panel, anchor)
	}
	_, tt = newPopoverApp(t, 240)
	must(t, tt.Click("Filter"))
	tt.Frame()
	anchor, panel = bounds(t, tt, ui.RoleButton, "Filter"), bounds(t, tt, ui.RolePopup, "Filter rows")
	if panel.Y+panel.H > anchor.Y {
		t.Fatalf("no flip: panel %+v anchor %+v", panel, anchor)
	}
}

func TestPopoverOutsideClickAndEscape(t *testing.T) {
	a, tt := newPopoverApp(t, 20)
	must(t, tt.Click("Filter"))
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	if a.open.Peek() || a.behind != 0 {
		t.Fatalf("outside click: open %v behind %d", a.open.Peek(), a.behind)
	}
	must(t, tt.Click("Filter"))
	tt.Key(0, ui.KeyTab) // focus follows the anchor into the panel
	if !tt.Focused("Apply") {
		t.Fatal("Tab did not enter the popover")
	}
	tt.Key(0, ui.KeyEscape)
	if a.open.Peek() || !tt.Focused("Filter") {
		t.Fatalf("Escape: open %v anchor focused %v", a.open.Peek(), tt.Focused("Filter"))
	}
	must(t, tt.Click("Filter"))
	must(t, tt.Click("Apply"))
	if a.applied != 1 || a.open.Peek() {
		t.Fatalf("applied %d open %v", a.applied, a.open.Peek())
	}
}

func TestPopoverFitsWindow(t *testing.T) {
	tt := open(t, 400, 300, func() {
		padded(30, 0, func() {
			Popover(button("Filter", input.Primary), ui.NewSignal(true), PopoverOptions{Width: 1000, Label: "Panel"}, func() {
				ui.Text(strings.Repeat("Long row of guests. ", 200))
				button("Bottom", input.Primary)
			})
		})
	})
	tt.Frame()
	panel := bounds(t, tt, ui.RolePopup, "Panel")
	if panel.W == 0 || panel.W > 400 || panel.X < 0 || panel.Y+panel.H > 300 {
		t.Fatalf("panel %+v outside the 400×300 window", panel)
	}
}

func TestPopoverChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: Popover needs an anchor", func() { Popover(ui.Element{}, ui.NewSignal(true), PopoverOptions{}, nil) })
}

func TestPopoverSnapshot(t *testing.T) {
	snapshot(t, "popover", 420, 260, func() {
		padded(24, 0, func() {
			Popover(button("Guests", input.Secondary), ui.NewSignal(true), PopoverOptions{Title: fixed("Guest list"), Width: 240}, func() {
				ui.Text("Twelve guests confirmed; three await a reply.").Style(s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}
