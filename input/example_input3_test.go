//go:build mujica_old

package input_test

import (
	"fmt"
	"log"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleToggle() {
	bold := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Toggle(c, &bold, "", input.ToggleOptions{Icon: icons.Must("bold"), Label: "Bold"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleToggleGroup() {
	align := []string{"left"}
	items := []input.ToggleItem[string]{
		{Value: "left", Label: "Left"},
		{Value: "center", Label: "Center"},
		{Value: "right", Label: "Right"},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.ToggleGroup(c, &align, items, input.ToggleGroupOptions{Label: "Align"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRangeSlider() {
	low, high := 20.0, 80.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.RangeSlider(c, &low, &high, input.RangeSliderOptions{Step: 10, Label: "Price"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCombobox() {
	font := ""
	fonts := []string{"Garamond", "Georgia", "Didot"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.Combobox(c, &font, fonts, input.ComboboxOptions{AllowCustom: true, Label: "Font"})
		if r.QueryChanged() {
			log.Println("search:", r.Query())
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBulkActionBar() {
	selected := 3
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.BulkActionBar(c, selected, input.BulkActionBarOptions{}, func() {
			input.Button(c, "Archive", input.ButtonOptions{Variant: input.Secondary})
		})
		if r.Changed() {
			selected = 0
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCurrencyInput() {
	cents := int64(123450)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.CurrencyInput(c, &cents, input.CurrencyInputOptions{Symbol: "$", Label: "Price"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChoiceChips() {
	var status []string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.ChoiceChips(c, &status, []input.ToggleItem[string]{
			{Value: "open", Label: "Open"}, {Value: "closed", Label: "Closed"},
		}, input.ChoiceChipsOptions{Multiple: true, Label: "Status"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBanner() {
	open := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.Banner(c, &open, "Maintenance tonight at 22:00.", input.BannerOptions{
			Severity: core.SeverityWarning,
			Action:   "Details",
		})
		if r.Action {
			// show the details
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleResizablePanelGroup() {
	var sizes []float32
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.ResizablePanelGroup(c, &sizes, []input.ResizablePanel{
			{Label: "Files", Collapsible: true, Build: func() { ui.Text(c, "Files") }},
			{Label: "Editor", Build: func() { ui.Text(c, "Editor") }},
		}, input.ResizablePanelGroupOptions{})
		if r.Committed {
			// save sizes
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCheckbox() {
	var mail, calendar bool
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.CheckboxGroup(c, "Notifications", []input.CheckboxItem{
			{Label: "Mail", Value: &mail},
			{Label: "Calendar", Value: &calendar},
		}, input.CheckboxGroupOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRadioGroup() {
	size := "m"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		items := []input.RadioItem[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}}
		if input.RadioGroup(c, &size, items, input.RadioGroupOptions{Label: "Size"}).Changed() {
			fmt.Println("size", size)
		}
	}
	ui.Render(view, 400, 300, 1)
}
