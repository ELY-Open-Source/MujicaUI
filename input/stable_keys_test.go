package input

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormFocusFollowsFieldAfterReorder(t *testing.T) {
	var st FormState
	values := map[string]*ui.Signal[string]{"First": ui.NewSignal(""), "Second": ui.NewSignal("")}
	order := ui.NewSignalFunc([]string{"First", "Second"}, slices.Equal)
	tt := open(t, 500, 400, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			ui.For(order.Get, func(label string) string { return label }, func(label string) {
				FormItem(f, label, values[label], FormItemOptions[string]{Label: label}, func() ui.Element {
					_, in := TextInput(values[label], TextInputOptions{Label: label})
					return in
				})
			})
		})
	})
	must(t, tt.Click("First"))
	tt.Type("a")
	order.Set([]string{"Second", "First"})
	tt.Frame()
	tt.Type("b")
	if first, second := values["First"].Peek(), values["Second"].Peek(); first != "ab" || second != "" {
		t.Fatalf("first %q second %q, want typing to stay in First", first, second)
	}
}

func TestToggleGroupFocusFollowsValueAfterReorder(t *testing.T) {
	on, items := toggleValues(), ui.NewSignalFunc([]ToggleItem[string]{{Value: "left", Label: "Left"}, {Value: "right", Label: "Right"}}, nil)
	tt := open(t, 400, 200, func() { ToggleGroup(on, items, ToggleGroupOptions{Multiple: true, Label: "Align"}) })
	tt.Key(0, ui.KeyTab)
	now := slices.Clone(items.Peek())
	slices.Reverse(now)
	items.Set(now)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(on.Peek(), []string{"left"}) {
		t.Fatalf("pressed %v, want [left]", on.Peek())
	}
}
