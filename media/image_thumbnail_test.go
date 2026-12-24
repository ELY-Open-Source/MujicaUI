package media

import (
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func failure() error { return errors.New("404") }

func TestImageThumbnailClickAndKeys(t *testing.T) {
	n := 0
	bmp := mediaTestBitmap(120, 80)
	tt := snaptest.Open(t, 300, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Row().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Aspect: 4.0 / 3, OnClick: func() { n++ }})
		})
	})
	r, ok := tt.Find("Hall")
	if !ok || r.W != 96 || r.H != 72 {
		t.Fatalf("bounds %v", r)
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if n != 3 {
		t.Fatalf("activations %d", n)
	}
}

func TestImageThumbnailStatesKeepSize(t *testing.T) {
	var got []ui.Rect
	yes := func() bool { return true }
	for _, o := range []ImageThumbnailOptions{{}, {Loading: yes}, {Err: failure}, {Selected: yes}} {
		o.Alt, o.Width = "Hall", 120
		var el ui.Element
		tt := ui.NewTester(func() {
			core.Use(nil, func() {
				ui.Row().Style(s.Align(s.Start)).Children(func() { el = ImageThumbnail(mediaTestBitmap(40, 40), o) })
			})
		}, 300, 200)
		tt.Frame()
		got = append(got, el.Bounds())
	}
	for _, r := range got {
		if r != got[0] || r.W != 120 || r.H != 120 {
			t.Fatalf("sizes %v", got)
		}
	}
}

func TestImageThumbnailDisabledAndBad(t *testing.T) {
	n := 0
	tt := snaptest.Open(t, 300, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ImageThumbnail(nil, ImageThumbnailOptions{Alt: "Hall", OnClick: func() { n++ }}).Disabled(true)
	})
	_ = tt.Click("Hall")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if n != 0 {
		t.Fatal("disabled thumbnail activated")
	}
	mediaPanics(t, "no alt", func() { ImageThumbnail(nil, ImageThumbnailOptions{}) })
}

func TestImageThumbnailSnapshot(t *testing.T) {
	bmp := mediaTestBitmap(160, 90)
	yes := func() bool { return true }
	snapshot(t, "image_thumbnail", 520, 120, func() {
		ui.Row().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Width: 80})
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Width: 80, Selected: yes})
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Width: 80, Loading: yes})
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Width: 80, Err: failure})
			ImageThumbnail(bmp, ImageThumbnailOptions{Alt: "Hall", Width: 80}).Disabled(true)
		})
	})
}
