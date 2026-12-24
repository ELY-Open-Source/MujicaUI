package overlay

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type menuApp struct {
	chosen                      []string
	pinned, locked, pinDisabled *ui.Signal[bool]
}

func newMenuApp() *menuApp {
	return &menuApp{pinned: ui.NewSignal(false), locked: ui.NewSignal(false), pinDisabled: ui.NewSignal(false)}
}

func (a *menuApp) choose(name string) func() {
	return func() { a.chosen = append(a.chosen, name) }
}

func (a *menuApp) build(m *PopupMenu) {
	m.Group("Letter", func() {
		m.Item("Rename", PopupMenuItemOptions{}, a.choose("Rename"))
		m.Check("Pinned", a.pinned, PopupMenuItemOptions{KeepOpen: true, Disabled: a.pinDisabled.Get}).OnChange(a.choose("Pinned"))
	})
	m.Group("Move", func() {
		m.Submenu("Move to", PopupMenuItemOptions{}, func(m *PopupMenu) {
			for _, f := range []string{"Archive", "Drafts"} {
				m.Item(f, PopupMenuItemOptions{}, a.choose(f))
			}
		})
	})
	m.Separator()
	m.Item("Burn", PopupMenuItemOptions{Disabled: func() bool { return !a.locked.Get() }}, a.choose("Burn"))
}

func (a *menuApp) view() {
	padded(20, 8, func() {
		DropdownMenu("Actions", DropdownMenuOptions{}, a.build)
		button("After", input.Primary)
	})
}

func newMenuTester(t *testing.T) (*menuApp, *ui.Tester) {
	t.Helper()
	a := newMenuApp()
	return a, open(t, 500, 400, a.view)
}

func TestDropdownMenuChooseClosesAndRestores(t *testing.T) {
	a, tt := newMenuTester(t)
	must(t, tt.Click("Actions"))
	if !tt.HasText("Letter") || !tt.Focused("Rename") {
		t.Fatalf("menu not open with focus on the first item: %q", tt.Texts())
	}
	must(t, tt.Click("Rename"))
	if !slices.Equal(a.chosen, []string{"Rename"}) || tt.HasText("Letter") {
		t.Fatalf("chosen %q, still open %v", a.chosen, tt.HasText("Letter"))
	}
	if !tt.Focused("Actions") {
		t.Fatal("focus not back on the trigger")
	}
}

func TestDropdownMenuCheckKeepsOpenAndDisabledBlocks(t *testing.T) {
	a, tt := newMenuTester(t)
	must(t, tt.Click("Actions"))
	must(t, tt.Click("Pinned"))
	if !a.pinned.Peek() || !tt.HasText("Letter") {
		t.Fatalf("pinned %v, open %v", a.pinned.Peek(), tt.HasText("Letter"))
	}
	_ = tt.Click("Burn")
	if !slices.Equal(a.chosen, []string{"Pinned"}) || !tt.HasText("Letter") {
		t.Fatalf("disabled item acted: %q", a.chosen)
	}
}

func TestPopupMenuCheckFollowsAndReportsOnlyTheUser(t *testing.T) {
	a, tt := newMenuTester(t)
	must(t, tt.Click("Actions"))
	a.pinned.Set(true)
	tt.Frame()
	if info, ok := tt.AccessNamed("Pinned"); !ok || !tt.Checked("Pinned") || len(a.chosen) != 0 {
		t.Fatalf("Set from outside: %+v checked %v changes %q", info, tt.Checked("Pinned"), a.chosen)
	}
	must(t, tt.Click("Pinned"))
	if a.pinned.Peek() || len(a.chosen) != 1 {
		t.Fatalf("click: pinned %v changes %q", a.pinned.Peek(), a.chosen)
	}
}

func TestPopupMenuCheckClosingTheMenuReports(t *testing.T) {
	pinned, changes := ui.NewSignal(false), 0
	tt := open(t, 400, 300, func() {
		DropdownMenu("Actions", DropdownMenuOptions{}, func(m *PopupMenu) {
			m.Check("Pinned", pinned, PopupMenuItemOptions{}).OnChange(func() { changes++ })
		})
	})
	must(t, tt.Click("Actions"))
	must(t, tt.Click("Pinned"))
	if !pinned.Peek() || changes != 1 || tt.HasText("Pinned") {
		t.Fatalf("pinned %v changes %d open %v", pinned.Peek(), changes, tt.HasText("Pinned"))
	}
}

func TestDropdownMenuKeyboard(t *testing.T) {
	a, tt := newMenuTester(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Rename") {
		t.Fatal("Down did not open the menu on the first item")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Move to") {
		t.Fatal("arrows did not reach Move to")
	}
	tt.Key(0, ui.KeyDown) // Burn is disabled: wraps to Rename
	if !tt.Focused("Rename") {
		t.Fatal("arrow did not skip the disabled item")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Archive") {
		t.Fatalf("Right did not enter the submenu: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Move to") || tt.HasText("Archive") {
		t.Fatal("Left did not close the submenu")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(a.chosen, []string{"Drafts"}) || tt.HasText("Letter") {
		t.Fatalf("submenu choice %q, open %v", a.chosen, tt.HasText("Letter"))
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Letter") {
		t.Fatal("Enter did not open the menu")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Letter") || !tt.Focused("Actions") {
		t.Fatal("Escape did not close and restore")
	}
}

func TestDropdownMenuIgnoresAHeldEnter(t *testing.T) {
	a, tt := newMenuTester(t)
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	if len(a.chosen) != 0 || !tt.HasText("Letter") {
		t.Fatalf("held Enter chose %q, open %v", a.chosen, tt.HasText("Letter"))
	}
}

func TestDropdownMenuSubmenuFlips(t *testing.T) {
	a := newMenuApp()
	tt := open(t, 420, 400, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(20)).Children(func() {
			DropdownMenu("Actions", DropdownMenuOptions{}, a.build)
		})
	})
	must(t, tt.Click("Actions"))
	r, _ := tt.Find("Move to")
	near(t, tt, "Move to")
	tt.Frame()
	sub, ok := tt.Find("Archive")
	if !ok || sub.X+sub.W > 420 || sub.X > r.X {
		t.Fatalf("submenu %+v not flipped left of %+v", sub, r)
	}
}

func TestDropdownMenuCheckDisabledUnderFocusKeepsValue(t *testing.T) {
	a, tt := newMenuTester(t)
	must(t, tt.Click("Actions"))
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Pinned") {
		t.Fatal("Pinned not focused")
	}
	a.pinDisabled.Set(true) // no frame before the key
	tt.Key(0, ui.KeySpace)
	if a.pinned.Peek() || len(a.chosen) != 0 {
		t.Fatalf("disabled check flipped: pinned %v chosen %q", a.pinned.Peek(), a.chosen)
	}
}

func TestDropdownMenuWideSubmenuStaysInWindow(t *testing.T) {
	wide := strings.Repeat("Wide ", 30)
	tt := open(t, 800, 400, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(20, 0, 0, 200)).Children(func() {
			DropdownMenu("Actions", DropdownMenuOptions{}, func(m *PopupMenu) {
				m.Item(wide, PopupMenuItemOptions{}, nothing)
				m.Submenu("Move to", PopupMenuItemOptions{}, func(m *PopupMenu) {
					m.Item(wide+"archive", PopupMenuItemOptions{}, nothing)
				})
			})
		})
	})
	must(t, tt.Click("Actions"))
	near(t, tt, "Move to")
	tt.Frame()
	sub, ok := tt.Find(wide + "archive")
	if !ok {
		t.Fatal("submenu did not open")
	}
	if sub.X < 4 || sub.X+sub.W > 796 {
		t.Fatalf("submenu item %+v outside the 800 DIP window", sub)
	}
}

func TestDropdownMenuDisabled(t *testing.T) {
	a, off := newMenuApp(), ui.NewSignal(true)
	tt := open(t, 300, 300, func() { DropdownMenu("Actions", DropdownMenuOptions{}, a.build).Disabled(off) })
	_ = tt.Click("Actions")
	if tt.HasText("Letter") {
		t.Fatal("disabled trigger opened")
	}
	off.Set(false)
	tt.Frame()
	must(t, tt.Click("Actions"))
	if !tt.HasText("Letter") {
		t.Fatal("enabled trigger did not open")
	}
	off.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Letter") {
		t.Fatal("the menu of a disabled trigger stayed open")
	}
}

func TestDropdownMenuTabInSubmenuClosesMenu(t *testing.T) {
	_, tt := newMenuTester(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Archive") {
		t.Fatal("submenu not entered")
	}
	tt.Key(0, ui.KeyTab)
	if tt.HasText("Archive") || tt.HasText("Rename") {
		t.Fatal("Tab in a submenu left the menu open")
	}
	if !tt.Focused("Actions") {
		t.Fatal("focus did not return to the trigger")
	}
}

func TestPopupMenuOpenLeavesTheAnchorItsHandlers(t *testing.T) {
	a, shown, clicks := newMenuApp(), ui.NewSignal(false), 0
	tt := open(t, 500, 400, func() {
		padded(20, 0, func() {
			b := input.Button("Account", func() {
				clicks++
				shown.Set(true)
			}, input.ButtonOptions{})
			PopupMenuOpen(b, shown, a.build)
		})
	})
	must(t, tt.Click("Account"))
	if clicks != 1 || !tt.Focused("Rename") {
		t.Fatalf("clicks %d, texts %q", clicks, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 490, Y: 390})
	if shown.Peek() || tt.HasText("Rename") {
		t.Fatal("outside click did not close the menu")
	}
	if !tt.Focused("Account") || clicks != 1 {
		t.Fatalf("focus on Account %v, clicks %d", tt.Focused("Account"), clicks)
	}
}

func TestPopupMenuChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: DropdownMenu needs a build function", func() { DropdownMenu("x", DropdownMenuOptions{}, nil) })
	viewPanics(t, "mujica: DropdownMenu needs a label or Label", func() { DropdownMenu("", DropdownMenuOptions{}, func(*PopupMenu) {}) })
	shown := func(build func(m *PopupMenu)) func() {
		return func() { PopupMenuOpen(ui.Box(), ui.NewSignal(true), build) }
	}
	viewPanics(t, `overlay: PopupMenu Item "Rename" requires non-nil onClick`, shown(func(m *PopupMenu) { m.Item("Rename", PopupMenuItemOptions{}, nil) }))
	viewPanics(t, `overlay: PopupMenu Check "Pinned" requires non-nil checked signal`, shown(func(m *PopupMenu) { m.Check("Pinned", nil, PopupMenuItemOptions{}) }))
	viewPanics(t, "mujica: PopupMenu Submenu needs a build function", shown(func(m *PopupMenu) { m.Submenu("Move", PopupMenuItemOptions{}, nil) }))
}

func TestDropdownMenuSnapshot(t *testing.T) {
	a := newMenuApp()
	a.pinned.Set(true)
	snapshotAfterZero(t, "dropdown_menu", 520, 320, func() {
		padded(20, 0, func() { DropdownMenu("Actions", DropdownMenuOptions{}, a.build) })
	}, func(tt *ui.Tester) {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown) // opens with the first item focused
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyRight) // opens Move to, focus ring on Archive
		if !tt.Focused("Archive") {
			t.Fatal("submenu did not open")
		}
	})
}
