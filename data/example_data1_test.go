//go:build mujica_old

package data_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func ExampleList() {
	names := []string{"Matins", "Lauds", "Prime", "Terce"}
	var state data.ListState[string]
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		v := data.List(c, &state, len(names), data.ListOptions[string]{
			Key:   func(i int) string { return names[i] },
			Label: func(i int) string { return names[i] },
		}, func(i int) { ui.Text(c, names[i]) })
		v.Element.Size(240, 200)
		if v.Changed() {
			key, _ := state.Selected()
			fmt.Println("chose", key)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAccordion() {
	open := []string{"choir"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Accordion(c, &open, []data.AccordionItem{
			{ID: "choir", Title: "Choir", Content: func() { ui.Text(c, "Twelve voices.") }},
			{ID: "nave", Title: "Nave", Content: func() { ui.Text(c, "Black oak pews.") }},
		}, data.AccordionOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCollapsible() {
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Collapsible(c, &open, data.CollapsibleOptions{Title: "Details"}, func() {
			ui.Text(c, "Candles are lit at the seventh bell.")
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTimeline() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Timeline(c, []data.TimelineItem{
			{Time: "06:00", Title: "Matins sung", Status: data.TimelineDone},
			{Time: "09:00", Title: "Relics moved", Content: "From the crypt to the altar.", Status: data.TimelineActive},
			{Time: "18:00", Title: "Vespers"},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStatistic() {
	change := 12.5
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Statistic(c, 12840, data.StatisticOptions{
			Title: "Pilgrims", Unit: "souls", Precision: 0,
			Change: &change, ChangeUnit: "%", ChangeNote: "vs last feast",
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleImageViewer() {
	picture := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="160"><rect width="240" height="160" fill="#AD9164"/><path d="M120 20 L200 80 L120 140 L40 80 Z" fill="#7D2034"/></svg>`))
	open, index := true, 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.ImageViewer(c, &open, &index, []data.ViewerImage{{Source: picture, Alt: "Rose window"}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCarousel() {
	index := 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Carousel(c, &index, 3, data.CarouselOptions{Label: "Windows", Autoplay: true}, func(i int) {
			ui.Text(c, fmt.Sprintf("Rose window %d", i+1)).Padding(24)
		}).Element.Size(360, 220)
	}
	ui.Render(view, 400, 300, 1)
}
