package data

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// viewerPicture is red on the left half and blue on the right.
func viewerPicture() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := range 100 {
		for x := range 200 {
			c := color.RGBA{200, 30, 30, 255}
			if x >= 100 {
				c = color.RGBA{30, 30, 200, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

type viewerHarness struct {
	open    *ui.Signal[bool]
	index   *ui.Signal[int]
	images  []ViewerImage
	changes int
	closes  int
}

func newViewerHarness() *viewerHarness {
	pic := viewerPicture()
	return &viewerHarness{open: ui.NewSignal(true), index: ui.NewSignal(0),
		images: []ViewerImage{{"rose", pic, "Rose window"}, {"choir", pic, "Choir stalls"}, {"crypt", pic, "Crypt door"}}}
}

func (h *viewerHarness) view() {
	ImageViewer(h.open, h.index, h.images, ImageViewerOptions{OnChange: func(int) { h.changes++ }, OnClose: func() { h.closes++ }})
}

func centerPixel(tt *ui.Tester) color.RGBA {
	r, _ := tt.Find("Rose window") // the stage, by its Label
	return color.RGBAModel.Convert(tt.Image().At(int(r.X+r.W/2), int(r.Y+r.H/2))).(color.RGBA)
}

func TestImageViewerSwitchAndClose(t *testing.T) {
	h := newViewerHarness()
	tt := showLight(t, 640, 480, h.view)
	if !tt.HasText("Image 1 of 3") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Previous image")
	if h.index.Peek() != 0 {
		t.Fatal("previous moved before the first image")
	}
	_ = tt.Click("Next image")
	if h.index.Peek() != 1 || h.changes != 1 || !tt.HasText("Choir stalls") {
		t.Fatalf("next: index %d changes %d", h.index.Peek(), h.changes)
	}
	tt.Key(0, ui.KeyRight)
	if h.index.Peek() != 2 {
		t.Fatalf("Right: %d", h.index.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEscape)
	if h.open.Peek() || h.index.Peek() != 1 || h.closes != 1 {
		t.Fatalf("Escape: open %v index %d closes %d", h.open.Peek(), h.index.Peek(), h.closes)
	}
	h.open.Set(true)
	tt.Frame()
	_ = tt.Click("Close")
	if h.open.Peek() || h.closes != 2 {
		t.Fatalf("close button: open %v closes %d", h.open.Peek(), h.closes)
	}
}

func TestImageViewerFollows(t *testing.T) {
	h := newViewerHarness()
	tt := showLight(t, 640, 480, h.view)
	tt.Key(0, ui.KeyEqual)
	h.index.Set(2)
	tt.Frame()
	if h.changes != 0 || !tt.HasText("Crypt door") || !tt.HasText("100%") {
		t.Fatalf("outside index: changes %d texts %q", h.changes, tt.Texts())
	}
	h.open.Set(false)
	tt.Frame()
	if h.closes != 0 || tt.HasText("Crypt door") {
		t.Fatalf("outside close: closes %d texts %q", h.closes, tt.Texts())
	}
}

func TestImageViewerKeysAtTheLastImage(t *testing.T) {
	h := newViewerHarness()
	h.index.Set(1)
	tt := showLight(t, 640, 480, h.view)
	_ = tt.Click("Next image") // which turns the button off
	tt.Key(0, ui.KeyLeft)
	if h.index.Peek() != 1 {
		t.Fatalf("Left after the last image: index %d", h.index.Peek())
	}
}

func TestImageViewerPointer(t *testing.T) {
	h := newViewerHarness()
	tt := showLight(t, 640, 480, h.view)
	r, _ := tt.Find("Rose window")
	mid := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Scroll(mid, 0, -40)
	if !tt.HasText("125%") {
		t.Fatalf("wheel up: %q", tt.Texts())
	}
	tt.Drag(mid, ui.Point{X: mid.X + 50, Y: mid.Y})
	if p := centerPixel(tt); p.R < 150 || p.B > 100 {
		t.Fatalf("dragged right shows %v, want red", p)
	}
	tt.Scroll(mid, 0, 40)
	if !tt.HasText("100%") {
		t.Fatalf("wheel down: %q", tt.Texts())
	}
}

func TestImageViewerZoomAndPan(t *testing.T) {
	h := newViewerHarness()
	tt := showLight(t, 640, 480, h.view)
	tt.Key(0, ui.KeyEqual)
	if !tt.HasText("125%") {
		t.Fatalf("+ did not zoom: %q", tt.Texts())
	}
	_ = tt.Click("Zoom in")
	_ = tt.Click("Zoom in")
	if !tt.HasText("195%") {
		t.Fatalf("zoom in: %q", tt.Texts())
	}
	for range 10 {
		tt.Key(ui.Shift, ui.KeyLeft) // the picture moves right: its left half shows
	}
	if p := centerPixel(tt); p.R < 150 || p.B > 100 {
		t.Fatalf("pan right shows %v, want red", p)
	}
	for range 20 {
		tt.Key(ui.Shift, ui.KeyRight)
	}
	if p := centerPixel(tt); p.B < 150 || p.R > 100 {
		t.Fatalf("pan left shows %v, want blue", p)
	}
	tt.Key(0, ui.Key0)
	if !tt.HasText("100%") {
		t.Fatalf("0 did not fit: %q", tt.Texts())
	}
	for range 20 {
		tt.Key(0, ui.KeyMinus)
	}
	if !tt.HasText("25%") {
		t.Fatalf("zoom floor: %q", tt.Texts())
	}
}

func TestImageViewerClosedAndBad(t *testing.T) {
	h := newViewerHarness()
	h.open.Set(false)
	tt := showLight(t, 300, 200, h.view)
	if len(tt.Texts()) != 0 {
		t.Fatalf("closed viewer shows %q", tt.Texts())
	}
	bad := newViewerHarness()
	bad.index.Set(9)
	panics(t, "mujica: ImageViewer index out of range", func() { showLight(t, 300, 200, bad.view) })
}

// viewerArt is a wine diamond on old gold, for the snapshot.
func viewerArt() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 240, 160))
	for y := range 160 {
		for x := range 240 {
			c := color.RGBA{173, 145, 100, 255}
			if viewerAbs(x-120)*2/3+viewerAbs(y-80) < 60 {
				c = color.RGBA{125, 32, 52, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func viewerAbs(v int) int { return max(v, -v) }

func TestImageViewerSnapshot(t *testing.T) {
	pic := viewerArt()
	snapshot(t, "image_viewer", 560, 360, func() {
		ImageViewer(ui.NewSignal(true), ui.NewSignal(0), []ViewerImage{{"rose", pic, "Rose window"}, {"choir", pic, "Choir stalls"}}, ImageViewerOptions{})
	})
}
