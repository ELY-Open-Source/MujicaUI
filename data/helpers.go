package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// need panics when a required argument of component is nil.
func need(v any, component, what string) {
	if core.IsNil(v) {
		panic("mujica: " + component + " requires non-nil " + what)
	}
}

// followed reads an optional state; nil is the zero.
func followed[T any](f func() T) func() T {
	if f != nil {
		return f
	}
	return func() (zero T) { return zero }
}

// always is an option that never changes.
func always[T any](v T) func() T { return func() T { return v } }

// itemsOf follows the items of component and checks their keys.
func itemsOf[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, component string) *ui.Memo[[]T] {
	need(items, component, "items")
	read := core.List[T](items)
	return ui.NewMemoFunc(func() []T {
		all := read()
		core.Unique(all, key, "mujica: "+component)
		return all
	}, nil)
}

func iconSize(size float32) s.Attr {
	return s.Of(s.Size(s.Length(size), s.Length(size)), s.NoShrink(true))
}

// iconButton is a ghost button showing icon, named label.
func iconButton(icon, label string, onClick func()) ui.Element {
	return input.Button("", onClick, input.ButtonOptions{Variant: always(input.Ghost), Icon: always(icons.Must(icon)), Label: label})
}

// chosenCheck marks a chosen row beside its color.
func chosenCheck(on func() bool, look ...s.Attr) {
	ink := core.Tokens().AccentText
	ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(iconSize(16), s.TextColor(ink), s.Of(look...)) })
}
