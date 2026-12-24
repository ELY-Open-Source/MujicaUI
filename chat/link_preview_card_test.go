package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var linkPreviewSample = LinkPreview{
	URL: "https://example.com/versailles", Title: "The Palace of Versailles",
	Description: "A royal château in the Île-de-France region, seat of the court from 1682.", Site: "example.com",
}

func TestLinkPreviewCardShowsMetadataAndOpens(t *testing.T) {
	opened := 0
	p := linkPreviewSample
	p.Thumbnail = imageGridPicture("#7D2034")
	tt := open(t, 500, 200, func() { LinkPreviewCard(p, func() { opened++ }) })
	for _, s := range []string{"example.com", "The Palace of Versailles", "A royal château"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("The Palace of Versailles")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if opened != 2 {
		t.Fatalf("opened %d", opened)
	}
}

func TestLinkPreviewCardSiteFallsBackToURL(t *testing.T) {
	tt := open(t, 400, 200, func() { LinkPreviewCard(LinkPreview{URL: "https://a.io/x", Title: "X"}, func() {}) })
	if !tt.HasText("https://a.io/x") {
		t.Fatalf("texts %q", tt.Texts())
	}
	mustPanic(t, "mujica: LinkPreviewCard needs URL and Title", func() {
		render(func() { LinkPreviewCard(LinkPreview{URL: "https://a.io"}, func() {}) })
	})
}

func TestLinkPreviewCardSnapshot(t *testing.T) {
	p := linkPreviewSample
	p.Thumbnail = imageGridPicture("#AD9164")
	snapshot(t, "link_preview_card", 460, 130, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { LinkPreviewCard(p, func() {}) })
	})
}
