package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/display"
)

// displaySection shows a titled block of a demo.
func displaySection(title string, fn func()) {
	ui.Column().Style(s.Gap(10), s.Margin(0, 0, 20, 0)).Children(func() {
		display.Heading(title, display.HeadingOptions{Level: 3})
		fn()
	})
}

// displayControls lays out a row of parameter controls.
func displayControls(fn func()) {
	ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Center)).Children(fn)
}

// displayLog returns the change handler that logs a control's new value.
func displayLog[T comparable](log func(string), name string, v *ui.Signal[T]) func() {
	return func() { log(fmt.Sprintf("%s = %v", name, v.Peek())) }
}
