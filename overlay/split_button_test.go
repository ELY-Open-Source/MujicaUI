package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type splitApp struct {
	off    *ui.Signal[bool]
	runs   int
	chosen string
}

func newSplitApp(t *testing.T, off bool) (*splitApp, *ui.Tester) {
	t.Helper()
	a := &splitApp{off: ui.NewSignal(off)}
	return a, open(t, 500, 300, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			SplitButton("Save", func() { a.runs++ }, SplitButtonOptions{}, func(m *PopupMenu) {
				for _, label := range []string{"Save as…", "Save all"} {
					m.Item(label, PopupMenuItemOptions{}, func() { a.chosen = label })
				}
			}).Disabled(a.off)
		})
	})
}

func TestSplitButtonMainAndMenu(t *testing.T) {
	a, tt := newSplitApp(t, false)
	main, _ := tt.Find("Save")
	must(t, tt.Click("Save"))
	if a.runs != 1 || tt.HasText("Save all") {
		t.Fatalf("main click: runs %d, menu open %v", a.runs, tt.HasText("Save all"))
	}
	must(t, tt.Click("More options"))
	if item, _ := tt.Find("Save as…"); item.X > main.X+50 || item.Y < main.Y+main.H {
		t.Fatalf("menu item %+v not below the start of the button %+v", item, main)
	}
	must(t, tt.Click("Save all"))
	if a.chosen != "Save all" || a.runs != 1 || tt.HasText("Save as…") {
		t.Fatalf("menu choice %q runs %d", a.chosen, a.runs)
	}
}

func TestSplitButtonKeyboardHalves(t *testing.T) {
	a, tt := newSplitApp(t, false)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Save") {
		t.Fatal("first Tab misses the main half")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("More options") {
		t.Fatal("second Tab misses the menu half")
	}
	tt.Key(0, ui.KeyDown)
	if a.runs != 1 || !tt.HasText("Save as…") {
		t.Fatalf("runs %d, menu %v", a.runs, tt.HasText("Save as…"))
	}
	tt.Key(0, ui.KeyEnter)
	if a.chosen != "Save as…" {
		t.Fatalf("Enter chose %q", a.chosen)
	}
	if !tt.Focused("More options") {
		t.Fatal("focus not back on the menu half")
	}
}

func TestSplitButtonDisabled(t *testing.T) {
	a, tt := newSplitApp(t, true)
	_ = tt.Click("Save")
	_ = tt.Click("More options")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if a.runs != 0 || tt.HasText("Save all") {
		t.Fatalf("disabled: runs %d menu %v", a.runs, tt.HasText("Save all"))
	}
	a.off.Set(false)
	tt.Frame()
	must(t, tt.Click("More options"))
	a.off.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Save all") {
		t.Fatal("the menu of a disabled button stayed open")
	}
}

func TestSplitButtonChecksItsInput(t *testing.T) {
	menu := func(*PopupMenu) {}
	viewPanics(t, "mujica: SplitButton Variant 4 must be Primary or Secondary", func() {
		SplitButton("x", nothing, SplitButtonOptions{Variant: input.Danger}, menu)
	})
	viewPanics(t, "mujica: SplitButton needs a label and a menu", func() { SplitButton("x", nothing, SplitButtonOptions{}, nil) })
	viewPanics(t, `overlay: SplitButton "x" requires non-nil onClick`, func() { SplitButton("x", nil, SplitButtonOptions{}, menu) })
}

func TestSplitButtonSnapshot(t *testing.T) {
	snapshot(t, "split_button", 460, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			menu := func(m *PopupMenu) { m.Item("Other", PopupMenuItemOptions{}, nothing) }
			SplitButton("Publish", nothing, SplitButtonOptions{}, menu)
			SplitButton("Export", nothing, SplitButtonOptions{Variant: input.Secondary}, menu)
			SplitButton("Merge", nothing, SplitButtonOptions{}, menu).Disabled(true)
		})
	})
}
