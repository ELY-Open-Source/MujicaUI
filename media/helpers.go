package media

import (
	"reflect"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// need panics with msg when a required signal or func is missing.
func need(v any, msg string) {
	if core.IsNil(v) {
		panic(msg)
	}
}

// opt is the followed option, or the zero when nil.
func opt[T any](f func() T) func() T {
	if f != nil {
		return f
	}
	return func() (zero T) { return zero }
}

// checked follows read and runs check on each new value.
func checked[T any](read func() T, check func(T)) *ui.Memo[T] {
	return ui.NewMemoFunc(func() T {
		v := read()
		check(v)
		return v
	}, nil)
}

// mirror is a signal of the component's own that follows read.
func mirror[T comparable](read func() T) *ui.Signal[T] {
	v := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(now, _ T) { v.Set(now) })
	return v
}

// fixedKind reports whether v is a plain number or slice, which nothing changes.
func fixedKind(v any) bool {
	k := reflect.TypeOf(v).Kind()
	return k != reflect.Func && k != reflect.Pointer
}

// indexOf is the place of the item with id, or -1.
func indexOf[T any](items []T, id string, of func(T) string) int {
	return slices.IndexFunc(items, func(it T) bool { return of(it) == id })
}
