package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func chatinputDemoSlashCommandMenu(log func(string)) {
	text := ui.NewSignal("/")
	disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
	all := []chat.SlashCommand{{Name: "summarize", Description: "Summarize the thread"}, {Name: "search", Description: "Search the web"}, {Name: "translate", Description: "Translate the message"}}
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(empty, "Empty commands", log)
	}, func() {
		ui.Column().Style(s.Width(520)).Children(func() {
			chosen := false
			root, in := chat.PromptComposer(text, func() { log("submit prompt") }, chat.PromptComposerOptions{Label: "Command prompt"})
			root.Disabled(disabled).OnChange(func() {
				v := text.Peek()
				completed := slices.ContainsFunc(all, func(cmd chat.SlashCommand) bool { return v == "/"+cmd.Name+" " })
				switch {
				case chosen:
					chosen = false
				case completed:
					log("complete command")
				default:
					log("edit command query")
				}
			})
			commands := func() []chat.SlashCommand {
				if empty.Get() {
					return nil
				}
				return all
			}
			chat.SlashCommandMenu(root, in, text, commands, func(cmd chat.SlashCommand) {
				chosen = true
				log("command " + cmd.Name)
			})
		})
	})
}

func chatinputContextItems() []chat.ContextItem {
	return []chat.ContextItem{{ID: "file", Label: "guests.csv", Kind: chat.ContextFile}, {ID: "doc", Label: "Court protocol", Kind: chat.ContextDoc}, {ID: "web", Label: "Versailles", Detail: "example.com", Kind: chat.ContextWeb}}
}

func chatinputDemoContextMentionMenu(log func(string)) {
	text := ui.NewSignal("@")
	items := ui.NewSignalFunc(chatinputContextItems(), nil)
	loading, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(loading, "Loading results", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(520)).Children(func() {
			root, in := chat.PromptComposer(text, func() { log("submit prompt") }, chat.PromptComposerOptions{Label: "Context prompt"})
			root.Disabled(disabled).OnChange(func() { log("edit context prompt") })
			found := func() []chat.ContextItem {
				if loading.Get() {
					return nil
				}
				return items.Get()
			}
			chat.ContextMentionMenu(root, in, text, found, func(it chat.ContextItem) { log("attach context " + it.ID) },
				chat.ContextMentionOptions{Loading: loading.Get, OnQuery: func(query string) {
					var match []chat.ContextItem
					for _, it := range chatinputContextItems() {
						if strings.Contains(strings.ToLower(it.Label), strings.ToLower(query)) {
							match = append(match, it)
						}
					}
					items.Set(match)
					log("context query changed")
				}})
		})
	})
}

func chatinputDemoContextChips(log func(string)) {
	items := ui.NewSignalFunc(chatinputContextItems(), nil)
	limit := ui.NewSignal(2.0)
	disabled := ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		root, _ := input.NumberInput(limit, input.NumberInputOptions{Min: 1, Max: 5, Step: 1, Label: "Visible chips"})
		root.OnChange(func() { log(fmt.Sprint("max ", limit.Peek())) })
		input.Button("Restore context", func() {
			items.Set(chatinputContextItems())
			log("restore context")
		}, input.ButtonOptions{})
	}, func() {
		ui.Column().Style(s.Width(520)).Disabled(disabled).Children(func() {
			ui.DynamicOn(func() int { return int(limit.Get()) }, func(n int) {
				chat.ContextChips(items, func(id string) {
					items.Set(slices.DeleteFunc(slices.Clone(items.Peek()), func(it chat.ContextItem) bool { return it.ID == id }))
					log("remove context " + id)
				}, chat.ContextChipsOptions{Max: n})
			})
		})
	})
}

func chatinputDemoModelSelector(log func(string)) {
	model := ui.NewSignal("herald")
	disabled, unavailable := ui.NewSignal(false), ui.NewSignal(true)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(unavailable, "Restricted model", log)
	}, func() {
		models := func() []chat.ModelOption {
			list := []chat.ModelOption{{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision", "Tools"}, ContextTokens: 200000}, {ID: "page", Name: "Page Mini", Capabilities: []string{"Fast"}, ContextTokens: 32000}, {ID: "oracle", Name: "Oracle", ContextTokens: 1000000}}
			if unavailable.Get() {
				list[2].Unavailable = "Needs the Court plan"
			}
			return list
		}
		chat.ModelSelector(model, models, chat.ModelSelectorOptions{}).Disabled(disabled).
			OnChange(func() { log("model " + model.Peek()) })
	})
}

func chatinputDemoModeSelector(log func(string)) {
	mode := ui.NewSignal(chat.ModeChat)
	iconsOnly, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() { choiceFlag(iconsOnly, "Icons only", log); choiceFlag(disabled, "Disabled", log) }, func() {
		ui.DynamicOn(iconsOnly.Get, func(only bool) {
			chat.ModeSelector(mode, chat.ModeSelectorOptions{IconsOnly: only}).Disabled(disabled).
				OnChange(func() { log(fmt.Sprint("mode ", mode.Peek())) })
		})
	})
}

func chatinputDemoToolToggleMenu(log func(string)) {
	web, code, mail := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	authorized, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() { choiceFlag(authorized, "Authorized", log); choiceFlag(disabled, "Disabled", log) }, func() {
		ui.Column().Disabled(disabled).Children(func() {
			tools := func() []chat.ToolItem {
				return []chat.ToolItem{{ID: "web", Label: "Web search", On: web}, {ID: "code", Label: "Code execution", On: code}, {ID: "mail", Label: "Mail", On: mail, NeedsAuth: true, Authorized: authorized.Get()}}
			}
			ids := []string{"web", "code", "mail"}
			on := []*ui.Signal[bool]{web, code, mail}
			was := []bool{web.Peek(), code.Peek(), mail.Peek()}
			chat.ToolToggleMenu(tools, chat.ToolToggleMenuOptions{OnAuthorize: func(id string) {
				authorized.Set(true)
				log("authorize " + id)
			}}).OnChange(func() {
				for i, v := range on {
					if v.Peek() != was[i] {
						was[i] = v.Peek()
						log("toggle " + ids[i])
					}
				}
			})
		})
	})
}

func chatinputDemoParameterPanel(log func(string)) {
	temp, top, length := ui.NewSignal(0.7), ui.NewSignal(1.0), ui.NewSignal(2048.0)
	disabled := ui.NewSignal(false)
	choiceDemo(func() { choiceFlag(disabled, "Disabled", log) }, func() {
		ui.Column().Style(s.Width(420)).Disabled(disabled).Children(func() {
			chat.ParameterPanel([]chat.ModelParam{{Label: "Temperature", Value: temp, Min: 0, Max: 2, Step: 0.1, Default: 1}, {Label: "Top-p", Value: top, Min: 0, Max: 1, Step: 0.05, Default: 1}, {Label: "Max tokens", Value: length, Min: 256, Max: 8192, Step: 256, Default: 2048}}).
				OnChange(func() { log(fmt.Sprintf("parameters %.1f / %.2f / %.0f", temp.Peek(), top.Peek(), length.Peek())) })
		})
	})
}
