package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

type app struct{ name *ui.Signal[string] }

func (a *app) view() {
	core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			input.TextInput(a.name, input.TextInputOptions{Placeholder: "姓名"})
			input.Button("觐见", func() { log.Println("hello", a.name.Peek()) }, input.ButtonOptions{})
		})
	})
}

func main() {
	a := &app{name: ui.NewSignal("")}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Mujica", Width: 480, Height: 320, Content: ui.View(a.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
