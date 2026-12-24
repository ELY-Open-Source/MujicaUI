package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func chatSuggestions(texts ...string) []chat.Suggestion {
	var out []chat.Suggestion
	for _, t := range texts {
		out = append(out, chat.Suggestion{ID: t, Text: t})
	}
	return out
}

func chatDemoWelcomeScreen(log func(string)) {
	text := ui.NewSignal("")
	cards, disabled := ui.NewSignal(true), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(cards, "Capability cards", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(860)).Disabled(disabled).Children(func() {
			ui.DynamicOn(cards.Get, func(on bool) {
				var list []chat.CapabilityCard
				if on {
					list = chatSampleCards()
				}
				chat.WelcomeScreen(chat.WelcomeScreenOptions{Greeting: "Good afternoon", Subtitle: "How may I serve the court?", Cards: list,
					Prompts: func() {
						chat.SuggestionChips(text, chatSuggestions("Plan a ball", "Write a sonnet"), chat.SuggestionChipsOptions{}).
							OnChange(func() { log(fmt.Sprintf("fill %q", text.Peek())) })
					},
					OnExample: func(example string) { log(fmt.Sprintf("ask %q", example)) }})
			})
		})
	})
}

func chatDemoSuggestionChips(log func(string)) {
	text := ui.NewSignal("")
	send, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(send, "Send directly", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.DynamicOn(send.Get, func(direct bool) {
			chat.SuggestionChips(text, chatSuggestions("Plan a ball", "Write a sonnet", "Explain the minuet"),
				chat.SuggestionChipsOptions{Send: direct, Label: "Suggestions", OnSend: func(t string) { log(fmt.Sprintf("send %q", t)) }}).
				Disabled(disabled).OnChange(func() { log(fmt.Sprintf("fill %q", text.Peek())) })
		})
		ui.Column().Style(s.Width(420)).Children(func() {
			input.TextInput(text, input.TextInputOptions{Label: "Message", Placeholder: "Message"})
		})
	})
}

func chatDemoPromptLibrary(log func(string)) {
	lib := &chat.PromptLibraryState{Selected: ui.NewSignal("")}
	disabled := ui.NewSignal(false)
	templates := []chat.PromptTemplate{
		{ID: "t1", Category: "Letters", Title: "Invitation", Body: "Write an invitation to {{guest}} for the {{event}}."},
		{ID: "t2", Category: "Letters", Title: "Thank-you note", Body: "Thank {{host}} for the evening."},
		{ID: "t3", Category: "Music", Title: "Recital program", Body: "List pieces for a {{instrument}} recital."},
		{ID: "t4", Category: "Planning", Title: "Seating chart", Body: "Seat {{count}} guests by rank."},
	}
	ui.Watch(lib.Selected.Get, func(now, prev string) {
		if now != prev {
			log("preview " + now)
		}
	})
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		chat.PromptLibrary(lib, templates, func(text string) { log(fmt.Sprintf("insert %q", text)) },
			chat.PromptLibraryOptions{Label: "Prompt library"}).Disabled(disabled)
	})
}

func chatDemoCapabilityCards(log func(string)) {
	one, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(one, "One column", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(860)).Disabled(disabled).Children(func() {
			ui.DynamicOn(one.Get, func(single bool) {
				cols := 0
				if single {
					cols = 1
				}
				chat.CapabilityCards(chatSampleCards(), func(example string) { log(fmt.Sprintf("ask %q", example)) },
					chat.CapabilityCardsOptions{Columns: cols})
			})
		})
	})
}

func chatDemoFeedbackForm(log func(string)) {
	value := ui.NewSignalFunc(chat.FeedbackValue{}, nil)
	down, submitting, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	chatTick(submitting.Get, choiceDelay, func() {
		submitting.Set(false)
		value.Set(chat.FeedbackValue{})
		log("feedback sent")
	})
	choiceDemo(func() {
		choiceFlag(down, "Thumbs down", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(480)).Disabled(disabled).Children(func() {
			chat.FeedbackForm(value, func() {
				submitting.Set(true)
				v := value.Peek()
				log(fmt.Sprintf("submit reasons %q, %d characters", v.Reasons, len(v.Comment)))
			}, chat.FeedbackFormOptions{Submitting: submitting.Get,
				Rating: func() chat.FeedbackRating {
					if down.Get() {
						return chat.FeedbackDown
					}
					return chat.FeedbackUp
				},
				OnCancel: func() {
					value.Set(chat.FeedbackValue{})
					log("cancel")
				}})
		})
	})
}

func chatDemoDateSeparator(log func(string)) {
	today := core.DateOf(ui.Current().Now())
	choiceDemo(func() {
		ui.Text("No parameters; the language follows the window.")
	}, func() {
		ui.Column().Style(s.Width(520)).Children(func() {
			for _, d := range []int{0, -1, -12} {
				chat.DateSeparator(today.AddDays(d), chat.DateSeparatorOptions{})
			}
		})
	})
}

func chatDemoThinkingIndicator(log func(string)) {
	phase := ui.NewSignal(0)
	phases := []string{"", "Searching the archives", "Reading 3 letters", "Composing a reply"}
	choiceDemo(func() {
		input.Button("Next phase", func() {
			phase.Set((phase.Peek() + 1) % len(phases))
			log(fmt.Sprintf("phase %q", phases[phase.Peek()]))
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	}, func() {
		chat.ThinkingIndicator(chat.ThinkingIndicatorOptions{Phase: func() string { return phases[phase.Get()] }})
	})
}

func chatDemoStopGeneratingButton(log func(string)) {
	generating, disabled := ui.NewSignal(false), ui.NewSignal(false)
	chatTick(generating.Get, 8*time.Second, func() {
		generating.Set(false)
		log("finished")
	})
	choiceDemo(func() {
		input.Button("Generate", func() {
			generating.Set(true)
			log("generate")
		}, input.ButtonOptions{}).Disabled(generating)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		chat.StopGeneratingButton(func() {
			generating.Set(false)
			log("stop")
		}, chat.StopGeneratingButtonOptions{Generating: generating.Get}).Disabled(disabled)
		ui.Show(func() bool { return !generating.Get() }, func() {
			ui.Text("Idle: the button is hidden.").Style(s.TextColor(core.Tokens().TextMuted))
		})
	})
}

func chatDemoSystemPromptEditor(log func(string)) {
	value := ui.NewSignal("You are a courtly assistant.")
	saved := ui.NewSignal("You are a courtly assistant.")
	limit, disabled, saving := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	chatTick(saving.Get, choiceDelay, func() {
		saved.Set(value.Peek())
		saving.Set(false)
		log("saved")
	})
	choiceDemo(func() {
		choiceFlag(limit, "Limit 60", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(520)).Disabled(disabled).Children(func() {
			ui.DynamicOn(limit.Get, func(on bool) {
				length := 0
				if on {
					length = 60
				}
				chat.SystemPromptEditor(value, chat.SystemPromptEditorOptions{Default: "You are helpful.", Saved: saved.Get,
					MaxLength: length, Saving: saving.Get,
					OnSave: func() {
						saving.Set(true)
						log(fmt.Sprintf("save %d characters", len(value.Peek())))
					},
					OnRestore: func() { log("restore default") }})
			})
		})
	})
}

func chatDemoCostEstimator(log func(string)) {
	in, out := ui.NewSignal(12000.0), ui.NewSignal(3400.0)
	inPrice, outPrice := ui.NewSignal(3.0), ui.NewSignal(15.0)
	choiceDemo(func() {
		for _, f := range []struct {
			v     *ui.Signal[float64]
			label string
		}{{in, "Input tokens"}, {out, "Output tokens"}, {inPrice, "Input $/M"}, {outPrice, "Output $/M"}} {
			choiceLabeled(f.label, func() {
				root, _ := input.NumberInput(f.v, input.NumberInputOptions{Min: 0, Max: 1e7, Step: 100, Label: f.label})
				root.Style(s.Width(150)).OnChange(func() { log(fmt.Sprintf("%s = %v", f.label, f.v.Peek())) })
			})
		}
	}, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			type prices struct{ in, out float64 }
			ui.DynamicOn(func() prices { return prices{inPrice.Get(), outPrice.Get()} }, func(p prices) {
				chat.CostEstimator(chat.CostEstimatorOptions{InputTokens: func() int { return int(in.Get()) },
					OutputTokens: func() int { return int(out.Get()) }, InputPrice: p.in, OutputPrice: p.out})
			})
		})
	})
}

func chatDemoSharedConversationView(log func(string)) {
	disabled := ui.NewSignal(false)
	c := ui.Current()
	now := c.Now()
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Size(600, 420)).Disabled(disabled).Children(func() {
			chat.SharedConversationView(chatSampleMessages(now), func() {
				c.WriteClipboard("https://example.com/share/banquet")
				log("copy link")
			}, chat.SharedConversationViewOptions{Title: "Banquet seating", SharedBy: "Lady Ann", SharedAt: now})
		})
	})
}

func chatDemoConversationExport(log func(string)) {
	export := &chat.ConversationExportState{}
	disabled := ui.NewSignal(false)
	messages := chatSampleMessages(ui.Current().Now())
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(580)).Disabled(disabled).Children(func() {
			chat.ConversationExport(export, messages, func(content string, format chat.ExportFormat) {
				log(fmt.Sprintf("export %d bytes as format %d (the caller writes the file)", len(content), format))
			}, chat.ConversationExportOptions{Title: "Banquet seating", Selected: []int{1, 3}})
		})
	})
}

func chatDemoRegenerateMenu(log func(string)) {
	disabled := ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		chat.RegenerateMenu(func(choice chat.RegenerateChoice) {
			log(fmt.Sprintf("retry kind %d model %q variant %q", choice.Kind, choice.Model, choice.Variant))
		}, chat.RegenerateMenuOptions{Models: []string{"Opus", "Sonnet", "Haiku"}, Current: "Opus"}).Disabled(disabled)
	})
}

func chatDemoArtifactCard(log func(string)) {
	streaming, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(streaming, "Streaming", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		cards := []chat.ArtifactCardOptions{
			{Kind: agent.ArtifactCode, Title: "seating.go", Detail: func() string { return "Go · 120 lines" }},
			{Kind: agent.ArtifactDocument, Title: "Royal decree", Detail: func() string { return "2 pages" }},
			{Kind: agent.ArtifactWeb, Title: "Ball invitation"},
		}
		for _, a := range slices.Clone(cards) {
			a.Streaming = streaming.Get
			chat.ArtifactCard(func() { log("open " + a.Title) }, a).Disabled(disabled)
		}
	})
}

func chatDemoChatEmptyState(log func(string)) {
	kind := ui.NewSignal(0)
	choiceDemo(func() {
		input.RadioGroup(kind, []input.RadioItem[int]{{Value: 0, Label: "New"}, {Value: 1, Label: "No results"}, {Value: 2, Label: "Offline"}},
			input.RadioGroupOptions{Horizontal: true, Label: "Kind"})
	}, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			ui.DynamicOn(kind.Get, func(k int) {
				chat.ChatEmptyState(chat.ChatEmptyStateOptions{Kind: chat.ChatEmptyKind(k), Query: func() string { return "minuet" },
					OnAction: func() { log(fmt.Sprintf("action for kind %d", k)) }})
			})
		})
	})
}
