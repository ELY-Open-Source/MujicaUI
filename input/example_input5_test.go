//go:build mujica_old

package input_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleTreeSelect() {
	var roles []string
	nodes := []input.TreeSelectNode{
		{ID: "court", Label: "Court", Children: []input.TreeSelectNode{
			{ID: "king", Label: "King"},
			{ID: "queen", Label: "Queen"},
		}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.TreeSelect(c, &roles, nodes, input.TreeSelectOptions{Multiple: true, Label: "Roles"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVerticalSlider() {
	level := 40.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.VerticalSlider(c, &level, input.VerticalSliderOptions{Step: 10, Label: "Level"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleColorPalette() {
	color := ui.Hex("#7D2034")
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.ColorPalette(c, &color, []input.ColorSwatch{
			{Color: ui.Hex("#7D2034"), Name: "Wine"},
			{Color: ui.Hex("#AD9164"), Name: "Old gold"},
			{Color: ui.Hex("#355E80"), Name: "Slate blue"},
		}, input.ColorPaletteOptions{Custom: true, Label: "Tag color"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSignaturePad() {
	var strokes [][]input.SignaturePoint
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.SignaturePad(c, &strokes, input.SignaturePadOptions{}).Changed() {
			_ = input.SignaturePath(strokes) // SVG path data to store
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDockPanel() {
	var layout input.DockLayout
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := input.DockPanel(c, &layout, []input.DockItem{
			{ID: "files", Title: "Files", Build: func() { ui.Text(c, "Files") }},
			{ID: "terminal", Title: "Terminal", Build: func() { ui.Text(c, "$") }},
		}, input.DockPanelOptions{})
		if r.Changed() {
			// save layout
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTagsInput() {
	tags := []string{"gothic"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.TagsInput(c, &tags, input.TagsInputOptions{Max: 5, Placeholder: "Add a tag", Label: "Tags"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleColorPicker() {
	tint := ui.Hex("#7D2034")
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.ColorPicker(c, &tint, input.ColorPickerOptions{Label: "Tint"})
	}
	ui.Render(view, 400, 300, 1)
}
