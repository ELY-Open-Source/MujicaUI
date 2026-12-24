package overlay

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

// overlayCase drives one component open and closed through real input.
type overlayCase struct {
	name        string
	view        func(open *ui.Signal[bool])
	open, close func(tt *ui.Tester)
	marker      string
}

func overlayCases(t *testing.T) []overlayCase {
	clickAnchor := func(tt *ui.Tester) { _ = tt.Click("Anchor") }
	escape := func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }
	hover := func(tt *ui.Tester) { near(t, tt, "Anchor") }
	leave := func(tt *ui.Tester) { tt.MoveTo(ui.Point{X: 590, Y: 390}) }
	anchor := func(open *ui.Signal[bool]) ui.Element { return opener("Anchor", open) }
	body := func() { ui.Text("Layer body") }
	return []overlayCase{
		{"Dialog", func(open *ui.Signal[bool]) {
			anchor(open)
			Dialog(open, DialogOptions{Title: fixed("T")}, body)
		}, clickAnchor, escape, "Layer body"},
		{"AlertDialog", func(open *ui.Signal[bool]) {
			anchor(open)
			AlertDialog(open, AlertDialogOptions{Title: fixed("Layer body"), ConfirmText: fixed("x")})
		}, clickAnchor, escape, "Layer body"},
		{"Drawer", func(open *ui.Signal[bool]) {
			anchor(open)
			Drawer(open, DrawerOptions{Title: fixed("T")}, body)
		}, clickAnchor, escape, "Layer body"},
		{"DrawerNonModal", func(open *ui.Signal[bool]) {
			anchor(open)
			Drawer(open, DrawerOptions{Title: fixed("T"), NonModal: true}, body)
		}, clickAnchor, escape, "Layer body"},
		{"Popover", func(open *ui.Signal[bool]) {
			Popover(anchor(open), open, PopoverOptions{}, body)
		}, clickAnchor, escape, "Layer body"},
		{"Tooltip", func(open *ui.Signal[bool]) {
			Tooltip(anchor(open), "Layer body", TooltipOptions{Delay: time.Millisecond})
		}, hover, leave, "Layer body"},
		{"HoverCard", func(open *ui.Signal[bool]) {
			HoverCard(anchor(open), HoverCardOptions{OpenDelay: time.Millisecond, CloseDelay: time.Millisecond}, body)
		}, hover, leave, "Layer body"},
		{"DropdownMenu", func(*ui.Signal[bool]) {
			DropdownMenu("Anchor", DropdownMenuOptions{}, newMenuApp().build)
		}, clickAnchor, escape, "Rename"},
		{"SplitButton", func(*ui.Signal[bool]) {
			SplitButton("Main", nothing, SplitButtonOptions{MenuLabel: "Anchor"}, newMenuApp().build)
		}, clickAnchor, escape, "Rename"},
		{"ContextMenu", func(*ui.Signal[bool]) {
			row := ui.Row()
			row.Children(func() { button("Anchor", input.Primary) })
			ContextMenu(row, ContextMenuOptions{}, newMenuApp().build)
		}, func(tt *ui.Tester) {
			clickAnchor(tt)
			tt.Key(ui.Shift, ui.KeyF10)
		}, escape, "Rename"},
		{"Popconfirm", func(open *ui.Signal[bool]) {
			Popconfirm(anchor(open), open, PopconfirmOptions{Title: fixed("Layer body")})
		}, clickAnchor, escape, "Layer body"},
		{"Overlay", func(open *ui.Signal[bool]) {
			anchor(open)
			Overlay(open, OverlayOptions{Modal: true}, body)
		}, clickAnchor, escape, "Layer body"},
	}
}

// TestOverlayLifecycle opens and closes every overlay 100 times; goroutines, heap objects, timers and elements must not grow.
func TestOverlayLifecycle(t *testing.T) {
	for _, oc := range overlayCases(t) {
		shownNow := ui.NewSignal(false)
		tt := open(t, 600, 400, func() { oc.view(shownNow) })
		shown := func() bool { return tt.HasText(oc.marker) }
		cycle := func(i int) {
			oc.open(tt)
			if !overlayUntil(tt, shown) {
				t.Fatalf("%s: cycle %d did not open", oc.name, i)
			}
			oc.close(tt)
			if !overlayUntil(tt, func() bool { return !shown() }) {
				t.Fatalf("%s: cycle %d did not close", oc.name, i)
			}
		}
		for i := range 20 {
			cycle(i)
		}
		texts, timers := len(tt.Texts()), tt.Timers()
		before := heapObjects()
		goroutines := runtime.NumGoroutine()
		for i := range 100 {
			cycle(i)
		}
		if got := len(tt.Texts()); got != texts {
			t.Errorf("%s: texts %d -> %d", oc.name, texts, got)
		}
		if got := tt.Timers(); got > timers {
			t.Errorf("%s: timers %d -> %d", oc.name, timers, got)
		}
		if g := overlayGoroutines(goroutines); g > goroutines {
			t.Errorf("%s: goroutines %d -> %d", oc.name, goroutines, g)
		}
		if after := heapObjects(); after > before+2000 {
			t.Errorf("%s: heap objects %d -> %d", oc.name, before, after)
		}
	}
}

// overlayGoroutines waits up to 2 s for the goroutine count to fall to want, and returns it.
func overlayGoroutines(want int) int {
	end := time.Now().Add(2 * time.Second)
	g := runtime.NumGoroutine()
	for g > want && time.Now().Before(end) {
		time.Sleep(10 * time.Millisecond)
		g = runtime.NumGoroutine()
	}
	return g
}

func heapObjects() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapObjects
}
