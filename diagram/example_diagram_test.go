package diagram_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/diagram"
)

func ExampleMermaid() {
	source := "flowchart LR\n  Score[Write score] --> Rehearse[Rehearse]\n  Rehearse --> Stage([Take the stage])"
	view := func() {
		core.Use(nil, func() {
			diagram.Mermaid(source, diagram.MermaidOptions{Label: "Concert plan"})
		})
	}
	ui.Render(view, 480, 200, 1)
}
