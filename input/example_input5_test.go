package input_test

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleTreeSelect() {
	roles := ui.NewSignalFunc(nil, slices.Equal[[]string])
	nodes := []input.TreeSelectNode{
		{ID: "court", Label: "Court", Children: []input.TreeSelectNode{
			{ID: "king", Label: "King"},
			{ID: "queen", Label: "Queen"},
		}},
	}
	view := func() {
		input.TreeSelect(roles, nodes, input.TreeSelectOptions{Multiple: true, Label: "Roles"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleVerticalSlider() {
	level := ui.NewSignal(40.0)
	view := func() {
		input.VerticalSlider(level, input.VerticalSliderOptions{Step: 10, Label: "Level"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleColorPalette() {
	color := ui.NewSignal(s.Hex("#7D2034"))
	view := func() {
		input.ColorPalette(color, []input.ColorSwatch{
			{Color: s.Hex("#7D2034"), Name: "Wine"},
			{Color: s.Hex("#AD9164"), Name: "Old gold"},
			{Color: s.Hex("#355E80"), Name: "Slate blue"},
		}, input.ColorPaletteOptions{Custom: true, Label: "Tag color"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSignaturePad() {
	strokes := ui.NewSignalFunc([][]input.SignaturePoint{}, nil)
	view := func() {
		input.SignaturePad(strokes, input.SignaturePadOptions{}).OnChange(func() {
			fmt.Println(input.SignaturePath(strokes.Peek())) // SVG path data to store
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDockPanel() {
	layout := ui.NewSignalFunc(input.DockLayout{}, nil)
	view := func() {
		input.DockPanel(layout, []input.DockItem{
			{ID: "files", Title: "Files", Build: func() { ui.Text("Files") }},
			{ID: "terminal", Title: "Terminal", Build: func() { ui.Text("$") }},
		}).OnChange(func() { fmt.Println("save", layout.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTagsInput() {
	tags := ui.NewSignalFunc([]string{"gothic"}, slices.Equal[[]string])
	view := func() {
		input.TagsInput(tags, input.TagsInputOptions{Max: 5, Placeholder: "Add a tag", Label: "Tags"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleColorPicker() {
	tint := ui.NewSignal(s.Hex("#7D2034"))
	view := func() {
		input.ColorPicker(tint, input.ColorPickerOptions{Label: "Tint"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
