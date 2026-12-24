package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func dataVariant(v input.ButtonVariant) input.ButtonOptions {
	return input.ButtonOptions{Variant: func() input.ButtonVariant { return v }}
}

type dataCardKey struct {
	title             string
	decorated, footer bool
}

func dataCardDemo(log func(string)) {
	decorated, footer, title := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal("Archive")
	dataSection("Card", func() {
		dataControls(func() {
			ui.TextInput(title).Placeholder("Title").Style(s.Width(180))
			ui.Checkbox(decorated, "Decorated")
			ui.Checkbox(footer, "Footer")
		})
		ui.DynamicOn(func() dataCardKey { return dataCardKey{title.Get(), decorated.Get(), footer.Get()} }, func(k dataCardKey) {
			card := func(deco bool) {
				opts := data.CardOptions{Title: k.title, Decorated: deco}
				if k.footer {
					opts.Footer = func() {
						input.Button("Open", func() { log(fmt.Sprintf("open clicked (decorated=%v)", deco)) }, dataVariant(input.Secondary))
					}
				}
				data.Card(opts, func() {
					ui.Text("Letters of the court, sealed in wine-red wax and kept in the north vault.")
				}).Style(s.Width(280))
			}
			dataStates(func(state func(string, func())) {
				state("Options above", func() { card(k.decorated) })
				state("Plain", func() { card(false) })
				state("Decorated", func() { card(true) })
			})
		})
	})
}

func dataAccordionDemo(log func(string)) {
	multiple, keepOne := ui.NewSignal(false), ui.NewSignal(false)
	open := ui.NewSignalFunc([]string{"choir"}, slices.Equal[[]string])
	dataSection("Accordion", func() {
		dataControls(func() {
			ui.Checkbox(multiple, "Multiple")
			ui.Checkbox(keepOne, "Keep one open")
			input.Button("Close all", func() {
				open.Set(nil)
				log("closed all from outside")
			}, dataVariant(input.Ghost))
		})
		ui.DynamicOn(func() [2]bool { return [2]bool{multiple.Get(), keepOne.Get()} }, func(k [2]bool) {
			data.Accordion(open, []data.AccordionItem{
				{ID: "choir", Title: "Choir", Content: func() { ui.Text("Twelve voices, two at the altar.") }},
				{ID: "nave", Title: "Nave", Content: func() { ui.Text("Pews of black oak, polished for the feast.") }},
				{ID: "crypt", Title: "Crypt (disabled)", Disabled: true, Content: func() {}},
				{ID: "bells", Title: "Bells", Content: func() {
					input.Button("Ring", func() { log("ring the bells") }, input.ButtonOptions{})
				}},
			}, data.AccordionOptions{Multiple: k[0], KeepOne: k[1]}).Style(s.Width(420)).
				OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
		})
	})
}

func dataCollapsibleDemo(log func(string)) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	dataSection("Collapsible", func() {
		dataControls(func() {
			input.Button("Open from outside", func() {
				open.Set(true)
				log("opened from outside")
			}, dataVariant(input.Secondary))
			ui.Checkbox(disabled, "Disabled")
		})
		opts := data.CollapsibleOptions{Title: func() string { return "Rites of the evening" }, Disabled: disabled.Get}
		data.Collapsible(open, opts, func() {
			ui.Text("Candles are lit at the seventh bell; the choir enters from the north door.")
			input.Button("Light candles", func() { log("light candles") }, dataVariant(input.Outline))
		}).OnChange(func() { log(fmt.Sprintf("open=%v", open.Peek())) })
	})
}

func dataTimelineDemo(log func(string)) {
	items := ui.NewSignalFunc([]data.TimelineItem{
		{ID: "matins", Time: "06:00", Title: "Matins sung", Content: "The choir gathered before dawn.", Status: data.TimelineDone},
		{ID: "relics", Time: "09:00", Title: "Relics moved", Status: data.TimelineActive,
			Content: "The reliquaries travel from the crypt to the high altar, carried in procession by four acolytes in black and wine."},
		{ID: "bell", Time: "12:00", Title: "Bell cracked", Status: data.TimelineError},
		{ID: "storm", Time: "15:00", Title: "Storm warning", Status: data.TimelineWarning},
		{ID: "vespers", Time: "18:00", Title: "Vespers"},
	}, nil)
	dataSection("Timeline", func() {
		dataControls(func() {
			input.Button("Add event", func() {
				all := slices.Clone(items.Peek())
				n := len(all)
				items.Set(append(all, data.TimelineItem{ID: fmt.Sprint("added-", n), Time: fmt.Sprintf("%02d:00", 19+n%5), Title: "Compline"}))
				log(fmt.Sprintf("%d events", n+1))
			}, dataVariant(input.Secondary))
		})
		ui.Column().Style(s.Width(420)).Children(func() { data.Timeline(items.Get) })
	})
}

func dataDescriptionDemo(log func(string)) {
	columns, width := ui.NewSignal("2"), ui.NewSignal(560.0)
	items := []data.DescriptionItem{
		{ID: "archivist", Label: "Archivist", Value: "Sister Agnès", Copyable: true},
		{ID: "shelf", Label: "Shelf", Value: "North vault, row 7"},
		{ID: "catalogue", Label: "Catalogue", Value: "MS-1347-B", Copyable: true},
		{ID: "seal", Label: "Seal", Value: "Wine-red wax, cracked at the rim", Span: -1},
	}
	dataSection("DescriptionList", func() {
		dataControls(func() {
			ui.Select(columns, []string{"1", "2", "3"})
			ui.Text("Width")
			ui.Slider(width, 240, 720).Style(s.Width(200))
		})
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(float32(width.Get())) })).Children(func() {
			ui.DynamicOn(columns.Get, func(choice string) {
				cols, err := strconv.Atoi(choice)
				if err != nil {
					panic(err)
				}
				data.DescriptionList(items, data.DescriptionListOptions{Columns: cols, OnCopy: func(id string) {
					log(fmt.Sprintf("copied item %d", slices.IndexFunc(items, func(it data.DescriptionItem) bool { return it.ID == id })))
				}})
			})
		})
	})
}

func dataStatisticDemo(log func(string)) {
	value, change, precision := ui.NewSignal(12840.0), ui.NewSignal(12.5), ui.NewSignal("0")
	dataSection("Statistic", func() {
		dataControls(func() {
			ui.Text("Value")
			ui.Slider(value, 0, 100000).Style(s.Width(160)).OnChange(func() { log(fmt.Sprintf("value %.0f", value.Peek())) })
			ui.Text("Change")
			ui.Slider(change, -50, 50).Style(s.Width(160))
			ui.Select(precision, []string{"0", "1", "2"})
		})
		ui.DynamicOn(precision.Get, func(choice string) {
			p, err := strconv.Atoi(choice)
			if err != nil {
				panic(err)
			}
			dataStates(func(state func(string, func())) {
				state("With change", func() {
					data.Statistic(value, data.StatisticOptions{Title: "Pilgrims", Unit: "souls", Precision: p,
						Change: change.Get, ChangeUnit: "%", ChangeNote: "vs last feast"})
				})
				state("Prefix", func() {
					data.Statistic(func() float64 { return value.Get() / 1000 }, data.StatisticOptions{Title: "Tithe", Prefix: "£", Suffix: "k", Precision: p})
				})
			})
		})
	})
}

var dataPictures = func() []data.ViewerImage {
	art := func(bg, fg string, shape string) *ui.SVG {
		return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="480" height="320"><rect width="480" height="320" fill="` + bg + `"/>` +
			`<path d="` + shape + `" fill="` + fg + `"/></svg>`))
	}
	return []data.ViewerImage{
		{ID: "rose", Source: art("#AD9164", "#7D2034", "M240 40 L380 160 L240 280 L100 160 Z"), Alt: "Rose window"},
		{ID: "arch", Source: art("#211C1D", "#BDA172", "M80 280 L80 120 L240 40 L400 120 L400 280 Z"), Alt: "Chapel arch"},
		{ID: "stalls", Source: art("#F2EBDD", "#651729", "M60 60 H420 V100 H60 Z M60 140 H420 V180 H60 Z M60 220 H420 V260 H60 Z"), Alt: "Choir stalls"},
	}
}()

func dataViewerDemo(log func(string)) {
	open, index := ui.NewSignal(false), ui.NewSignal(0)
	dataSection("ImageViewer", func() {
		k := core.Tokens()
		ui.Text("Choose a picture to open the viewer.").Style(s.TextColor(k.TextMuted))
		ui.Row().Style(s.Gap(12)).Children(func() {
			for i, p := range dataPictures {
				thumb := ui.ButtonBase().Label("Open "+p.Alt).Style(s.Radius(4), s.BorderWidth(1), s.BorderColor(k.Border), s.Overflow(s.Clip)).
					OnClick(func() {
						index.Set(i)
						open.Set(true)
						log("open " + p.Alt)
					})
				thumb.Children(func() { ui.Image(func() ui.ImageSource { return p.Source }).Style(s.Size(144, 96)) })
			}
		})
		data.ImageViewer(open, index, dataPictures, data.ImageViewerOptions{
			OnChange: func(i int) { log(fmt.Sprintf("image %d", i+1)) },
			OnClose:  func() { log("closed") },
		})
	})
}

type dataCarouselKey struct {
	autoplay, loop bool
	interval       string
}

func dataCarouselDemo(log func(string)) {
	index := ui.NewSignal(0)
	autoplay, loop, interval := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("3s")
	dataSection("Carousel", func() {
		dataControls(func() {
			ui.Checkbox(autoplay, "Autoplay")
			ui.Checkbox(loop, "Loop")
			ui.Select(interval, []string{"2s", "3s", "5s"})
		})
		ui.DynamicOn(func() dataCarouselKey { return dataCarouselKey{autoplay.Get(), loop.Get(), interval.Get()} }, func(k dataCarouselKey) {
			d, err := time.ParseDuration(k.interval)
			if err != nil {
				panic(err)
			}
			opts := data.CarouselOptions{Label: "Windows", Autoplay: k.autoplay, Loop: k.loop, Interval: d}
			data.Carousel(index, dataPictures, func(p data.ViewerImage) string { return p.ID }, opts, func(p data.ViewerImage) {
				ui.Image(func() ui.ImageSource { return p.Source }).Label(p.Alt).Style(s.Grow(1))
			}).Style(s.Size(520, 300)).OnChange(func() { log(fmt.Sprintf("slide %d", index.Peek()+1)) })
		})
	})
}
