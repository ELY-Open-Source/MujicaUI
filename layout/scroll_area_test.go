package layout

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func scrollAreaView(st *ui.ScrollState, opts ScrollAreaOptions, rows int) func() {
	return func() {
		ScrollArea(st, opts, func() {
			for i := range rows {
				ui.Text(fmt.Sprintf("Row %d", i)).Style(s.Height(20), s.Width(s.Length(100+40*i)), s.NoShrink(true))
			}
		}).Style(s.Size(200, 100))
	}
}

func TestScrollAreaScrollToEnd(t *testing.T) {
	st := ui.NewScrollState()
	tt := open(t, 300, 300, scrollAreaView(st, ScrollAreaOptions{}, 20))
	if st.MaxY() != 300 {
		t.Fatalf("MaxY %v, want 300", st.MaxY())
	}
	st.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	if st.Y() != 300 {
		t.Fatalf("Y %v after scrolling to the end, want 300", st.Y())
	}
	st.ScrollTo(0, 40)
	tt.Frame()
	if r, _ := tt.Find("Row 2"); r.Y != 0 {
		t.Fatalf("Row 2 at %v after scrolling to 40, want 0", r.Y)
	}
}

func TestScrollAreaWheelAndKeys(t *testing.T) {
	st := ui.NewScrollState()
	tt := open(t, 300, 300, scrollAreaView(st, ScrollAreaOptions{Label: "Log"}, 20))
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Scroll(ui.Point{X: 50, Y: 50}, 0, 60)
	if st.Y() != 60 {
		t.Fatalf("wheel moved to %v, want 60", st.Y())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Log") {
		t.Fatal("overflowing area did not take the focus")
	}
	for _, c := range []struct {
		name string
		key  ui.Key
		want float32
	}{{"Down", ui.KeyDown, 100}, {"End", ui.KeyEnd, 300}, {"Home", ui.KeyHome, 0}} {
		tt.Key(0, c.key)
		if st.Y() != c.want {
			t.Fatalf("%s moved to %v, want %v", c.name, st.Y(), c.want)
		}
	}
}

func TestScrollAreaNoOverflowSkipsFocus(t *testing.T) {
	tt := open(t, 300, 300, scrollAreaView(nil, ScrollAreaOptions{Label: "Log"}, 2))
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Log") {
		t.Fatal("area without overflow took the focus")
	}
}

// TestScrollAreaFocusFollowsOverflow lets Tab reach the area only while there is something to scroll.
func TestScrollAreaFocusFollowsOverflow(t *testing.T) {
	long := ui.NewSignal(false)
	tt := open(t, 300, 300, func() {
		ui.Column().Children(func() {
			ScrollArea(nil, ScrollAreaOptions{Label: "Log"}, func() {
				ui.Box().Style(s.NoShrink(true), s.Height(func() float32 {
					if long.Get() {
						return 400
					}
					return 20
				}))
			}).Style(s.Size(200, 100))
			ui.Button("After")
		})
	})
	for _, on := range []bool{true, false} {
		long.Set(on)
		tt.Frame()
		tt.Frame()
		must(t, tt.Focus("After"))
		tt.Key(ui.Shift, ui.KeyTab)
		if got := tt.Focused("Log"); got != on {
			t.Fatalf("overflow %v: area focused %v", on, got)
		}
	}
}

func TestScrollAreaHorizontal(t *testing.T) {
	st := ui.NewScrollState()
	tt := open(t, 300, 300, func() {
		ScrollArea(st, ScrollAreaOptions{Direction: ScrollHorizontal}, func() {
			ui.Box().Style(s.Size(500, 50), s.NoShrink(true))
		}).Style(s.Size(200, 60))
	})
	tt.Scroll(ui.Point{X: 50, Y: 30}, 120, 0)
	if st.X() != 120 || st.Y() != 0 || st.MaxX() != 300 {
		t.Fatalf("offset %v,%v max %v, want 120,0 max 300", st.X(), st.Y(), st.MaxX())
	}
}

// TestScrollAreaHorizontalCenters keeps the children of a row at their own height, in the middle.
func TestScrollAreaHorizontalCenters(t *testing.T) {
	var child ui.Element
	open(t, 300, 300, func() {
		ScrollArea(nil, ScrollAreaOptions{Direction: ScrollHorizontal}, func() { child = block(40, 20) }).Style(s.Size(200, 60))
	})
	if r := child.Bounds(); r.X != 0 || r.Y != 20 || r.H != 20 {
		t.Fatalf("child at %+v, want y 20 and height 20", r)
	}
}

func TestScrollAreaKeepsPlaceWithoutState(t *testing.T) {
	tt := open(t, 300, 300, scrollAreaView(nil, ScrollAreaOptions{Direction: ScrollBoth}, 20))
	tt.Scroll(ui.Point{X: 50, Y: 50}, 0, 80)
	tt.Frame()
	tt.Frame()
	if r, _ := tt.Find("Row 4"); r.Y != 0 {
		t.Fatalf("Row 4 at %v after frames, want 0", r.Y)
	}
}

func TestScrollAreaRejects(t *testing.T) {
	refuses(t, "mujica: invalid ScrollDirection", scrollAreaView(nil, ScrollAreaOptions{Direction: 7}, 1))
	refuses(t, "mujica: ScrollArea needs children", func() { ScrollArea(nil, ScrollAreaOptions{}, nil) })
}

func TestScrollAreaSnapshot(t *testing.T) {
	snapshot(t, "scroll_area", 300, 160, func() {
		k := core.Tokens()
		st := ui.NewScrollState()
		st.ScrollTo(0, 30)
		ui.Column().Style(s.Padding(16)).Children(func() {
			ScrollArea(st, ScrollAreaOptions{}, func() {
				for i := range 12 {
					ui.Text(fmt.Sprintf("Verse %d", i+1)).Style(s.Padding(4, 12))
				}
			}).Style(s.Height(128), s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4))
		})
	})
}

func TestScrollAreaFocusRingKeepsGap(t *testing.T) {
	focus, bg := theme.Light().Focus, theme.Light().Background
	tt := open(t, 200, 200, func() {
		ScrollArea(nil, ScrollAreaOptions{Label: "Log"}, func() { ui.Box().Style(s.Height(400), s.NoShrink(true)) }).Style(s.Size(100, 100))
	})
	tt.Key(0, ui.KeyTab)
	img := tt.Image()
	// The edge's first 2 DIPs are the gap; the ring follows inside it.
	if got := img.RGBAAt(50, 1); got != (color.RGBA{bg.R, bg.G, bg.B, 255}) {
		t.Fatalf("gap pixel %v, want background %v", got, bg)
	}
	if got := img.RGBAAt(50, 3); got != (color.RGBA{focus.R, focus.G, focus.B, 255}) {
		t.Fatalf("ring pixel %v, want focus %v", got, focus)
	}
}
