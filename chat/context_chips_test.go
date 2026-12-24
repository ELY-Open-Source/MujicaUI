package chat

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func chipSignal(items []ContextItem) *ui.Signal[[]ContextItem] { return ui.NewSignalFunc(items, nil) }

func TestContextChipsRemoveAndFold(t *testing.T) {
	all := append([]ContextItem{}, mentionSample...)
	all = append(all, ContextItem{ID: "w2", Label: "Hall of Mirrors", Kind: ContextWeb})
	items, off := chipSignal(all), ui.NewSignal(false)
	tt := open(t, 600, 200, func() {
		ui.Column().Disabled(off.Get).Children(func() {
			ContextChips(items, func(id string) {
				items.Set(slices.DeleteFunc(slices.Clone(items.Peek()), func(it ContextItem) bool { return it.ID == id }))
			}, ContextChipsOptions{Max: 3})
		})
	})
	if tt.HasText("seating.xlsx") || !tt.HasText("+2 more") {
		t.Fatalf("fold: %q", tt.Texts())
	}
	_ = tt.Click("+2 more")
	if !tt.HasText("Hall of Mirrors") || !tt.HasText("Show less") {
		t.Fatalf("expand: %q", tt.Texts())
	}
	_ = tt.Click("Remove guests.csv")
	if len(items.Peek()) != 4 || tt.HasText("guests.csv") {
		t.Fatalf("remove left %d items", len(items.Peek()))
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Remove Protocol")
	if len(items.Peek()) != 4 {
		t.Fatal("disabled chips removed an item")
	}
}

func TestContextChipsNegativeMax(t *testing.T) {
	mustPanic(t, "mujica: ContextChips Max must not be negative", func() {
		render(func() { ContextChips([]ContextItem(nil), func(string) {}, ContextChipsOptions{Max: -1}) })
	})
	mustPanic(t, "mujica: ContextChips requires non-nil onRemove", func() {
		render(func() { ContextChips(mentionSample, nil, ContextChipsOptions{}) })
	})
}

func TestContextChipsSnapshot(t *testing.T) {
	snapshot(t, "context_chips", 560, 90, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ContextChips(mentionSample, func(string) {}, ContextChipsOptions{Max: 3}) })
	})
}

func TestContextChipsKeyboardAndEmpty(t *testing.T) {
	items, removed := chipSignal(mentionSample), ""
	tt := open(t, 400, 160, func() {
		ContextChips(items, func(id string) { removed = id }, ContextChipsOptions{Max: 1})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if removed != "w1" {
		t.Fatalf("removed %q, want w1", removed)
	}
	items.Set(nil)
	tt.Frame()
	if tt.HasText("+3 more") || tt.HasText("Versailles") {
		t.Fatal("empty chips retained content")
	}
}
