package input_test

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSelect() {
	plan := ui.NewSignal("")
	options := []input.SelectOption[string]{
		{Value: "free", Label: "Free"},
		{Value: "pro", Label: "Pro"},
		{Value: "team", Label: "Team", Disabled: true},
	}
	view := func() {
		input.Select(plan, options, input.SelectOptions{Clearable: true, Label: "Plan"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMultiSelect() {
	tags := ui.NewSignalFunc([]int{1}, slices.Equal[[]int])
	options := []input.SelectOption[int]{
		{Value: 1, Label: "Rose"},
		{Value: 2, Label: "Lily"},
		{Value: 3, Label: "Iris"},
	}
	view := func() {
		input.MultiSelect(tags, options, input.MultiSelectOptions{Max: 2, Label: "Flowers"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
