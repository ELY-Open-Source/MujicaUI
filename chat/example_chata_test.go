package chat_test

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleDragDropOverlay() {
	view := func() {
		images := func(path string) bool { return strings.HasSuffix(path, ".png") }
		attach := func(accepted, _ []string) {
			for _, path := range accepted {
				fmt.Println("attach", path)
			}
		}
		chat.DragDropOverlay(attach, chat.DragDropOverlayOptions{Accept: images}, func() {
			ui.Text("Drag images into the chat")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCitationBadge() {
	var cites chat.CitationState
	src := chat.Source{Title: "The Palace of Versailles", URL: "https://example.com/versailles"}
	view := func() {
		chat.CitationBadge(1, src, &cites).OnChange(func() {
			fmt.Println("show source", cites.Active.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleFeedbackForm() {
	value := ui.NewSignalFunc(chat.FeedbackValue{}, nil)
	view := func() {
		chat.FeedbackForm(value, func() {
			log.Println("reasons", value.Peek().Reasons)
		}, chat.FeedbackFormOptions{Rating: func() chat.FeedbackRating { return chat.FeedbackDown }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleConversationList() {
	selected := ui.NewSignal("")
	items := []chat.ChatConversation{{ID: "1", Title: "Court etiquette", Updated: time.Now()}}
	view := func() {
		chat.ConversationList(selected, items, chat.ConversationListOptions{}, nil).OnChange(func() {
			fmt.Println(selected.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleConversationItem() {
	conv := ui.NewSignal(chat.ChatConversation{ID: "1", Title: "Court etiquette", Updated: time.Now()})
	view := func() {
		chat.ConversationItem(conv, chat.ConversationItemOptions{OnOpen: func() {
			fmt.Println("open", conv.Peek().ID)
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleConversationExport() {
	var state chat.ConversationExportState
	msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hi"}}
	view := func() {
		chat.ConversationExport(&state, msgs, func(content string, _ chat.ExportFormat) {
			fmt.Println(content)
		}, chat.ConversationExportOptions{Title: "Chat"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleContextMentionMenu() {
	text := ui.NewSignal("")
	items := []chat.ContextItem{{ID: "guests", Label: "guests.csv", Kind: chat.ContextFile}}
	view := func() {
		ui.Column().Children(func() {
			composer, in := chat.PromptComposer(text, func() {}, chat.PromptComposerOptions{})
			chat.ContextMentionMenu(composer, in, text, items, func(item chat.ContextItem) {
				fmt.Println(item.Label)
			}, chat.ContextMentionOptions{})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleContextChips() {
	items := []chat.ContextItem{{ID: "guests", Label: "guests.csv", Kind: chat.ContextFile}}
	view := func() {
		chat.ContextChips(items, func(id string) {
			fmt.Println("remove", id)
		}, chat.ContextChipsOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleConversationSearch() {
	query := ui.NewSignal("")
	hits := ui.NewSignalFunc([]chat.ConversationSearchHit(nil), nil)
	view := func() {
		chat.ConversationSearch(query, hits, func(id string) {
			fmt.Println("open", id)
		}, chat.ConversationSearchOptions{}).OnChange(func() {
			hits.Set([]chat.ConversationSearchHit{{ID: "1", Title: query.Peek()}})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleModelSelector() {
	model := ui.NewSignal("herald")
	models := []chat.ModelOption{{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision"}, ContextTokens: 200000}}
	view := func() {
		chat.ModelSelector(model, models, chat.ModelSelectorOptions{}).OnChange(func() {
			fmt.Println("model", model.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleModeSelector() {
	mode := ui.NewSignal(chat.ModeChat)
	view := func() {
		chat.ModeSelector(mode, chat.ModeSelectorOptions{}).OnChange(func() {
			fmt.Println("mode", mode.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}
