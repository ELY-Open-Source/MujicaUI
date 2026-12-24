package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func chatinputDemoTokenCounter(log func(string)) {
	used := ui.NewSignal(1234.0)
	choiceDemo(func() {
		root, _ := input.NumberInput(used, input.NumberInputOptions{Min: 0, Max: 12000, Step: 100, Label: "Estimated tokens"})
		root.OnChange(func() { log(fmt.Sprint("estimate ", used.Peek())) })
	}, func() {
		limit := func() int { return 8000 }
		chat.TokenCounter(func() int { return int(used.Get()) }, limit)
		chat.TokenCounter(func() int { return 7500 }, limit)
		chat.TokenCounter(func() int { return 9100 }, limit)
	})
}

func chatinputDemoContextWindowMeter(log func(string)) {
	history := ui.NewSignal(58000.0)
	choiceDemo(func() {
		root, _ := input.NumberInput(history, input.NumberInputOptions{Min: 0, Max: 150000, Step: 1000, Label: "History tokens"})
		root.OnChange(func() { log(fmt.Sprint("history ", history.Peek())) })
	}, func() {
		ui.Column().Style(s.Width(520)).Children(func() {
			chat.ContextWindowMeter(func() []chat.ContextSegment {
				return []chat.ContextSegment{{ID: "system", Label: "System", Tokens: 1200}, {ID: "history", Label: "History", Tokens: int(history.Get())}, {ID: "attachments", Label: "Attachments", Tokens: 24000}}
			}, 128000, chat.ContextWindowMeterOptions{})
		})
	})
}

func chatinputDemoSendButton(log func(string)) {
	streaming, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(streaming, "Streaming", log)
		choiceFlag(disabled, "Disabled send", log)
	}, func() {
		chat.SendButton(func() {
			streaming.Set(true)
			log("send")
		}, chat.SendButtonOptions{Shortcut: "Enter", Streaming: streaming.Get, Disabled: disabled.Get, OnStop: func() {
			streaming.Set(false)
			log("stop")
		}})
	})
}

func chatinputSources() []chat.Source {
	return []chat.Source{{Title: "The Palace of Versailles", URL: "https://example.com/versailles", Site: "example.com", Snippet: "Seat of the court from 1682.", Published: time.Date(2025, 5, 4, 0, 0, 0, 0, time.UTC)}, {Title: "Hall of Mirrors", URL: "https://example.org/hall", Site: "example.org", Snippet: "Seventeen arches face the garden."}, {Title: "Court etiquette", URL: "https://example.net/etiquette", Snippet: "The ranks of the court."}}
}

func chatinputDemoCitationBadge(log func(string)) {
	cites := &chat.CitationState{}
	disabled := ui.NewSignal(false)
	choiceDemo(func() { choiceFlag(disabled, "Disabled", log) }, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Disabled(disabled).Children(func() {
			ui.Text("The court moved in 1682")
			for i, src := range chatinputSources() {
				chat.CitationBadge(i+1, src, cites).OnChange(func() { log(fmt.Sprint("locate source ", cites.Active.Peek())) })
			}
		})
		ui.Column().Style(s.Size(360, 260)).Disabled(disabled).Children(func() {
			chat.SourcesPanel(chatinputSources(), cites, func(n int) { log(fmt.Sprint("open source ", n)) })
		})
	})
}

func chatinputDemoSourceCard(log func(string)) {
	cites := &chat.CitationState{}
	selected, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() { choiceFlag(selected, "Selected", log); choiceFlag(disabled, "Disabled", log) }, func() {
		ui.Watch(selected.Get, func(on, _ bool) {
			if on {
				cites.Active.Set(1)
			} else {
				cites.Active.Set(0)
			}
		})
		ui.Column().Style(s.Width(400)).Disabled(disabled).Children(func() {
			chat.SourceCard(1, chatinputSources()[0], cites, func() { log("open source 1") })
		})
	})
}

func chatinputDemoSourcesPanel(log func(string)) {
	cites := &chat.CitationState{}
	sources := ui.NewSignalFunc(chatinputSources(), nil)
	disabled, empty, many := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(empty, "Empty", log)
		input.Switch(many, "100,000 sources", input.SwitchOptions{}).OnChange(func() {
			list := chatinputSources()
			cites.Active.Set(0)
			if many.Peek() {
				list = make([]chat.Source, 100000)
				for i := range list {
					list[i] = chat.Source{Title: fmt.Sprintf("Archive %d", i+1), URL: "https://example.com/archive"}
				}
			}
			sources.Set(list)
			log(fmt.Sprint("sources ", len(list)))
		})
		input.Button("Locate last source", func() {
			cites.Active.Set(len(sources.Peek()))
			log("locate last source")
		}, input.ButtonOptions{}).Disabled(empty)
	}, func() {
		ui.Watch(empty.Get, func(on, _ bool) {
			if on {
				cites.Active.Set(0)
			}
		})
		ui.Column().Style(s.Size(400, 320)).Disabled(disabled).Children(func() {
			chat.SourcesPanel(func() []chat.Source {
				if empty.Get() {
					return nil
				}
				return sources.Get()
			}, cites, func(n int) { log(fmt.Sprint("open source ", n)) })
		})
	})
}

func chatinputDemoSearchProgress(log func(string)) {
	done, disabled := ui.NewSignal(false), ui.NewSignal(false)
	read := ui.NewSignal(3.0)
	choiceDemo(func() {
		choiceFlag(done, "Done", log)
		choiceFlag(disabled, "Disabled", log)
		root, _ := input.NumberInput(read, input.NumberInputOptions{Min: 0, Max: 8, Step: 1, Label: "Read sources"})
		root.OnChange(func() { log(fmt.Sprint("read ", read.Peek())) })
	}, func() {
		ui.Column().Style(s.Width(440)).Disabled(disabled).Children(func() {
			chat.SearchProgress(chat.SearchProgressOptions{
				Query: func() string { return "Versailles 1682" },
				Read:  func() int { return int(read.Get()) },
				Total: func() int { return 8 },
				Done:  done.Get,
				Stages: func() []chat.SearchStage {
					return []chat.SearchStage{{ID: "plan", Label: "Planning queries", Done: true}, {ID: "search", Label: "Searching the web", Done: true}, {ID: "read", Label: "Reading sources", Done: done.Get()}}
				},
			}).OnChange(func() { log("toggle search details") })
		})
	})
}
