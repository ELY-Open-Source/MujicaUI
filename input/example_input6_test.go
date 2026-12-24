//go:build mujica_old

package input_test

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleCopyButton() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.CopyButton(c, "https://example.com/invite/42", input.CopyButtonOptions{Label: "Copy link"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMentionInput() {
	text, mentions := "", []input.Mention(nil)
	people := []input.MentionCandidate{{ID: "u1", Name: "Alice"}, {ID: "u2", Name: "Bob"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.MentionInput(c, &text, &mentions, input.MentionInputOptions{
			Label: "Comment",
			Candidates: func(q string) []input.MentionCandidate {
				var out []input.MentionCandidate
				for _, p := range people {
					if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(q)) {
						out = append(out, p)
					}
				}
				return out
			},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleKnob() {
	gain := 35.0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Knob(c, &gain, input.KnobOptions{Label: "Gain", Ticks: 11})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRating() {
	stars := 3.5
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Rating(c, &stars, input.RatingOptions{Step: 0.5, ShowValue: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFilePicker() {
	var paths []string
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.FilePicker(c, &paths, input.FilePickerOptions{
			Multiple: true,
			Filters:  []mygo.FileFilter{{Name: "Scores", Extensions: []string{"pdf", "mid"}}},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFileDropZone() {
	var files []input.DroppedFile
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.FileDropZone(c, &files, input.FileDropZoneOptions{
			Extensions: []string{"png", "jpg"}, MaxFiles: 3, MaxSize: 5 << 20,
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleIconButton() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.IconButton(c, icons.Must("settings"), "Settings", input.IconButtonOptions{Variant: input.Ghost}).Clicked() {
			fmt.Println("open settings")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSearchInput() {
	var query string
	current := 0
	text := "rose lys rose crown rose"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		matches := 0
		if query != "" {
			matches = strings.Count(text, query)
		}
		r := input.SearchInput(c, &query, input.SearchInputOptions{Find: true, Matches: matches, Current: &current})
		if r.Moved() {
			fmt.Println("show match", current)
		}
	}
	ui.Render(view, 400, 300, 1)
}
