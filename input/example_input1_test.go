//go:build mujica_old

package input_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSlider() {
	volume := 40.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Slider(c, &volume, input.SliderOptions{Step: 5, ShowValue: true, Label: "Volume"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleInputGroup() {
	site := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		g := input.InputGroup(c, &site, input.InputGroupOptions{
			Prefix: "https://", Label: "Site",
			Buttons: []input.InputGroupButton{{Label: "Open"}},
		})
		if g.Clicked == 0 {
			c.OpenURL("https://" + site)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleButton() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.Button(c, "Save", input.ButtonOptions{Icon: icons.Must("check")}).Clicked() {
			fmt.Println("saved")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleButtonGroup() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		items := []input.ButtonGroupItem{{Label: "Day"}, {Label: "Week"}, {Label: "Month"}}
		if i := input.ButtonGroup(c, items, input.ButtonGroupOptions{Label: "Range"}).ClickedItem(); i >= 0 {
			fmt.Println("chose", items[i].Label)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTextInput() {
	var name string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.TextInput(c, &name, input.TextInputOptions{Label: "Name", Placeholder: "Your name", Clearable: true})
		if r.Submitted() {
			fmt.Println("hello", name)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTextArea() {
	var notes string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.TextArea(c, &notes, input.TextAreaOptions{Label: "Notes", MaxHeight: 160, MaxLength: 200})
		if r.Submitted() {
			fmt.Println("send", notes)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleNumberInput() {
	copies := 1.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.NumberInput(c, &copies, input.NumberInputOptions{Min: 1, Max: 99, Label: "Copies"}).Changed() {
			fmt.Println("copies", copies)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePasswordInput() {
	var password string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.PasswordInput(c, &password, input.PasswordInputOptions{Label: "Password"}).Submitted() {
			fmt.Println("signing in")
		}
	}
	ui.Render(view, 400, 300, 1)
}
