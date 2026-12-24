package data

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestCollapsibleToggleAndFocus(t *testing.T) {
	open, disabled, changes := ui.NewSignal(false), ui.NewSignal(false), 0
	tt := show(t, 300, 300, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			Collapsible(open, CollapsibleOptions{Title: always("Details"), Disabled: disabled.Get}, func() {
				input.Button("Inner", func() {}, input.ButtonOptions{})
			}).OnChange(func() { changes++ })
			input.Button("After", func() {}, input.ButtonOptions{})
		})
	})
	still(tt)
	if tt.HasText("Inner") {
		t.Fatal("closed content built")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab entered hidden content")
	}
	must(t, tt.Click("Details"))
	if !open.Peek() || changes != 1 || !tt.HasText("Inner") {
		t.Fatalf("open %v changes %d", open.Peek(), changes)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inner") {
		t.Fatal("Tab skipped open content")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if open.Peek() || changes != 2 {
		t.Fatalf("Space did not close: open %v changes %d", open.Peek(), changes)
	}
	open.Set(true) // controlled from outside
	tt.Frame()
	if !tt.HasText("Inner") || changes != 2 {
		t.Fatalf("external open ignored, or reported: changes %d", changes)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Details")
	if !open.Peek() || changes != 2 {
		t.Fatal("disabled trigger toggled")
	}
}

func TestCollapsibleNeedsTitle(t *testing.T) {
	panics(t, "mujica: Collapsible needs Title or Trigger", func() {
		show(t, 100, 100, func() { Collapsible(ui.NewSignal(false), CollapsibleOptions{}, func() {}) })
	})
}

func TestCollapsibleSnapshot(t *testing.T) {
	snapshot(t, "collapsible", 400, 200, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			Collapsible(ui.NewSignal(true), CollapsibleOptions{Title: always("Rites of the evening")}, func() {
				ui.Text("Candles are lit at the seventh bell.")
			})
			Collapsible(ui.NewSignal(false), CollapsibleOptions{Title: always("Sealed records"), Disabled: always(true)}, func() {})
		})
	})
}

func TestCollapsibleClosingContentLeavesTabOrder(t *testing.T) {
	open := ui.NewSignal(true)
	tt := show(t, 300, 300, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			Collapsible(open, CollapsibleOptions{Title: always("Details")}, func() {
				input.Button("Inner", func() {}, input.ButtonOptions{})
			})
			input.Button("After", func() {}, input.ButtonOptions{})
		})
	})
	tt.Key(0, ui.KeyTab)
	was, _ := tt.Find("After")
	tt.Key(0, ui.KeySpace) // closes; the content shrinks for 120 ms
	tt.Advance(20 * time.Millisecond)
	mid, _ := tt.Find("After")
	tt.Key(0, ui.KeyTab)
	defer func() {
		tt.Advance(200 * time.Millisecond)
		if end, _ := tt.Find("After"); open.Peek() || !(was.Y > mid.Y && mid.Y > end.Y) {
			t.Errorf("expected a closing animation: open %v, After at %v, %v, %v", open.Peek(), was.Y, mid.Y, end.Y)
		}
	}()
	if !tt.Focused("After") {
		t.Fatal("Tab entered closing content")
	}
}
