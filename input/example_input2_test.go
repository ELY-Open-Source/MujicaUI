package input_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleHoldToConfirm() {
	view := func() {
		input.HoldToConfirm("Delete project", func() {
			// delete the project
		}, input.HoldToConfirmOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleScrubInput() {
	opacity := ui.NewSignal(0.6)
	view := func() {
		input.ScrubInput("Opacity", opacity, input.ScrubInputOptions{Max: 1, Step: 0.1})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleForm() {
	var state input.FormState
	name := ui.NewSignal("")
	save := func() {
		state.EndSubmit("") // after saving name
	}
	view := func() {
		input.Form(&state, save, input.FormOptions{}, func(f *input.FormScope) {
			input.FormItem(f, "name", name, input.FormItemOptions[string]{Label: "Name", Required: true}, func() ui.Element {
				_, in := input.InputGroup(name, input.InputGroupOptions{Invalid: func() bool { return state.Error("name") != "" }})
				return in
			})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFormField() {
	email := ui.NewSignal("")
	view := func() {
		input.FormField("Email", input.FormFieldOptions{Required: true, Description: func() string { return "For receipts." }}, func() ui.Element {
			_, in := input.InputGroup(email, input.InputGroupOptions{})
			return in
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePinInput() {
	code := ui.NewSignal("")
	view := func() {
		input.PinInput(code, input.PinInputOptions{Length: 6, OnComplete: func() { fmt.Println("verify", code.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
