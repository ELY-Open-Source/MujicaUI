package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func mentionInputDemo(log func(string)) {
	text := ui.NewSignal("")
	mentions := ui.NewSignalFunc([]input.Mention(nil), nil)
	disabled := ui.NewSignal(false)
	people := []input.MentionCandidate{{ID: "u1", Name: "Alice"}, {ID: "u2", Name: "Albert"}, {ID: "u3", Name: "Bob"}, {ID: "u4", Name: "Sakiko"}, {ID: "u5", Name: "Mutsumi"}}
	feedbackColumn(func() {
		ui.Checkbox(disabled, "Disabled")
		feedbackSection("Type @ to mention someone", func() {
			root, _ := input.MentionInput(text, mentions, input.MentionInputOptions{
				Placeholder: "Write a comment…", Label: "Comment",
				Candidates: func(q string) []input.MentionCandidate {
					var out []input.MentionCandidate
					for _, p := range people {
						if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(q)) {
							out = append(out, p)
						}
					}
					return out
				},
				OnSubmit: func() { log("mention: submitted") },
			})
			root.Disabled(disabled).Style(s.Width(420)).OnChange(func() { log(fmt.Sprintf("mention: %d mentions", len(mentions.Peek()))) })
			// One person may be mentioned twice, so a row is its mention's place in the text.
			ui.For(mentions.Get, func(m input.Mention) input.Mention { return m }, func(m input.Mention) {
				ui.Text(fmt.Sprintf("@%s → %s", m.Name, m.ID))
			})
		})
	})
}

func colorPaletteDemo(log func(string)) {
	color := ui.NewSignal(s.Hex("#7D2034"))
	custom, disabled := ui.NewSignal(true), ui.NewSignal(false)
	swatches := []input.ColorSwatch{
		{Color: s.Hex("#7D2034"), Name: "Wine"}, {Color: s.Hex("#A12635"), Name: "Crimson"}, {Color: s.Hex("#AD9164"), Name: "Old gold"},
		{Color: s.Hex("#805714"), Name: "Bronze"}, {Color: s.Hex("#326247"), Name: "Ivy"}, {Color: s.Hex("#355E80"), Name: "Slate blue"},
		{Color: s.Hex("#4B3A5A"), Name: "Plum"}, {Color: s.Hex("#211C1D"), Name: "Ink"}, {Color: s.Hex("#6A5B55"), Name: "Taupe"},
		{Color: s.Hex("#D2C3AF"), Name: "Parchment"}, {Color: s.Hex("#F2EBDD"), Name: "Ivory"}, {Color: s.Hex("#FFFFFF"), Name: "White"},
	}
	feedbackColumn(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Checkbox(custom, "Custom entry")
			ui.Checkbox(disabled, "Disabled")
		})
		ui.DynamicOn(custom.Get, func(entry bool) {
			input.ColorPalette(color, swatches, input.ColorPaletteOptions{Columns: 6, Custom: entry, Label: "Tag color"}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("palette: %v", color.Peek()))
			})
		})
	})
}

func signaturePadDemo(log func(string)) {
	strokes := ui.NewSignalFunc([][]input.SignaturePoint(nil), nil)
	disabled := ui.NewSignal(false)
	ui.Column().Style(s.Gap(16), s.Width(480)).Children(func() {
		ui.Checkbox(disabled, "Disabled")
		input.SignaturePad(strokes, input.SignaturePadOptions{}).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("signature: %d strokes, %d bytes of path", len(strokes.Peek()), len(input.SignaturePath(strokes.Peek()))))
		})
	})
}

func bannerDemo(log func(string)) {
	sev, action, closable, open := ui.NewSignal(2), ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(sev, "Info", "Success", "Warning", "Error")
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(action, "Action")
				ui.Checkbox(closable, "Closable")
			})
		})
		opts := input.BannerOptions{
			Severity: func() core.Severity { return feedbackSeverities[sev.Get()] },
			Action: func() string {
				if action.Get() {
					return "Details"
				}
				return ""
			},
			OnAction: func() { log("banner: action") },
		}
		ui.DynamicOn(closable.Get, func(dismiss bool) {
			var shown *ui.Signal[bool]
			if dismiss {
				shown = open
			}
			input.Banner(shown, "Scheduled maintenance tonight from 22:00 to 23:00.", opts).OnChange(func() { log("banner: closed") })
		})
		ui.Show(func() bool { return !open.Get() }, func() {
			input.Button("Show again", func() {
				open.Set(true)
				log("banner: reopened")
			}, input.ButtonOptions{Variant: feedbackSecondary})
		})
	})
}

func undoToastDemo(log func(string)) {
	notes := ui.NewSignalFunc([]string{"Call the florist", "Book the hall", "Order candles"}, nil)
	removed, open, seconds := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(5.0)
	feedbackColumn(func() {
		feedbackRow(12, func() {
			ui.Text(func() string { return fmt.Sprintf("Countdown %.0f s", seconds.Get()) })
			ui.Slider(seconds, 2, 10).Style(s.Width(200))
		})
		ui.For(notes.Get, func(n string) string { return n }, func(n string) {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Text(n).Style(s.Grow(1))
				input.Button("Delete", func() {
					removed.Set(n)
					open.Set(true)
					notes.Set(slices.DeleteFunc(slices.Clone(notes.Peek()), func(o string) bool { return o == n }))
					log("undo toast: deleted " + n)
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
			})
		})
	})
	// The toast reads its duration once, so a new one remakes it.
	ui.DynamicOn(seconds.Get, func(sec float64) {
		feedback.UndoToast(open, func() string { return "Deleted “" + removed.Get() + "”" }, feedback.UndoToastOptions{
			Duration: time.Duration(sec * float64(time.Second)),
			OnUndo: func() {
				notes.Set(append(slices.Clone(notes.Peek()), removed.Peek()))
				log("undo toast: undone " + removed.Peek())
			},
			OnExpire: func() { log("undo toast: expired") },
		})
	})
}

func masonryDemo(log func(string)) {
	count, width := ui.NewSignal(40.0), ui.NewSignal(180.0)
	k := core.Tokens()
	items := func() []int {
		all := make([]int, int(count.Get()))
		for i := range all {
			all[i] = i
		}
		return all
	}
	feedbackColumn(func() {
		feedbackRow(12, func() {
			ui.Text(func() string { return fmt.Sprintf("Items %.0f", count.Get()) })
			ui.Slider(count, 1, 10000).Style(s.Width(200)).OnChange(func() { log(fmt.Sprintf("masonry: %d items", int(count.Peek()))) })
			ui.Text(func() string { return fmt.Sprintf("Column %.0f", width.Get()) })
			ui.Slider(width, 120, 320).Style(s.Width(160))
		})
		input.Masonry(items, func(i int) int { return i }, input.MasonryOptions{ColumnWidth: func() float32 { return float32(width.Get()) }}, func(i int) {
			card := ui.Column().Style(s.Height(s.Length(float32(60+i*37%90))), s.Padding(10), s.Background(k.Surface),
				s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4), s.Cursor(s.CursorPointer))
			card.OnClick(func() { log("masonry: clicked card " + strconv.Itoa(i+1)) })
			card.Children(func() { ui.Text("Card " + strconv.Itoa(i+1)) })
		}).Style(s.Width(s.Fill), s.Height(420))
	})
}

func resizablePanelGroupDemo(log func(string)) {
	sizes := ui.NewSignalFunc([]float32(nil), nil)
	vertical, disabled := ui.NewSignal(false), ui.NewSignal(false)
	k := core.Tokens()
	pane := func(name string) func() {
		return func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Background(k.Surface)).Children(func() { ui.Text(name) })
		}
	}
	feedbackColumn(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Checkbox(vertical, "Vertical").OnChange(func() { sizes.Set(nil) })
			ui.Checkbox(disabled, "Disabled")
		})
		ui.DynamicOn(vertical.Get, func(up bool) {
			input.ResizablePanelGroup(sizes, []input.ResizablePanel{
				{ID: "files", Label: "Files", Collapsible: true, Build: pane("Files")},
				{ID: "editor", Label: "Editor", Min: 160, Build: pane("Editor")},
				{ID: "outline", Label: "Outline", Collapsible: true, Build: pane("Outline")},
			}, input.ResizablePanelGroupOptions{Vertical: up, OnCommit: func() { log(fmt.Sprintf("panels: save %.2f", sizes.Peek())) }}).
				Disabled(disabled).Style(s.Width(s.Fill), s.Height(320))
		})
	})
}

func dockPanelDemo(log func(string)) {
	layout := ui.NewSignalFunc(input.DockLayout{Zones: [4][]string{{"editor"}, {"files"}, {"outline"}, {"terminal", "problems"}}}, nil)
	disabled := ui.NewSignal(false)
	var items []input.DockItem
	for _, id := range []string{"files", "editor", "outline", "terminal", "problems"} {
		items = append(items, input.DockItem{ID: id, Title: strings.ToUpper(id[:1]) + id[1:], Build: func() { ui.Text("Contents of " + id) }})
	}
	feedbackColumn(func() {
		ui.Checkbox(disabled, "Disabled")
		input.DockPanel(layout, items).Disabled(disabled).Style(s.Width(s.Fill), s.Height(440)).OnChange(func() {
			log(fmt.Sprintf("dock: save %v", layout.Peek().Zones))
		})
	})
}

func qrCodeDemo(log func(string)) {
	text, level, size := ui.NewSignal("https://example.com/mujica"), ui.NewSignal(1), ui.NewSignal(200.0)
	levels := []input.QRLevel{input.QRLow, input.QRMedium, input.QRQuartile, input.QRHigh}
	version := func() string {
		m, err := input.EncodeQR([]byte(text.Get()), levels[level.Get()])
		if err != nil {
			return ""
		}
		return fmt.Sprintf("Version %d, mask %d, %d × %d modules", m.Version, m.Mask, m.Size(), m.Size())
	}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.TextInput(text).Style(s.Width(360)).OnChange(func() { log(fmt.Sprintf("qr: %d bytes", len(text.Peek()))) })
			ui.Segmented(level, "L", "M", "Q", "H").OnChange(func() { log("qr: level " + levels[level.Peek()].String()) })
			feedbackRow(12, func() {
				ui.Text(func() string { return fmt.Sprintf("Size %.0f", size.Get()) })
				ui.Slider(size, 100, 320).Style(s.Width(200))
			})
		})
		input.QRCode(text, input.QRCodeOptions{Level: func() input.QRLevel { return levels[level.Get()] }, Size: func() float32 { return float32(size.Get()) }})
		ui.Show(func() bool { return version() != "" }, func() { ui.Text(version) })
	})
}

func activityFeedDemo(log func(string)) {
	c := ui.Current()
	now := c.Now()
	var first []feedback.Activity
	actors := []string{"Sakiko", "Mutsumi", "Uika", "Umiri", "Nyamu"}
	verbs := []string{"commented on", "edited", "approved", "closed", "opened"}
	for i := range 400 {
		first = append(first, feedback.Activity{ID: strconv.Itoa(i), Actor: actors[i%5], Action: verbs[i*3%5], Object: fmt.Sprintf("Score #%d", 400-i), Time: now.Add(-time.Duration(i) * 97 * time.Minute)})
	}
	events := ui.NewSignalFunc(first, nil)
	feedbackColumn(func() {
		input.Button("Add event", func() {
			e := feedback.Activity{ID: fmt.Sprint("n", len(events.Peek())), Actor: "You", Action: "added", Object: "a new note", Time: c.Now()}
			events.Set(append([]feedback.Activity{e}, events.Peek()...))
			log("activity: added " + e.ID)
		}, input.ButtonOptions{Variant: feedbackSecondary}).Style(s.AlignSelf(s.Start))
		feedback.ActivityFeed(events.Get, feedback.ActivityFeedOptions{}).Style(s.Width(s.Fill), s.Height(420))
	})
}
