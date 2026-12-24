//go:build mujica_old

package chat_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleDragDropOverlay() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		images := func(path string) bool { return strings.HasSuffix(path, ".png") }
		r := chat.DragDropOverlay(c, chat.DragDropOverlayOptions{Accept: images}, func() {
			ui.Text(c, "Drag images into the chat")
		})
		for _, path := range r.Accepted() {
			fmt.Println("attach", path)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCitationBadge() {
	var cites chat.CitationState
	src := chat.Source{Title: "The Palace of Versailles", URL: "https://example.com/versailles"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.CitationBadge(c, 1, src, &cites).Changed() {
			fmt.Println("show source", cites.Active)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChatContainer() {
	var thread chat.MessageListState
	msgs := []string{"Hello", "Bonjour"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.ChatContainer(c, &thread, len(msgs), chat.ChatContainerOptions{
			List:  chat.MessageListOptions{ID: func(i int) string { return msgs[i] }},
			Input: func() { ui.Text(c, "Composer goes here") },
		}, func(i int) { ui.Text(c, msgs[i]) })
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMessageList() {
	var list chat.MessageListState
	ids := []string{"m1", "m2", "m3"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.MessageList(c, &list, len(ids), chat.MessageListOptions{
			ID: func(i int) string { return ids[i] },
		}, func(i int) { ui.Text(c, "Message "+ids[i]) })
		fmt.Println("unread", r.Unread())
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMessageBubble() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.MessageBubble(c, chat.MessageAssistant, chat.MessageBubbleOptions{Name: "Herald"}, func() {
			ui.Text(c, "The ball begins at nine.")
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCodeBlock() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.CodeBlock(c, "func bow() {}", chat.CodeBlockOptions{Language: "go", LineNumbers: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLinkPreviewCard() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		p := chat.LinkPreview{URL: "https://example.com", Title: "The Palace", Site: "example.com"}
		if chat.LinkPreviewCard(c, p).Clicked() {
			fmt.Println("open", p.URL)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMessageActions() {
	rating := chat.FeedbackNone
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if a, ok := chat.MessageActions(c, chat.MessageAssistant, chat.MessageActionsOptions{Feedback: &rating}).Action(); ok {
			fmt.Println("action", a)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMessageEditor() {
	draft := "Hello"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.MessageEditor(c, &draft, chat.MessageEditorOptions{Original: "Hello"}).Saved() {
			fmt.Println("new branch from", draft)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleScrollToBottomButton() {
	var list chat.MessageListState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Box(c).Fill().Children(func() {
			if chat.ScrollToBottomButton(c, !list.AtEnd(), 3).Clicked() {
				list.ScrollToEnd()
			}
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProjectKnowledgePanel() {
	files := []chat.KnowledgeFile{{ID: "1", Name: "etiquette.pdf", Tokens: 12000}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		v := chat.ProjectKnowledgePanel(c, files, chat.ProjectKnowledgePanelOptions{Capacity: 200000})
		if v.Add {
			log.Println("pick files")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePromptLibrary() {
	var state chat.PromptLibraryState
	templates := []chat.PromptTemplate{{ID: "1", Category: "Letters", Title: "Invitation", Body: "Invite {{guest}}."}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.PromptLibrary(c, &state, templates, chat.PromptLibraryOptions{}); v.Inserted != "" {
			log.Println("insert", v.Inserted)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFeedbackForm() {
	var value chat.FeedbackValue
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.FeedbackForm(c, &value, chat.FeedbackFormOptions{Rating: chat.FeedbackDown}).Submitted {
			log.Println("reasons", value.Reasons)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleArtifactCard() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.ArtifactCard(c, chat.ArtifactCardOptions{Title: "seating.go", Detail: "Go · 120 lines"}).Changed() {
			log.Println("open artifact panel")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChatEmptyState() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.ChatEmptyState(c, chat.ChatEmptyStateOptions{Kind: chat.ChatEmptyOffline}).Action {
			log.Println("reconnect")
		}
	}
	ui.Render(view, 400, 300, 1)
}
