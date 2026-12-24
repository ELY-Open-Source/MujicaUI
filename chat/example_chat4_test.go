//go:build mujica_old

package chat_test

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func ExampleVoiceInputButton() {
	var rec chat.VoiceInputOptions
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.VoiceInputButton(c, rec).Changed() {
			rec = chat.VoiceInputOptions{Recording: !rec.Recording, Started: time.Now()}
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVoiceWaveform() {
	levels := []float32{0.2, 0.6, 0.9, 0.4, 0.1}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.VoiceWaveform(c, levels, chat.VoiceWaveformOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleModelSelector() {
	model := "herald"
	models := []chat.ModelOption{{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision"}, ContextTokens: 200000}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.ModelSelector(c, &model, models, chat.ModelSelectorOptions{}).Changed() {
			fmt.Println("model", model)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleModeSelector() {
	mode := chat.ModeChat
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.ModeSelector(c, &mode, chat.ModeSelectorOptions{}).Changed() {
			fmt.Println("mode", mode)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleParameterPanel() {
	temperature := 1.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		params := []chat.ModelParam{{Label: "Temperature", Value: &temperature, Min: 0, Max: 2, Step: 0.1, Default: 1}}
		chat.ParameterPanel(c, params)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSendButton() {
	streaming := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.SendButton(c, chat.SendButtonOptions{Streaming: streaming, Shortcut: "Enter"})
		if r.Sent() || r.Stopped() {
			streaming = r.Sent()
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSourceCard() {
	var cites chat.CitationState
	src := chat.Source{Title: "Hall of Mirrors", URL: "https://example.org/hall", Snippet: "Seventeen arches."}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.SourceCard(c, 1, src, &cites).Clicked() {
			fmt.Println("open", src.URL)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSourcesPanel() {
	var cites chat.CitationState
	sources := []chat.Source{{Title: "Hall of Mirrors", URL: "https://example.org/hall"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if n, ok := chat.SourcesPanel(c, sources, &cites).Opened(); ok {
			fmt.Println("open", sources[n-1].URL)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMarkdownView() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if url, ok := chat.MarkdownView(c, "# Decree\n\nSee **the guide** at [the court](https://example.com).").Link(); ok {
			fmt.Println("open", url)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTableBlock() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.TableBlock(c, []string{"Guest", "Seat"}, [][]string{{"Marie", "1"}}, chat.TableBlockOptions{}).Copied() {
			fmt.Println("copied as TSV")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAudioMessage() {
	pos := 5 * time.Second
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := chat.AudioMessage(c, chat.AudioMessageOptions{Duration: time.Minute, Position: pos})
		if d, ok := r.Seek(); ok {
			pos = d
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTypingIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.TypingIndicator(c, "Herald")
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWelcomeScreen() {
	cards := []chat.CapabilityCard{{Title: "Write", Examples: []string{"Draft a decree"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.WelcomeScreen(c, chat.WelcomeScreenOptions{Greeting: "Good evening", Cards: cards}); v.Example != "" {
			log.Println("ask", v.Example)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSuggestionChips() {
	input := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.SuggestionChips(c, &input, []string{"Plan a ball", "Write a sonnet"}, chat.SuggestionChipsOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCapabilityCards() {
	cards := []chat.CapabilityCard{{Title: "Plan", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if v := chat.CapabilityCards(c, cards, chat.CapabilityCardsOptions{}); v.Example != "" {
			log.Println("ask", v.Example)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStopGeneratingButton() {
	generating := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if chat.StopGeneratingButton(c, chat.StopGeneratingButtonOptions{Generating: generating}).Changed() {
			generating = false
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCostEstimator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chat.CostEstimator(c, chat.CostEstimatorOptions{InputTokens: 12000, OutputTokens: 3400, InputPrice: 3, OutputPrice: 15})
	}
	ui.Render(view, 400, 300, 1)
}
