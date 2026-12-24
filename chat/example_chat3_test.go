//go:build mujica_old

package chat_test

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExamplePromptComposer() {
	var prompt string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.PromptComposer(c, &prompt, chat.PromptComposerOptions{Placeholder: "Ask the herald"})
		if r.Submitted() {
			fmt.Println("send", prompt)
			prompt = ""
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAttachmentChip() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.AttachmentChip(c, chat.Attachment{Name: "guests.csv", Size: 4096, Uploading: true, Progress: 0.4})
		if r.Removed() {
			fmt.Println("cancel the upload")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePasteImagePreview() {
	pic := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3"/>`))
	images := []chat.PastedImage{{ID: "p1", Source: pic, Name: "screenshot"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := chat.PasteImagePreview(c, images).Removed(); ok {
			fmt.Println("remove", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSlashCommandMenu() {
	var prompt string
	commands := []chat.SlashCommand{{Name: "summarize", Description: "Summarize the thread"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		composer := chat.PromptComposer(c, &prompt, chat.PromptComposerOptions{})
		if cmd, ok := chat.SlashCommandMenu(c, composer, &prompt, commands).Chosen(); ok {
			fmt.Println("run", cmd.Name)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleContextMentionMenu() {
	var prompt string
	var found []chat.ContextItem
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		composer := chat.PromptComposer(c, &prompt, chat.PromptComposerOptions{})
		r := chat.ContextMentionMenu(c, composer, &prompt, found, chat.ContextMentionOptions{})
		if r.QueryChanged() {
			found = []chat.ContextItem{{ID: "f1", Label: r.Query() + ".md", Kind: chat.ContextFile}}
		}
		if item, ok := r.Chosen(); ok {
			fmt.Println("attach", item.ID)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleContextChips() {
	items := []chat.ContextItem{{ID: "f1", Label: "guests.csv", Kind: chat.ContextFile}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := chat.ContextChips(c, items, chat.ContextChipsOptions{}).Removed(); ok {
			fmt.Println("detach", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMessageHeader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.MessageHeader(c, chat.MessageHeaderOptions{Model: "herald-2", Time: time.Now(), Status: chat.MessageSent})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleImageGrid() {
	pic := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3"/>`))
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if i, ok := chat.ImageGrid(c, []chat.GridImage{{Source: pic, Alt: "Portrait"}}).Retried(); ok {
			fmt.Println("reload", i)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFileMessage() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.FileMessage(c, chat.FileMessageOptions{Name: "treaty.pdf", Size: 2621440})
		if r.Downloaded() {
			fmt.Println("save treaty.pdf")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThinkingBlock() {
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.ThinkingBlock(c, &open, chat.ThinkingBlockOptions{Elapsed: 12 * time.Second}, func() {
			ui.Text(c, "Weigh the guest list.")
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConversationSearch() {
	query := "seat"
	hits := []chat.ConversationSearchHit{{ID: "1", Title: "Ballroom seating plan"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		v := chat.ConversationSearch(c, &query, hits, chat.ConversationSearchOptions{})
		if v.QueryChanged {
			log.Println("search", query)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThinkingIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.ThinkingIndicator(c, chat.ThinkingIndicatorOptions{Phase: "Searching the archives"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSystemPromptEditor() {
	prompt, saved := "You are helpful.", "You are helpful."
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.SystemPromptEditor(c, &prompt, chat.SystemPromptEditorOptions{Default: "You are helpful.", Saved: saved}).Save {
			saved = prompt
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRegenerateMenu() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.RegenerateMenu(c, chat.RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"}); v.Chosen {
			log.Println("retry", v.Choice.Kind, v.Choice.Model, v.Choice.Variant)
		}
	}
	ui.Render(view, 400, 300, 1)
}
