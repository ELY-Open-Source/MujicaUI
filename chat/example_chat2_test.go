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

func ExampleToolToggleMenu() {
	web := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		tools := []chat.ToolItem{{ID: "web", Label: "Web search", On: &web}}
		if id, ok := chat.ToolToggleMenu(c, tools).Changed(); ok {
			fmt.Println("toggled", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTokenCounter() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.TokenCounter(c, 1234, 8000)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleContextWindowMeter() {
	segments := []chat.ContextSegment{{Label: "System", Tokens: 1200}, {Label: "History", Tokens: 58000}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.ContextWindowMeter(c, segments, 128000, chat.ContextWindowMeterOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSearchProgress() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		stages := []chat.SearchStage{{Label: "Searching the web", Done: true}, {Label: "Reading sources"}}
		chat.SearchProgress(c, chat.SearchProgressOptions{Query: "Versailles", Read: 3, Total: 8, Stages: stages})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStreamingText() {
	reply := "The decree reads"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.StreamingText(c, reply, chat.StreamingTextOptions{Streaming: true, Smooth: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleQuoteReply() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.QuoteReply(c, "Marie", "Let them eat cake.").Clicked() {
			fmt.Println("jump to the quoted message")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBranchNavigator() {
	branch := 1
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.BranchNavigator(c, &branch, 3).Changed() {
			fmt.Println("show branch", branch)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleErrorMessage() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := chat.ErrorMessageOptions{RetryAt: time.Now().Add(30 * time.Second)}
		if chat.ErrorMessage(c, "429 Too Many Requests", opts).Retried() {
			fmt.Println("send again")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConversationList() {
	var state chat.ConversationListState
	convs := []chat.ChatConversation{
		{ID: "1", Title: "Court etiquette", Updated: time.Now()},
		{ID: "2", Title: "Royal letters", Updated: time.Now().AddDate(0, 0, -30), Pinned: true},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.ConversationList(c, &state, convs, chat.ConversationListOptions{Label: "History"}, nil).Changed() {
			log.Println("open", state.Selected)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConversationItem() {
	conv := chat.ChatConversation{ID: "1", Title: "Court etiquette", Updated: time.Now()}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		v := chat.ConversationItem(c, &conv, chat.ConversationItemOptions{})
		if v.Deleted {
			log.Println("delete", conv.ID)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProjectList() {
	var state chat.ProjectListState
	projects := []chat.ChatProject{{ID: "p1", Name: "Coronation", Folder: "Court"}}
	convs := func(id string) []chat.ChatConversation {
		return []chat.ChatConversation{{ID: "1", Title: "Menu"}}
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.ProjectList(c, &state, projects, convs, chat.ProjectListOptions{}); v.Moved {
			log.Println("move", v.MoveID, "to", v.MoveTo)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDateSeparator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.DateSeparator(c, core.DateOf(time.Now()), chat.DateSeparatorOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSharedConversationView() {
	msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}, {Role: chat.SessionAssistant, Text: "Good day."}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.SharedConversationView(c, msgs, chat.SharedConversationViewOptions{Title: "Greeting", SharedBy: "Ann"}).Changed() {
			c.WriteClipboard("https://example.com/share/1")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleConversationExport() {
	var state chat.ConversationExportState
	msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.ConversationExport(c, &state, msgs, chat.ConversationExportOptions{Title: "Greeting"}); v.Exported {
			log.Println(len(v.Content), "bytes to save")
		}
	}
	ui.Render(view, 400, 300, 1)
}
