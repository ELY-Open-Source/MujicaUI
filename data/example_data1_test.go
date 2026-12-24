package data_test

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func ExampleList() {
	names := []string{"Matins", "Lauds", "Prime", "Terce"}
	selected := ui.NewSignal("")
	view := func() {
		data.List(selected, names, data.ListOptions[string, string]{
			Key:   func(name string) string { return name },
			Label: func(name string) string { return name },
		}, func(name string) { ui.Text(name) }).
			Style(s.Size(240, 200)).
			OnChange(func() { fmt.Println("chose", selected.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAccordion() {
	open := ui.NewSignalFunc([]string{"choir"}, slices.Equal[[]string])
	view := func() {
		data.Accordion(open, []data.AccordionItem{
			{ID: "choir", Title: "Choir", Content: func() { ui.Text("Twelve voices.") }},
			{ID: "nave", Title: "Nave", Content: func() { ui.Text("Black oak pews.") }},
		}, data.AccordionOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCollapsible() {
	open := ui.NewSignal(false)
	view := func() {
		data.Collapsible(open, data.CollapsibleOptions{Title: func() string { return "Details" }}, func() {
			ui.Text("Candles are lit at the seventh bell.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTimeline() {
	view := func() {
		data.Timeline([]data.TimelineItem{
			{ID: "matins", Time: "06:00", Title: "Matins sung", Status: data.TimelineDone},
			{ID: "relics", Time: "09:00", Title: "Relics moved", Content: "From the crypt to the altar.", Status: data.TimelineActive},
			{ID: "vespers", Time: "18:00", Title: "Vespers"},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleStatistic() {
	value, change := ui.NewSignal(12840.0), ui.NewSignal(12.5)
	view := func() {
		data.Statistic(value, data.StatisticOptions{
			Title: "Pilgrims", Unit: "souls", Precision: 0,
			Change: change.Get, ChangeUnit: "%", ChangeNote: "vs last feast",
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleImageViewer() {
	picture := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="160"><rect width="240" height="160" fill="#AD9164"/><path d="M120 20 L200 80 L120 140 L40 80 Z" fill="#7D2034"/></svg>`))
	open, index := ui.NewSignal(true), ui.NewSignal(0)
	view := func() {
		data.ImageViewer(open, index, []data.ViewerImage{{ID: "rose", Source: picture, Alt: "Rose window"}}, data.ImageViewerOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCarousel() {
	windows := []string{"Rose window", "Lancet window", "Oculus"}
	index := ui.NewSignal(0)
	view := func() {
		data.Carousel(index, windows, func(name string) string { return name }, data.CarouselOptions{Label: "Windows", Autoplay: true}, func(name string) {
			ui.Text(name).Style(s.Padding(24))
		}).Style(s.Size(360, 220))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
