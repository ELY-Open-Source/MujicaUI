package chat

import (
	"errors"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// imageGridPicture is a plain colored picture standing in for a photo.
func imageGridPicture(color string) ui.ImageSource {
	return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="150"><rect width="200" height="150" fill="%s"/></svg>`, color)))
}

func imageGridSet(n int) []GridImage {
	colors := []string{"#7D2034", "#AD9164", "#355E80", "#326247", "#805714", "#6A5B55", "#9C3C53", "#D2C3AF", "#211C1D"}
	out := make([]GridImage, n)
	for i := range out {
		out[i] = GridImage{ID: fmt.Sprintf("p%d", i), Source: imageGridPicture(colors[i]), Alt: fmt.Sprintf("Photo %d", i+1)}
	}
	return out
}

func TestImageGridLayoutsByCount(t *testing.T) {
	ran := 0
	for n, cols := range map[int]int{1: 1, 2: 2, 3: 3, 4: 2, 5: 3, 9: 3} {
		ran++
		tt := open(t, 900, 900, func() { ImageGrid(imageGridSet(n), ImageGridOptions{}) })
		tt.Frame()
		xs := map[float32]bool{}
		for i := range n {
			r, ok := tt.Find(fmt.Sprintf("Photo %d", i+1))
			if !ok {
				t.Fatalf("%d images: Photo %d missing", n, i+1)
			}
			xs[r.X] = true
		}
		if len(xs) != cols {
			t.Errorf("%d images in %d columns, want %d", n, len(xs), cols)
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestImageGridOpensViewerAndRetries(t *testing.T) {
	imgs := imageGridSet(3)
	imgs[1] = GridImage{ID: "lost", Alt: "Lost", Err: errors.New("404")}
	retried := ""
	tt := open(t, 800, 600, func() { ImageGrid(imgs, ImageGridOptions{OnRetry: func(id string) { retried = id }}) })
	if err := tt.Click("Photo 3"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Image 2 of 2") {
		t.Fatalf("viewer not at the third picture (second viewable): %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if retried != "lost" {
		t.Fatalf("retried %q, want lost", retried)
	}
}

func TestImageGridCountLimits(t *testing.T) {
	for _, n := range []int{0, 10} {
		mustPanic(t, "mujica: ImageGrid shows 1 to 9 images", func() {
			render(func() { ImageGrid(make([]GridImage, n), ImageGridOptions{}) })
		})
	}
}

func TestImageGridSnapshot(t *testing.T) {
	imgs := imageGridSet(5)
	imgs[3] = GridImage{ID: "load", Alt: "Loading", Loading: true}
	imgs[4] = GridImage{ID: "lost", Alt: "Lost", Err: errors.New("404")}
	snapshot(t, "image_grid", 420, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ImageGrid(imgs, ImageGridOptions{}) })
	})
}
