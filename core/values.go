package core

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
)

// IsNil finds nil funcs and pointers; nil slices are lists.
func IsNil(v any) bool {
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

// List reads any ui.ListValue; nil funcs and signals give nil.
func List[T any, V ui.ListValue[T]](v V) func() []T {
	if IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	case *ui.Async[[]T]:
		return x.Get
	}
	fixed := any(v).([]T)
	return func() []T { return fixed }
}

// Unique panics on twins and on keys no lookup finds.
func Unique[T any, K comparable](items []T, key func(T) K, name string) {
	if key == nil {
		panic(name + " requires non-nil key")
	}
	seen := make(map[any]bool, len(items))
	for _, it := range items {
		k := key(it)
		id := any(k)
		// On a slice in an any, != itself would panic.
		if r := reflect.ValueOf(id); r.IsValid() && !r.Comparable() || id != id {
			panic(fmt.Sprintf("%s invalid key %v (key must equal itself)", name, k))
		}
		if seen[id] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", name, k))
		}
		seen[id] = true
	}
}
