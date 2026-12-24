package core

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// missing reports whether v, a value a property takes, is a nil func or pointer.
func missing(v any) bool {
	r := reflect.ValueOf(v)
	return (r.Kind() == reflect.Func || r.Kind() == reflect.Pointer) && r.IsNil()
}

// Str reads any ui.StringValue: for text a component joins, checks or draws.
func Str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	case *ui.Async[string]:
		return x.Get
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
}

// Num reads any ui.FloatValue, as Str reads text.
func Num[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case func() float64:
		return x
	case *ui.Signal[float64]:
		return x.Get
	case *ui.Memo[float64]:
		return x.Get
	case *ui.Async[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	n := 0.0
	if r.CanInt() {
		n = float64(r.Int())
	} else {
		n = r.Float()
	}
	return func() float64 { return n }
}
