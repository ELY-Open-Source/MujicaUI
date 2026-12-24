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
	view := func() {
		input.CopyButton("https://example.com/invite/42", input.CopyButtonOptions{Label: "Copy link"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMentionInput() {
	text, mentions := ui.NewSignal(""), ui.NewSignalFunc[[]input.Mention](nil, nil)
	people := []input.MentionCandidate{{ID: "u1", Name: "Alice"}, {ID: "u2", Name: "Bob"}}
	view := func() {
		input.MentionInput(text, mentions, input.MentionInputOptions{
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
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleKnob() {
	gain := ui.NewSignal(35.0)
	view := func() {
		input.Knob(gain, input.KnobOptions{Label: "Gain", Ticks: 11})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleRating() {
	stars := ui.NewSignal(3.5)
	view := func() {
		input.Rating(stars, input.RatingOptions{Step: 0.5, ShowValue: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFilePicker() {
	paths := ui.NewSignalFunc[[]string](nil, nil)
	view := func() {
		input.FilePicker(paths, input.FilePickerOptions{
			Multiple: true,
			Filters:  []mygo.FileFilter{{Name: "Scores", Extensions: []string{"pdf", "mid"}}},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFileDropZone() {
	files := ui.NewSignalFunc[[]input.DroppedFile](nil, nil)
	view := func() {
		input.FileDropZone(files, input.FileDropZoneOptions{
			Extensions: []string{"png", "jpg"}, MaxFiles: 3, MaxSize: 5 << 20,
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleIconButton() {
	view := func() {
		open := func() { fmt.Println("open settings") }
		input.IconButton(icons.Must("settings"), "Settings", open, input.IconButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSearchInput() {
	query, current := ui.NewSignal(""), ui.NewSignal(0)
	text := "rose lys rose crown rose"
	matches := func() int {
		if query.Get() == "" {
			return 0
		}
		return strings.Count(text, query.Get())
	}
	view := func() {
		input.SearchInput(query, input.SearchInputOptions{Find: true, Matches: matches, Current: current,
			OnMove: func() { fmt.Println("show match", current.Peek()) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
