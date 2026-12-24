package media

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func compareTester(t *testing.T, split *ui.Signal[float64], disabled bool, n *int) *ui.Tester {
	before, after := mediaTestBitmap(160, 90), mediaTestBitmap(160, 90)
	return snaptest.Open(t, 400, 300, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(320)).Disabled(disabled).Children(func() {
			ImageCompare(before, after, split, ImageCompareOptions{}).OnChange(func() { *n++ })
		})
	})
}

func TestImageCompareKeysAndDrag(t *testing.T) {
	split, n := ui.NewSignal(0.5), 0
	tt := compareTester(t, split, false, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if split.Peek() != 0.51 {
		t.Fatalf("Right: %v", split.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if split.Peek() != 0 {
		t.Fatalf("Home: %v", split.Peek())
	}
	r, ok := tt.Find("Before / After")
	if !ok {
		t.Fatal("not named")
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W*0.75, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W*0.75, Y: r.Y + r.H/2})
	if split.Peek() < 0.7 || split.Peek() > 0.8 {
		t.Fatalf("drag: %v", split.Peek())
	}
	if n < 3 {
		t.Fatalf("changes %d", n)
	}
	changes, before := n, snaptest.Encode(t, tt.Image())
	split.Set(0.2)
	tt.Frame()
	if n != changes || bytes.Equal(before, snaptest.Encode(t, tt.Image())) {
		t.Fatalf("the app's split: changes %d, or not drawn", n)
	}
}

func TestImageCompareDisabled(t *testing.T) {
	split, n := ui.NewSignal(0.5), 0
	tt := compareTester(t, split, true, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	r, _ := tt.Find("Before / After")
	tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + 10})
	if split.Peek() != 0.5 || n != 0 {
		t.Fatalf("disabled moved to %v", split.Peek())
	}
	bad := ui.NewSignal(2.0)
	mediaPanics(t, "split over 1", func() {
		ImageCompare(mediaTestBitmap(4, 4), mediaTestBitmap(4, 4), bad, ImageCompareOptions{})
	})
}

func TestImageCompareSnapshot(t *testing.T) {
	split := ui.NewSignal(0.4)
	before := mediaTestBitmap(160, 90)
	after := ui.NewBitmap(mediaTestImage(90, 160))
	snapshot(t, "image_compare", 360, 220, func() {
		ui.Column().Style(s.Padding(20), s.Width(320)).Children(func() {
			ImageCompare(before, after, split, ImageCompareOptions{})
		})
	})
}
