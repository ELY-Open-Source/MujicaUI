package media

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func lightboxImages() []data.ViewerImage {
	return []data.ViewerImage{
		{ID: "hall", Source: mediaTestBitmap(160, 90), Alt: "The grand hall"},
		{ID: "tower", Source: mediaTestBitmap(90, 160), Alt: "The east tower"},
		{ID: "garden", Source: mediaTestBitmap(120, 120), Alt: "The garden"},
	}
}

func TestLightboxBrowseAndClose(t *testing.T) {
	open, index, n, closed := ui.NewSignal(false), ui.NewSignal(0), 0, 0
	images := lightboxImages()
	tt := snaptest.Open(t, 640, 480, core.Settings{}, ui.TesterOptions{}, func() {
		input.Button("Open gallery", func() { open.Set(true) }, input.ButtonOptions{})
		Lightbox(open, index, images, LightboxOptions{OnChange: func(int) { n++ }, OnClose: func() { closed++ }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || !tt.HasText("The grand hall") || !tt.HasText("1 of 3") {
		t.Fatalf("not open: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if index.Peek() != 2 || n != 2 || !tt.HasText("The garden") {
		t.Fatalf("index %d changes %d", index.Peek(), n)
	}
	if err := tt.Click("Previous image"); err != nil {
		t.Fatal(err)
	}
	if index.Peek() != 1 {
		t.Fatalf("previous: %d", index.Peek())
	}
	index.Set(0)
	tt.Frame()
	if n != 3 || !tt.HasText("The grand hall") {
		t.Fatalf("the app's index: changes %d, texts %v", n, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || closed != 1 {
		t.Fatal("Escape did not close")
	}
	if !tt.Focused("Open gallery") {
		t.Fatal("focus not restored to the opener")
	}
	open.Set(true)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	if closed != 1 || tt.HasText("1 of 3") {
		t.Fatalf("the app's own closing: closed %d", closed)
	}
}

func TestLightboxBadIndex(t *testing.T) {
	open, index := ui.NewSignal(true), ui.NewSignal(5)
	mediaPanics(t, "index", func() { Lightbox(open, index, lightboxImages(), LightboxOptions{}) })
}

func TestLightboxSnapshot(t *testing.T) {
	open, index := ui.NewSignal(true), ui.NewSignal(0)
	images := lightboxImages()
	snapshot(t, "lightbox", 520, 360, func() {
		Lightbox(open, index, images, LightboxOptions{})
	})
}
