package feedback

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// boolOf reads a bool, signal, memo, async or func as a func.
func boolOf[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case func() bool:
		return x
	case interface{ Get() bool }:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.Kind() == reflect.Func {
		return r.Convert(reflect.TypeFor[func() bool]()).Interface().(func() bool)
	}
	fixed := r.Bool()
	return func() bool { return fixed }
}

// follow is ui.Watch over what src gives; a constant src is read through a signal, so the Watch runs once.
func follow[T comparable](src any, read func() T, apply func(v, prev T)) {
	switch reflect.ValueOf(src).Kind() {
	case reflect.Func, reflect.Pointer:
		// A func may read no signal, and a Watch must; a memo would run it after the effects made below it.
		once := ui.NewSignal(false)
		ui.Watch(func() T { once.Get(); return read() }, apply)
	default:
		ui.Watch(ui.NewSignal(ui.Untrack(read)).Get, apply)
	}
}

// option is f, or the zero value where f is nil.
func option[T any](f func() T) func() T {
	if f != nil {
		return f
	}
	return func() (zero T) { return zero }
}
