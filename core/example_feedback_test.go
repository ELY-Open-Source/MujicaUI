package core_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleSpinner() {
	view := func() {
		core.Use(nil, func() {
			core.Spinner(core.SpinnerOptions{Size: 20, Label: func() string { return "Syncing" }, ShowLabel: true})
		})
	}
	ui.Render(view, 400, 300, 1)
}
