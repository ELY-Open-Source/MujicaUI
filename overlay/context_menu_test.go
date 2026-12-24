package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func contextMenuTester(t *testing.T, a *menuApp, disabled func() bool) *ui.Tester {
	t.Helper()
	return open(t, 500, 320, func() {
		ui.Column().Style(s.Padding(20), s.Gap(8)).Children(func() {
			row := ui.Row().Style(s.Height(80), s.Width(s.Fill), s.Padding(12), s.Background(s.Palette.Surface))
			row.Children(func() { button("Letter row", input.Ghost) })
			ContextMenu(row, ContextMenuOptions{Disabled: disabled}, a.build)
		})
	})
}

func TestContextMenuOpensAtPointer(t *testing.T) {
	a := newMenuApp()
	tt := contextMenuTester(t, a, nil)
	tt.RightClickAt(ui.Point{X: 200, Y: 60})
	tt.Frame()
	r, ok := tt.Find("Rename")
	// The label sits past the menu padding and the check column.
	if !ok || r.X < 200 || r.X > 250 || r.Y < 60 || r.Y > 110 {
		t.Fatalf("menu item %+v not at the pointer (200, 60)", r)
	}
	if tt.Menu() != nil {
		t.Fatal("the system menu opened")
	}
	if !tt.Focused("Rename") {
		t.Fatal("the first item has no focus")
	}
	must(t, tt.Click("Rename"))
	if len(a.chosen) != 1 || tt.HasText("Rename") {
		t.Fatalf("chosen %q", a.chosen)
	}
}

func TestContextMenuOnInnerButtonAndEdge(t *testing.T) {
	tt := contextMenuTester(t, newMenuApp(), nil)
	b, _ := tt.Find("Letter row")
	tt.RightClickAt(ui.Point{X: b.X + 4, Y: b.Y + 4})
	if !tt.HasText("Rename") {
		t.Fatal("right click on an inner button did not open the menu")
	}
	tt.Key(0, ui.KeyEscape)
	tt.RightClickAt(ui.Point{X: 480, Y: 95})
	tt.Frame()
	last, _ := tt.Find("Burn")
	first, _ := tt.Find("Rename")
	if last.Y+last.H > 320 || first.Y > 95 || last.X+last.W > 500 {
		t.Fatalf("menu not kept in the window: first %+v last %+v", first, last)
	}
}

func TestContextMenuKeyboard(t *testing.T) {
	for _, key := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{{0, ui.KeyContextMenu}, {ui.Shift, ui.KeyF10}} {
		tt := contextMenuTester(t, newMenuApp(), nil)
		tt.Key(0, ui.KeyTab)
		tt.Key(key.mods, key.key)
		tt.Frame()
		if !tt.Focused("Rename") {
			t.Fatalf("%v: menu did not open with focus", key)
		}
		item, _ := tt.Find("Rename")
		if item.Y < 100 {
			t.Errorf("%v: keyboard menu %+v not below the focused target", key, item)
		}
		tt.Key(0, ui.KeyEscape)
		if tt.HasText("Rename") || !tt.Focused("Letter row") {
			t.Fatalf("%v: Escape did not close and restore", key)
		}
	}
}

func TestContextMenuDisabled(t *testing.T) {
	off := ui.NewSignal(true)
	tt := contextMenuTester(t, newMenuApp(), off.Get)
	tt.RightClickAt(ui.Point{X: 200, Y: 60})
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyF10)
	if tt.HasText("Rename") {
		t.Fatal("disabled context menu opened")
	}
	off.Set(false)
	tt.RightClickAt(ui.Point{X: 200, Y: 60})
	if !tt.HasText("Rename") {
		t.Fatal("enabled context menu did not open")
	}
}

func TestContextMenuChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: ContextMenu needs a target", func() { ContextMenu(ui.Element{}, ContextMenuOptions{}, nil) })
	viewPanics(t, "mujica: ContextMenu needs a build function", func() { ContextMenu(ui.Box(), ContextMenuOptions{}, nil) })
}

func TestContextMenuSnapshot(t *testing.T) {
	a := newMenuApp()
	snapshotAfterZero(t, "context_menu", 460, 320, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			row := ui.Row().Style(s.Height(36), s.Width(s.Fill), s.Padding(0, 12), s.Align(s.Center), s.Background(s.Palette.Selection))
			row.Children(func() { ui.Text("Letter to the Countess") })
			ContextMenu(row, ContextMenuOptions{}, a.build)
		})
	}, func(tt *ui.Tester) {
		tt.RightClickAt(ui.Point{X: 160, Y: 40})
		near(t, tt, "Pinned") // hover highlight on Pinned
	})
}
