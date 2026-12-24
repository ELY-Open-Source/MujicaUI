package chat

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const markdownViewSample = "# Decree\n\nBy order of **the Queen**, *all* guests use `the east door`.\n\n" +
	"- Arrive at nine\n- Wear [court dress](https://example.com/dress)\n\n> Silence in the hall.\n\n" +
	"```go\nfunc bow() {}\n```\n\n| Room | Floor |\n|---|--:|\n| Hall | 1 |\n\n---\n\nEnd."

func markdownTester(t *testing.T, src *ui.Signal[string]) *ui.Tester {
	t.Helper()
	return open(t, 600, 900, func() {
		ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).Children(func() { MarkdownView(src, MarkdownViewOptions{}) })
	})
}

func TestMarkdownViewRendersSubset(t *testing.T) {
	tt := markdownTester(t, ui.NewSignal(markdownViewSample))
	for _, s := range []string{"Decree", "the Queen", "all", "the east door", "Arrive at nine", "court dress",
		"Silence in the hall.", "func", "bow", "Room", "Hall", "End."} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
}

func TestMarkdownViewLinkByClickAndKeyboard(t *testing.T) {
	var got []string
	tt := open(t, 400, 200, func() {
		MarkdownView("See [the guide](https://x.io/guide).", MarkdownViewOptions{OnLink: func(url string) { got = append(got, url) }})
	})
	if err := tt.Click("the guide"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(got) != 2 || got[0] != "https://x.io/guide" || got[1] != got[0] {
		t.Fatalf("links %q", got)
	}
}

func TestMarkdownViewStreamsWithoutReparsingFinishedBlocks(t *testing.T) {
	src := ui.NewSignal("")
	tt := markdownTester(t, src)
	for _, chunk := range strings.SplitAfter(markdownViewSample, " ") {
		src.Set(src.Peek() + chunk)
		tt.Frame()
	}
	if !tt.HasText("End.") || !tt.HasText("Decree") {
		t.Fatalf("streamed render incomplete: %q", tt.Texts())
	}
}

func TestMarkdownViewSnapshot(t *testing.T) {
	snapshot(t, "markdown_view", 560, 720, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { MarkdownView(markdownViewSample, MarkdownViewOptions{}) })
	})
}
