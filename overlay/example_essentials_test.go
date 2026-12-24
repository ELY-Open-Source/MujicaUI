package overlay_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

func ExampleSplitButton() {
	view := func() {
		overlay.SplitButton("Save", func() { fmt.Println("save") }, overlay.SplitButtonOptions{}, func(m *overlay.PopupMenu) {
			m.Item("Save as…", overlay.PopupMenuItemOptions{}, func() { fmt.Println("save as") })
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
