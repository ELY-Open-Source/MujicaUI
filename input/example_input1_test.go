package input_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSlider() {
	volume := ui.NewSignal(40.0)
	view := func() {
		input.Slider(volume, input.SliderOptions{Step: 5, ShowValue: true, Label: "Volume"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleInputGroup() {
	site := ui.NewSignal("")
	view := func() {
		c := ui.Current()
		input.InputGroup(site, input.InputGroupOptions{
			Prefix: "https://", Label: "Site",
			Buttons:  []input.InputGroupButton{{ID: "open", Label: "Open"}},
			OnAction: func(string) { c.OpenURL("https://" + site.Peek()) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleButton() {
	view := func() {
		save := func() { fmt.Println("saved") }
		input.Button("Save", save, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("check") }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleButtonGroup() {
	view := func() {
		items := []input.ButtonGroupItem{{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"}, {ID: "month", Label: "Month"}}
		input.ButtonGroup(items, func(id string) { fmt.Println("chose", id) }, input.ButtonGroupOptions{Label: "Range"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTextInput() {
	name := ui.NewSignal("")
	view := func() {
		input.TextInput(name, input.TextInputOptions{Label: "Name", Placeholder: "Your name", Clearable: true,
			OnSubmit: func() { fmt.Println("hello", name.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTextArea() {
	notes := ui.NewSignal("")
	view := func() {
		input.TextArea(notes, input.TextAreaOptions{Label: "Notes", MaxHeight: 160, MaxLength: func() int { return 200 },
			OnSubmit: func() { fmt.Println("send", notes.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleNumberInput() {
	copies := ui.NewSignal(1.0)
	view := func() {
		field, _ := input.NumberInput(copies, input.NumberInputOptions{Min: 1, Max: 99, Label: "Copies"})
		field.OnChange(func() { fmt.Println("copies", copies.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePasswordInput() {
	password := ui.NewSignal("")
	view := func() {
		input.PasswordInput(password, input.PasswordInputOptions{Label: "Password", OnSubmit: func() { fmt.Println("signing in") }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
