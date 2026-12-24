// Package input holds MujicaUI buttons, text fields, choices, form controls and general essentials.
package input

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// labeled is a component's name with its label, if any.
func labeled(component, label string) string {
	if label == "" {
		return component
	}
	return fmt.Sprintf("%s %q", component, label)
}

// titled names a component and its label in a panic.
func titled(component, label string) string { return "mujica: " + labeled(component, label) }

// optional reads an option that follows; nil is the zero.
func optional[T any](read func() T) func() T {
	if read != nil {
		return read
	}
	return func() (zero T) { return zero }
}

// byID checks the items as they change, and finds each by its ID.
func byID[T any](list func() []T, id func(T) string, name string, check func(T)) *ui.Memo[map[string]T] {
	return choicesByValue(func() []T {
		all := list()
		for _, it := range all {
			check(it)
		}
		return all
	}, id, name)
}

// choicesByValue finds an item by its value and checks that no two share one.
func choicesByValue[T comparable, I any](list func() []I, value func(I) T, name string) *ui.Memo[map[T]I] {
	return ui.NewMemoFunc(func() map[T]I {
		all := list()
		core.Unique(all, value, name)
		of := make(map[T]I, len(all))
		for _, it := range all {
			of[value(it)] = it
		}
		return of
	}, nil)
}

// iconOf shows an icon while there is one.
func iconOf(icon func() *ui.SVG, size float32) {
	ui.Show(func() bool { return icon() != nil }, func() { ui.Icon(icon).Style(iconSize(size)) })
}
