package chat

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestDragDropOverlayIdleShowsContentOnly(t *testing.T) {
	tt := open(t, 300, 200, func() {
		DragDropOverlay(func(_, _ []string) {}, DragDropOverlayOptions{}, func() { ui.Text("Chat") })
	})
	if !tt.HasText("Chat") || tt.HasText("Drop files to attach") {
		t.Fatalf("idle overlay: %q", tt.Texts())
	}
}

func TestDragDropOverlaySplitsByAccept(t *testing.T) {
	images := func(p string) bool { return strings.HasSuffix(p, ".png") }
	ok, no := dragDropSplit([]string{"/a.png", "/b.exe", "/c.png"}, images)
	if !slices.Equal(ok, []string{"/a.png", "/c.png"}) || !slices.Equal(no, []string{"/b.exe"}) {
		t.Fatalf("ok %v no %v", ok, no)
	}
	ok, no = dragDropSplit([]string{"/b.exe"}, nil)
	if len(ok) != 1 || no != nil {
		t.Fatalf("nil accept: ok %v no %v", ok, no)
	}
}

func TestDragDropOverlayNeedsContent(t *testing.T) {
	mustPanic(t, "mujica: DragDropOverlay needs content", func() {
		render(func() { DragDropOverlay(func(_, _ []string) {}, DragDropOverlayOptions{}, nil) })
	})
	mustPanic(t, "mujica: DragDropOverlay requires non-nil onDrop", func() {
		render(func() { DragDropOverlay(nil, DragDropOverlayOptions{}, func() {}) })
	})
}

// TestDragDropOverlaySnapshot captures the active drop mask.
func TestDragDropOverlaySnapshot(t *testing.T) {
	snapshot(t, "drag_drop_overlay", 420, 220, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			ui.Text("A conversation sits under the mask.")
			dragDropMask(core.Msg("drag_drop_overlay.hint"))
		})
	})
}
