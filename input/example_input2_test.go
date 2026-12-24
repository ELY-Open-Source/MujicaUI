//go:build mujica_old

package input_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSelect() {
	plan := ""
	options := []input.SelectOption[string]{
		{Value: "free", Label: "Free"},
		{Value: "pro", Label: "Pro"},
		{Value: "team", Label: "Team", Disabled: true},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Select(c, &plan, options, input.SelectOptions{Clearable: true, Label: "Plan"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMultiSelect() {
	tags := []int{1}
	options := []input.SelectOption[int]{
		{Value: 1, Label: "Rose"},
		{Value: 2, Label: "Lily"},
		{Value: 3, Label: "Iris"},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.MultiSelect(c, &tags, options, input.MultiSelectOptions{Max: 2, Label: "Flowers"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHoldToConfirm() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.HoldToConfirm(c, "Delete project", input.HoldToConfirmOptions{}).Changed() {
			// delete the project
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleScrubInput() {
	opacity := 0.6
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.ScrubInput(c, "Opacity", &opacity, input.ScrubInputOptions{Max: 1, Step: 0.1})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleForm() {
	var state input.FormState
	name := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		res := input.Form(c, &state, input.FormOptions{}, func(f *input.FormScope) {
			input.FormItem(c, f, "name", &name, input.FormItemOptions[string]{Label: "Name", Required: true}, func() ui.Element {
				return input.InputGroup(c, &name, input.InputGroupOptions{Invalid: state.Error("name") != ""}).Input
			})
		})
		if res.Submitted() {
			state.EndSubmit("") // after saving name
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFormField() {
	email := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.FormField(c, "Email", input.FormFieldOptions{Required: true, Description: "For receipts."}, func() ui.Element {
			return input.InputGroup(c, &email, input.InputGroupOptions{}).Input
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePinInput() {
	code := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.PinInput(c, &code, input.PinInputOptions{Length: 6}).Completed() {
			fmt.Println("verify", code)
		}
	}
	ui.Render(view, 400, 300, 1)
}
