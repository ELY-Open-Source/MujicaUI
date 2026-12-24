package data

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func accordionHarness(open *ui.Signal[[]string], opts AccordionOptions, changes *int) func() {
	return func() {
		items := []AccordionItem{
			{ID: "a", Title: "Choir", Content: func() { ui.Text("Choir body") }},
			{ID: "b", Title: "Nave", Content: func() { ui.Text("Nave body") }},
			{ID: "x", Title: "Locked", Disabled: true, Content: func() { ui.Text("Locked body") }},
			{ID: "c", Title: "Crypt", Content: func() { ui.Text("Crypt body") }},
		}
		ui.Column().Style(s.Padding(10)).Children(func() {
			Accordion(open, items, opts).OnChange(func() { *changes++ })
		})
	}
}

func TestAccordionSingle(t *testing.T) {
	open := ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	var opts AccordionOptions
	changes := 0
	tt := show(t, 300, 400, accordionHarness(open, opts, &changes))
	still(tt)
	_ = tt.Click("Choir")
	_ = tt.Click("Nave")
	if fmt.Sprint(open.Peek()) != "[b]" || changes != 2 || tt.HasText("Choir body") || !tt.HasText("Nave body") {
		t.Fatalf("open %v changes %d", open.Peek(), changes)
	}
	_ = tt.Click("Nave")
	if len(open.Peek()) != 0 {
		t.Fatalf("could not close all: %v", open.Peek())
	}
	_ = tt.Click("Locked")
	if len(open.Peek()) != 0 || changes != 3 {
		t.Fatalf("disabled opened: %v", open.Peek())
	}
}

func TestAccordionMultipleKeepOne(t *testing.T) {
	open := ui.NewSignalFunc([]string{"a"}, slices.Equal[[]string])
	opts := AccordionOptions{Multiple: true, KeepOne: true}
	changes := 0
	tt := show(t, 300, 400, accordionHarness(open, opts, &changes))
	still(tt)
	_ = tt.Click("Crypt")
	if fmt.Sprint(open.Peek()) != "[a c]" {
		t.Fatalf("multiple: %v", open.Peek())
	}
	_ = tt.Click("Choir")
	_ = tt.Click("Crypt")
	if fmt.Sprint(open.Peek()) != "[c]" || changes != 2 {
		t.Fatalf("keep one: %v changes %d", open.Peek(), changes)
	}
}

func TestAccordionKeyboard(t *testing.T) {
	open := ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	var opts AccordionOptions
	changes := 0
	tt := show(t, 300, 400, accordionHarness(open, opts, &changes))
	still(tt)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Choir") {
		t.Fatal("Tab missed the first header")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Nave") {
		t.Fatal("Down missed Nave")
	}
	tt.Key(0, ui.KeyDown) // skips the disabled header
	if !tt.Focused("Crypt") {
		t.Fatal("Down did not skip the disabled header")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("Choir") {
		t.Fatal("Home missed")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if fmt.Sprint(open.Peek()) != "[c]" {
		t.Fatalf("Enter on End opened %v", open.Peek())
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("Nave") {
		t.Fatal("Up missed Nave")
	}
}

func TestAccordionFollows(t *testing.T) {
	open, changes := ui.NewSignalFunc([]string{"a"}, slices.Equal[[]string]), 0
	tt := show(t, 300, 400, accordionHarness(open, AccordionOptions{}, &changes))
	still(tt)
	open.Set([]string{"c"})
	tt.Frame()
	if changes != 0 || tt.HasText("Choir body") || !tt.HasText("Crypt body") {
		t.Fatalf("changes %d texts %q", changes, tt.Texts())
	}
}

func TestAccordionBadItems(t *testing.T) {
	panics(t, "mujica: Accordion item needs a unique ID and Content: a", func() {
		show(t, 100, 100, func() {
			Accordion(ui.NewSignalFunc[[]string](nil, slices.Equal[[]string]), []AccordionItem{{ID: "a", Content: func() {}}, {ID: "a", Content: func() {}}}, AccordionOptions{})
		})
	})
}

func TestAccordionSnapshot(t *testing.T) {
	snapshot(t, "accordion", 400, 300, func() {
		items := []AccordionItem{
			{ID: "a", Title: "Choir", Content: func() { ui.Text("Twelve voices, two at the altar.") }},
			{ID: "b", Title: "Nave", Content: func() { ui.Text("Pews of black oak, polished for the feast.") }},
			{ID: "x", Title: "Locked", Disabled: true, Content: func() {}},
			{ID: "c", Title: "Crypt", Content: func() {}},
		}
		ui.Column().Style(s.Padding(16)).Children(func() {
			Accordion(ui.NewSignalFunc([]string{"b"}, slices.Equal[[]string]), items, AccordionOptions{})
		})
	})
}
