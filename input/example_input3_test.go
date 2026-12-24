package input_test

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleToggle() {
	bold := ui.NewSignal(false)
	view := func() {
		core.Use(nil, func() {
			input.Toggle(bold, "", input.ToggleOptions{Icon: icons.Must("bold"), Label: "Bold"})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleToggleGroup() {
	align := ui.NewSignalFunc([]string{"left"}, slices.Equal[[]string])
	items := []input.ToggleItem[string]{
		{Value: "left", Label: "Left"},
		{Value: "center", Label: "Center"},
		{Value: "right", Label: "Right"},
	}
	view := func() {
		core.Use(nil, func() {
			input.ToggleGroup(align, items, input.ToggleGroupOptions{Label: "Align"})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleRangeSlider() {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	view := func() {
		core.Use(nil, func() {
			input.RangeSlider(low, high, input.RangeSliderOptions{Step: 10, Label: "Price"})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleCombobox() {
	font := ui.NewSignal("")
	fonts := []string{"Garamond", "Georgia", "Didot"}
	view := func() {
		core.Use(nil, func() {
			input.Combobox(font, fonts, input.ComboboxOptions{
				AllowCustom: true,
				Label:       "Font",
				OnQuery:     func(query string) { log.Println("search:", query) },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleBulkActionBar() {
	selected := ui.NewSignal(3)
	view := func() {
		core.Use(nil, func() {
			input.BulkActionBar(selected.Get, func() {
				input.Button("Archive", func() { log.Println("archive", selected.Peek()) }, input.ButtonOptions{
					Variant: func() input.ButtonVariant { return input.Secondary },
				})
			}).OnChange(func() { selected.Set(0) })
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleCurrencyInput() {
	cents := ui.NewSignal(int64(123450))
	view := func() {
		core.Use(nil, func() {
			input.CurrencyInput(cents, input.CurrencyInputOptions{Symbol: "$", Label: "Price"})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleChoiceChips() {
	status := ui.NewSignalFunc(nil, slices.Equal[[]string])
	view := func() {
		core.Use(nil, func() {
			input.ChoiceChips(status, []input.ToggleItem[string]{
				{Value: "open", Label: "Open"}, {Value: "closed", Label: "Closed"},
			}, input.ChoiceChipsOptions{Multiple: true, Label: "Status"})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleBanner() {
	open := ui.NewSignal(true)
	view := func() {
		core.Use(nil, func() {
			input.Banner(open, "Maintenance tonight at 22:00.", input.BannerOptions{
				Severity: func() core.Severity { return core.SeverityWarning },
				Action:   func() string { return "Details" },
				OnAction: func() { log.Println("show the details") },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleResizablePanelGroup() {
	sizes := ui.NewSignalFunc(nil, slices.Equal[[]float32])
	view := func() {
		core.Use(nil, func() {
			input.ResizablePanelGroup(sizes, []input.ResizablePanel{
				{ID: "files", Label: "Files", Collapsible: true, Build: func() { ui.Text("Files") }},
				{ID: "editor", Label: "Editor", Build: func() { ui.Text("Editor") }},
			}, input.ResizablePanelGroupOptions{
				OnCommit: func() { log.Println("save", sizes.Peek()) },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleCheckbox() {
	mail, calendar := ui.NewSignal(true), ui.NewSignal(false)
	items := []input.CheckboxItem{
		{ID: "mail", Label: "Mail", Value: mail},
		{ID: "calendar", Label: "Calendar", Value: calendar},
	}
	view := func() {
		core.Use(nil, func() {
			input.CheckboxGroup("Notifications", items).OnChange(func() {
				fmt.Println("mail", mail.Peek(), "calendar", calendar.Peek())
			})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}

func ExampleRadioGroup() {
	size := ui.NewSignal("m")
	items := []input.RadioItem[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}}
	view := func() {
		core.Use(nil, func() {
			input.RadioGroup(size, items, input.RadioGroupOptions{Label: "Size"}).OnChange(func() {
				fmt.Println("size", size.Peek())
			})
		})
	}
	ui.Render(view, 400, 300, 1)
	// Output:
}
