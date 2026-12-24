package chat

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pasteImages() []PastedImage {
	return []PastedImage{
		{ID: "a", Source: imageGridPicture("#7D2034"), Name: "screenshot 1"},
		{ID: "b", Source: imageGridPicture("#355E80"), Name: "screenshot 2"},
	}
}

func TestPasteImagePreviewRemoves(t *testing.T) {
	list, off := ui.NewSignalFunc(pasteImages(), nil), ui.NewSignal(false)
	tt := open(t, 400, 150, func() {
		ui.Column().Style(s.Padding(16)).Disabled(off).Children(func() {
			PasteImagePreview(list, func(id string) {
				list.Set(slices.DeleteFunc(slices.Clone(list.Peek()), func(im PastedImage) bool { return im.ID == id }))
			})
		})
	})
	if _, ok := tt.Find("screenshot 2"); !ok {
		t.Fatal("thumbnail not named")
	}
	_ = tt.Click("Remove image screenshot 1")
	if imgs := list.Peek(); len(imgs) != 1 || imgs[0].ID != "b" {
		t.Fatalf("left %v", imgs)
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Remove image screenshot 2")
	if len(list.Peek()) != 1 {
		t.Fatal("disabled preview removed an image")
	}
}

func TestPasteImagePreviewNeedsSource(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic without a source")
		}
	}()
	render(func() { PasteImagePreview([]PastedImage{{ID: "x"}}, func(string) {}) })
}

func TestPasteImagePreviewSnapshot(t *testing.T) {
	snapshot(t, "paste_image_preview", 240, 110, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { PasteImagePreview(pasteImages(), func(string) {}) })
	})
}

func TestPasteImagePreviewKeyboard(t *testing.T) {
	removed := ""
	tt := open(t, 400, 160, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			PasteImagePreview(pasteImages(), func(id string) { removed = id })
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if removed != "a" {
		t.Fatalf("removed %q, want a", removed)
	}
}
