package chat_test

import (
	"fmt"
	"log"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleProjectKnowledgePanel() {
	files := []chat.KnowledgeFile{{ID: "1", Name: "etiquette.pdf", Tokens: 12000}}
	view := func() {
		chat.ProjectKnowledgePanel(files, func() { log.Println("pick files") }, func(id string) { log.Println("remove", id) },
			chat.ProjectKnowledgePanelOptions{Capacity: 200000})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePromptLibrary() {
	var state chat.PromptLibraryState
	templates := []chat.PromptTemplate{{ID: "t1", Category: "Letters", Title: "Invitation", Body: "Invite {{guest}}."}}
	view := func() {
		chat.PromptLibrary(&state, templates, func(text string) { fmt.Println("insert", text) }, chat.PromptLibraryOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleToolToggleMenu() {
	web := ui.NewSignal(true)
	tools := []chat.ToolItem{{ID: "web", Label: "Web search", On: web}}
	view := func() {
		chat.ToolToggleMenu(tools, chat.ToolToggleMenuOptions{}).OnChange(func() { fmt.Println("web", web.Get()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleProjectList() {
	var state chat.ProjectListState
	projects := []chat.ChatProject{{ID: "p1", Name: "Coronation", Folder: "Court"}}
	convs := func(id string) []chat.ChatConversation {
		return []chat.ChatConversation{{ID: "1", Title: "Menu"}}
	}
	view := func() {
		chat.ProjectList(&state, projects, convs, chat.ProjectListOptions{
			OnMove: func(conversation, project string) { log.Println("move", conversation, "to", project) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSharedConversationView() {
	msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}, {Role: chat.SessionAssistant, Text: "Good day."}}
	view := func() {
		c := ui.Current()
		chat.SharedConversationView(msgs, func() { c.WriteClipboard("https://example.com/share/1") },
			chat.SharedConversationViewOptions{Title: "Greeting", SharedBy: "Ann"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePromptComposer() {
	prompt := ui.NewSignal("")
	view := func() {
		chat.PromptComposer(prompt, func() {
			fmt.Println("send", prompt.Get())
			prompt.Set("")
		}, chat.PromptComposerOptions{Placeholder: "Ask the herald"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePasteImagePreview() {
	pic := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3"/>`))
	images := []chat.PastedImage{{ID: "p1", Source: pic, Name: "screenshot"}}
	view := func() {
		chat.PasteImagePreview(images, func(id string) { fmt.Println("remove", id) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSlashCommandMenu() {
	prompt := ui.NewSignal("")
	commands := []chat.SlashCommand{{Name: "summarize", Description: "Summarize the thread"}}
	view := func() {
		composer, in := chat.PromptComposer(prompt, func() {}, chat.PromptComposerOptions{})
		chat.SlashCommandMenu(composer, in, prompt, commands, func(cmd chat.SlashCommand) { fmt.Println("run", cmd.Name) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleParameterPanel() {
	temperature := ui.NewSignal(1.0)
	params := []chat.ModelParam{{Label: "Temperature", Value: temperature, Min: 0, Max: 2, Step: 0.1, Default: 1}}
	view := func() {
		chat.ParameterPanel(params)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSourceCard() {
	var cites chat.CitationState
	src := chat.Source{Title: "Hall of Mirrors", URL: "https://example.org/hall", Snippet: "Seventeen arches."}
	view := func() {
		chat.SourceCard(1, src, &cites, func() { fmt.Println("open", src.URL) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSourcesPanel() {
	var cites chat.CitationState
	sources := []chat.Source{{Title: "Hall of Mirrors", URL: "https://example.org/hall"}}
	view := func() {
		chat.SourcesPanel(sources, &cites, func(n int) { fmt.Println("open", sources[n-1].URL) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}
