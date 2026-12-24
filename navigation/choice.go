package navigation

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// titled names a component and its label in a panic.
func titled(component, label string) string {
	if label == "" {
		return "mujica: " + component
	}
	return fmt.Sprintf("mujica: %s %q", component, label)
}

// followed reads list, which must not be nil and, when none is set, not start empty.
func followed[T any, V ui.ListValue[T]](list V, name, what, none string) func() []T {
	read := core.List[T](list)
	if read == nil {
		panic(name + " requires non-nil " + what)
	}
	if none != "" && len(ui.Untrack(read)) == 0 {
		panic(none)
	}
	return read
}

// byID checks each item as the list changes, and finds it by its ID.
func byID[T any](list func() []T, id func(T) string, name string, check func(T)) *ui.Memo[map[string]T] {
	return ui.NewMemoFunc(func() map[string]T {
		all := list()
		for _, it := range all {
			check(it)
		}
		core.Unique(all, id, name)
		of := make(map[string]T, len(all))
		for _, it := range all {
			of[id(it)] = it
		}
		return of
	}, nil)
}

// idsOf lists the IDs of the items, in their order.
func idsOf[T any](list func() []T, id func(T) string) func() []string {
	return func() []string {
		all := list()
		ids := make([]string, len(all))
		for i, it := range all {
			ids[i] = id(it)
		}
		return ids
	}
}

func self(id string) string { return id }

// choicePlace is where the chosen ID is among ids, for MyGo's bases, which know places only; an unknown ID panics with lost.
func choicePlace(chosen *ui.Signal[string], ids func() []string, lost string) *ui.Signal[int] {
	at := ui.NewSignal(-1)
	ui.Watch(func() [2]int {
		all := ids()
		i := slices.Index(all, chosen.Get())
		if i < 0 && len(all) > 0 {
			panic(lost)
		}
		return [2]int{i, at.Get()}
	}, func(v, _ [2]int) { at.Set(v[0]) })
	return at
}

// keepKeys gives the focus to what to finds as the element with it in the popup panel goes or turns off, which leaves the popup without keys.
func keepKeys(panel ui.Element, to func() ui.Element) {
	c := ui.Current()
	ui.Watch(panel.FocusWithin, func(on, was bool) {
		if on || !was {
			return
		}
		c.Post(func() {
			if panel.Valid() && !c.FocusInOverlay() {
				to().Focus()
			}
		})
	})
}

// steady is a look that the pointer does not change.
func steady(attrs ...s.Attr) s.Attr {
	look := s.Of(attrs...)
	return s.Of(look, s.Hover(look), s.Pressed(look))
}

// iconOf shows an icon while there is one.
func iconOf(icon func() *ui.SVG, look ...s.Attr) {
	ui.Show(func() bool { return icon() != nil }, func() { ui.Icon(icon).Style(look...) })
}
