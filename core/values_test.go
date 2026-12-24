package core

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIsNil(t *testing.T) {
	for i, v := range []any{(func() string)(nil), (*ui.Signal[string])(nil), (*ui.Memo[string])(nil), (*ui.Async[string])(nil), (*ui.SVG)(nil)} {
		if !IsNil(v) {
			t.Errorf("nil value %d, a %T, passes", i, v)
		}
	}
	for i, v := range []any{"", 0, []int(nil), func() {}, ui.NewSignal("")} {
		if IsNil(v) {
			t.Errorf("value %d, a %T, is nil", i, v)
		}
	}
}

func TestList(t *testing.T) {
	if List[int]((func() []int)(nil)) != nil || List[int]((*ui.Signal[[]int])(nil)) != nil ||
		List[int]((*ui.Memo[[]int])(nil)) != nil || List[int]((*ui.Async[[]int])(nil)) != nil {
		t.Error("a nil func, signal, memo or async has a reader")
	}
	if read := List[int]([]int(nil)); read == nil || len(read()) != 0 {
		t.Error("a nil slice is no empty list")
	}
	if got := List[int]([]int{7, 8})(); !slices.Equal(got, []int{7, 8}) {
		t.Errorf("slice reads %v", got)
	}
	items := ui.NewSignalFunc([]int{0}, nil)
	reads := map[string]func() []int{"signal": List[int](items), "func": List[int](items.Get)}
	var source *ui.AsyncSource[[]int]
	open(t, 100, 100, func() {
		reads["memo"] = List[int](ui.NewMemoFunc(items.Get, nil))
		var async *ui.Async[[]int]
		async, source = ui.NewAsyncSource[[]int]()
		reads["async"] = List[int](async)
	})
	for _, want := range [][]int{{1}, {1, 2}} {
		items.Set(want)
		source.Resolve(want)
		for name, read := range reads {
			if got := read(); !slices.Equal(got, want) {
				t.Errorf("%s reads %v, want %v", name, got, want)
			}
		}
	}
}

func TestUnique(t *testing.T) {
	const name = "mujica: CheckboxGroup Mail"
	same := func(v any) any { return v }
	panics(t, name+" duplicate key b (keys must be unique)", func() {
		Unique([]string{"a", "b", "c", "b"}, func(s string) string { return s }, name)
	})
	type spot struct{ at any }
	panics(t, name+" duplicate key {1} (keys must be unique)", func() { Unique([]any{spot{1}, spot{1}}, same, name) })
	panics(t, name+" duplicate key <nil> (keys must be unique)", func() { Unique([]any{nil, nil}, same, name) })
	Unique([]any{1, "1", int8(1), nil, spot{1}, spot{"1"}, spot{nil}, [1]any{1}, [1]any{nil}}, same, name)
	Unique(nil, same, name)
}

func TestUniqueRefusesKeysItCannotTell(t *testing.T) {
	const name = "mujica: CheckboxGroup Mail"
	type point struct {
		id string
		at float64
	}
	same := func(v any) any { return v }
	for _, items := range [][]any{nil, {1}} {
		panics(t, name+" requires non-nil key", func() { Unique(items, (func(any) any)(nil), name) })
	}
	panics(t, name+" invalid key NaN (key must equal itself)", func() {
		Unique([]float64{1, math.NaN()}, func(f float64) float64 { return f }, name)
	})
	panics(t, name+" invalid key {a NaN} (key must equal itself)", func() {
		Unique([]point{{"a", math.NaN()}}, func(p point) point { return p }, name)
	})
	panics(t, name+" invalid key NaN (key must equal itself)", func() { Unique([]any{math.NaN()}, same, name) })
}

// TestUniqueInABinding gives twins at first and later.
func TestUniqueInABinding(t *testing.T) {
	const twins = "mujica: List duplicate key 1 (keys must be unique)"
	view := func(items *ui.Signal[[]int]) func() {
		return func() {
			key := func(n int) int { return n }
			ui.For(func() []int {
				list := items.Get()
				Unique(list, key, "mujica: List")
				return list
			}, key, func(int) { ui.Text("row") })
		}
	}
	panics(t, twins, func() { ui.NewTester(view(ui.NewSignalFunc([]int{1, 1}, nil)), 100, 100) })
	items := ui.NewSignalFunc([]int{1, 2}, nil)
	open(t, 100, 100, view(items))
	panics(t, twins, func() { items.Set([]int{1, 2, 1}) })
}

func TestUniqueRefusesKeysGoCannotCompare(t *testing.T) {
	type spot struct{ at any }
	refuses[any](t, 1, []int{1})
	refuses[any](t, 1, func() {})
	refuses[any](t, 1, map[string]int{"a": 1})
	refuses[any](t, 1, spot{[]int{1}})
	refuses(t, spot{1}, spot{[]int{1}})
	refuses(t, [2]any{1, 2}, [2]any{1, []int{2}})
}

// refuses gives bad at first and later, in each form.
func refuses[K comparable](t *testing.T, good, bad K) {
	t.Helper()
	want := fmt.Sprintf("mujica: List invalid key %v (key must equal itself)", bad)
	same := func(k K) K { return k }
	view := func(read func() []K) func() {
		return func() {
			ui.For(func() []K {
				list := read()
				Unique(list, same, "mujica: List")
				return list
			}, same, func(K) { ui.Text("row") })
		}
	}
	panics(t, want, func() { ui.NewTester(view(List[K]([]K{good, bad})), 100, 100) })
	for _, form := range []func(*ui.Signal[[]K]) func() []K{
		func(items *ui.Signal[[]K]) func() []K { return List[K](items.Get) },
		func(items *ui.Signal[[]K]) func() []K { return List[K](items) },
	} {
		panics(t, want, func() { ui.NewTester(view(form(ui.NewSignalFunc([]K{good, bad}, nil))), 100, 100) })
		items := ui.NewSignalFunc([]K{good}, nil)
		open(t, 100, 100, view(form(items)))
		panics(t, want, func() { items.Set([]K{good, bad}) })
	}
}
