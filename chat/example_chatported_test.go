package chat_test

import (
	"fmt"
	"log"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func ExampleChatContainer() {
	var thread chat.MessageListState
	msgs := []string{"Hello", "Bonjour"}
	view := func() {
		chat.ChatContainer(&thread, msgs, func(m string) string { return m }, chat.ChatContainerOptions[string]{
			Input: func() { ui.Text("Composer goes here") },
		}, func(m string) { ui.Text(m) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMessageList() {
	var list chat.MessageListState
	ids := []string{"m1", "m2", "m3"}
	view := func() {
		chat.MessageList(&list, ids, func(id string) string { return id }, chat.MessageListOptions[string]{},
			func(id string) { ui.Text("Message " + id) })
		ui.Text(func() string { return fmt.Sprint("unread ", list.Unread()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMessageBubble() {
	view := func() {
		chat.MessageBubble(chat.MessageAssistant, chat.MessageBubbleOptions{Name: "Herald"}, func() {
			ui.Text("The ball begins at nine.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCodeBlock() {
	view := func() {
		chat.CodeBlock("func bow() {}", chat.CodeBlockOptions{Language: "go", LineNumbers: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleLinkPreviewCard() {
	view := func() {
		p := chat.LinkPreview{URL: "https://example.com", Title: "The Palace", Site: "example.com"}
		chat.LinkPreviewCard(p, func() { fmt.Println("open", p.URL) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleScrollToBottomButton() {
	var list chat.MessageListState
	view := func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			chat.ScrollToBottomButton(func() bool { return !list.AtEnd() }, func() int { return 3 }, list.ScrollToEnd)
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTokenCounter() {
	used := ui.NewSignal(1234)
	view := func() {
		chat.TokenCounter(used.Get, func() int { return 8000 })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleContextWindowMeter() {
	segments := []chat.ContextSegment{{ID: "system", Label: "System", Tokens: 1200}, {ID: "history", Label: "History", Tokens: 58000}}
	view := func() {
		chat.ContextWindowMeter(segments, 128000, chat.ContextWindowMeterOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleStreamingText() {
	reply := ui.NewSignal("The decree reads")
	view := func() {
		chat.StreamingText(reply, chat.StreamingTextOptions{Streaming: func() bool { return true }, Smooth: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleQuoteReply() {
	view := func() {
		chat.QuoteReply("Marie", "Let them eat cake.", func() { fmt.Println("jump to the quoted message") })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleBranchNavigator() {
	branch := ui.NewSignal(1)
	view := func() {
		chat.BranchNavigator(branch, func() int { return 3 }).OnChange(func() {
			fmt.Println("show branch", branch.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleErrorMessage() {
	until := time.Now().Add(30 * time.Second)
	view := func() {
		opts := chat.ErrorMessageOptions{RetryAt: func() time.Time { return until }}
		chat.ErrorMessage("429 Too Many Requests", func() { fmt.Println("send again") }, opts)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleDateSeparator() {
	view := func() {
		chat.DateSeparator(core.DateOf(time.Now()), chat.DateSeparatorOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAttachmentChip() {
	file := chat.Attachment{Name: "guests.csv", Size: 4096, Uploading: true, Progress: 0.4}
	view := func() {
		chat.AttachmentChip(func() chat.Attachment { return file }, chat.AttachmentChipOptions{
			OnRemove: func() { fmt.Println("cancel the upload") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMessageHeader() {
	view := func() {
		chat.MessageHeader(chat.MessageHeaderOptions{Model: "herald-2", Time: time.Now(),
			Status: func() chat.MessageStatus { return chat.MessageSent }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleImageGrid() {
	pic := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3"/>`))
	view := func() {
		chat.ImageGrid([]chat.GridImage{{ID: "portrait", Source: pic, Alt: "Portrait"}}, chat.ImageGridOptions{
			OnRetry: func(id string) { fmt.Println("reload", id) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleFileMessage() {
	view := func() {
		chat.FileMessage(chat.FileMessageOptions{Name: "treaty.pdf", Size: 2621440,
			OnDownload: func() { fmt.Println("save treaty.pdf") }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleThinkingBlock() {
	open := ui.NewSignal(false)
	view := func() {
		chat.ThinkingBlock(open, chat.ThinkingBlockOptions{Elapsed: func() time.Duration { return 12 * time.Second }}, func() {
			ui.Text("Weigh the guest list.")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleThinkingIndicator() {
	view := func() {
		chat.ThinkingIndicator(chat.ThinkingIndicatorOptions{Phase: func() string { return "Searching the archives" }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVoiceInputButton() {
	recording, started := ui.NewSignal(false), ui.NewSignal(time.Time{})
	view := func() {
		chat.VoiceInputButton(func() {
			started.Set(time.Now())
			recording.Set(!recording.Peek())
		}, chat.VoiceInputOptions{Recording: recording.Get, Started: started.Get})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleVoiceWaveform() {
	levels := []float32{0.2, 0.6, 0.9, 0.4, 0.1}
	view := func() {
		chat.VoiceWaveform(levels, chat.VoiceWaveformOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMarkdownView() {
	view := func() {
		chat.MarkdownView("# Decree\n\nSee **the guide** at [the court](https://example.com).", chat.MarkdownViewOptions{
			OnLink: func(url string) { fmt.Println("open", url) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTableBlock() {
	view := func() {
		chat.TableBlock([]string{"Guest", "Seat"}, [][]string{{"Marie", "1"}}, chat.TableBlockOptions{
			OnCopy: func() { fmt.Println("copied as TSV") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAudioMessage() {
	pos := ui.NewSignal(5 * time.Second)
	view := func() {
		chat.AudioMessage(pos, chat.AudioMessageOptions{Duration: time.Minute}).OnChange(func() {
			fmt.Println("seek", pos.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTypingIndicator() {
	view := func() {
		chat.TypingIndicator("Herald")
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleWelcomeScreen() {
	cards := []chat.CapabilityCard{{ID: "write", Title: "Write", Examples: []string{"Draft a decree"}}}
	view := func() {
		chat.WelcomeScreen(chat.WelcomeScreenOptions{Greeting: "Good evening", Cards: cards,
			OnExample: func(text string) { log.Println("ask", text) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSuggestionChips() {
	input := ui.NewSignal("")
	view := func() {
		chat.SuggestionChips(input, []chat.Suggestion{{ID: "ball", Text: "Plan a ball"}, {ID: "sonnet", Text: "Write a sonnet"}},
			chat.SuggestionChipsOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCapabilityCards() {
	cards := []chat.CapabilityCard{{ID: "plan", Title: "Plan", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball"}}}
	view := func() {
		chat.CapabilityCards(cards, func(text string) { log.Println("ask", text) }, chat.CapabilityCardsOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleStopGeneratingButton() {
	generating := ui.NewSignal(true)
	view := func() {
		chat.StopGeneratingButton(func() { generating.Set(false) }, chat.StopGeneratingButtonOptions{Generating: generating.Get})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCostEstimator() {
	view := func() {
		chat.CostEstimator(chat.CostEstimatorOptions{InputTokens: func() int { return 12000 }, OutputTokens: func() int { return 3400 },
			InputPrice: 3, OutputPrice: 15})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSendButton() {
	streaming := ui.NewSignal(false)
	view := func() {
		chat.SendButton(func() { streaming.Set(true) }, chat.SendButtonOptions{
			Streaming: streaming.Get, Shortcut: "Enter", OnStop: func() { streaming.Set(false) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleArtifactCard() {
	view := func() {
		chat.ArtifactCard(func() { log.Println("open artifact panel") },
			chat.ArtifactCardOptions{Title: "seating.go", Detail: func() string { return "Go · 120 lines" }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleChatEmptyState() {
	view := func() {
		chat.ChatEmptyState(chat.ChatEmptyStateOptions{Kind: chat.ChatEmptyOffline, OnAction: func() { log.Println("reconnect") }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMessageActions() {
	rating := ui.NewSignal(chat.FeedbackNone)
	view := func() {
		chat.MessageActions(chat.MessageAssistant, func(a chat.MessageAction) { fmt.Println("action", a) },
			chat.MessageActionsOptions{Feedback: rating})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleMessageEditor() {
	draft := ui.NewSignal("Hello")
	view := func() {
		chat.MessageEditor(draft, chat.MessageEditorOptions{Original: "Hello", OnSave: func() { fmt.Println("new branch from", draft.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleRegenerateMenu() {
	view := func() {
		chat.RegenerateMenu(func(c chat.RegenerateChoice) { log.Println("retry", c.Kind, c.Model, c.Variant) },
			chat.RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSearchProgress() {
	stages := []chat.SearchStage{{ID: "web", Label: "Searching the web", Done: true}, {ID: "read", Label: "Reading sources"}}
	view := func() {
		chat.SearchProgress(chat.SearchProgressOptions{
			Query:  func() string { return "Versailles" },
			Read:   func() int { return 3 },
			Total:  func() int { return 8 },
			Stages: func() []chat.SearchStage { return stages },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSystemPromptEditor() {
	prompt, saved := ui.NewSignal("You are helpful."), ui.NewSignal("You are helpful.")
	view := func() {
		chat.SystemPromptEditor(prompt, chat.SystemPromptEditorOptions{Default: "You are helpful.", Saved: saved.Get,
			OnSave: func() { saved.Set(prompt.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}
