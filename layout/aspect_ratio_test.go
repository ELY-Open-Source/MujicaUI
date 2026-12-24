package layout

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// cover fills the frame around it.
func cover() ui.Element {
	return ui.Box().Style(s.Position(s.Absolute), s.Insets(0))
}

// aspectRatioBounds returns the frame (via a filling child) and a fixed 40x20 child.
func aspectRatioBounds(t *testing.T, ratio, w, h float32) (box, child ui.Rect) {
	t.Helper()
	var be, ce ui.Element
	open(t, 600, 600, func() {
		ui.Column().Style(s.Size(s.Length(w), s.Length(h))).Children(func() {
			AspectRatio(AspectRatioOptions{Ratio: ratio}, func() { be, ce = cover(), block(40, 20) })
		})
	})
	return be.Bounds(), ce.Bounds()
}

func TestAspectRatioWidthBound(t *testing.T) {
	box, _ := aspectRatioBounds(t, 16.0/9, 320, 400)
	if box.W != 320 || box.H != 180 {
		t.Fatalf("box %vx%v, want 320x180", box.W, box.H)
	}
	if box.Y != 110 {
		t.Fatalf("box at y %v, want the middle, 110", box.Y)
	}
}

func TestAspectRatioHeightBound(t *testing.T) {
	box, _ := aspectRatioBounds(t, 2, 400, 100)
	if box.W != 200 || box.H != 100 {
		t.Fatalf("box %vx%v, want 200x100", box.W, box.H)
	}
	if box.X != 100 {
		t.Fatalf("box at x %v, want the middle, 100", box.X)
	}
}

func TestAspectRatioDefaultSquareAndUnstretchedChild(t *testing.T) {
	box, child := aspectRatioBounds(t, 0, 200, 400)
	if box.W != 200 || box.H != 200 {
		t.Fatalf("box %vx%v, want 200x200", box.W, box.H)
	}
	if child.W != 40 || child.H != 20 {
		t.Fatalf("child stretched to %vx%v", child.W, child.H)
	}
	if child.X != box.X+80 || child.Y != box.Y+90 {
		t.Fatalf("child at %v,%v not centered in %+v", child.X, child.Y, box)
	}
}

// TestAspectRatioInAGrowingColumn has no height to bound the frame: only the width does.
func TestAspectRatioInAGrowingColumn(t *testing.T) {
	var box, next ui.Element
	open(t, 400, 600, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			AspectRatio(AspectRatioOptions{Ratio: 2}, func() { box = cover() })
			next = block(10, 10)
		})
	})
	if r := box.Bounds(); r.W != 300 || r.H != 150 {
		t.Fatalf("box %vx%v, want 300x150", r.W, r.H)
	}
	if y := next.Bounds().Y; y != 150 {
		t.Fatalf("what follows is at %v, want 150", y)
	}
}

func TestAspectRatioFollowsWindowResize(t *testing.T) {
	var e ui.Element
	tt := open(t, 400, 100, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			AspectRatio(AspectRatioOptions{Ratio: 2}, func() { e = cover() })
		})
	})
	for _, c := range [][4]float32{{400, 100, 200, 100}, {400, 400, 400, 200}, {300, 400, 300, 150}} {
		tt.Resize(c[0], c[1])
		if box := e.Bounds(); box.W != c[2] || box.H != c[3] {
			t.Fatalf("window %vx%v: %vx%v, want %vx%v", c[0], c[1], box.W, box.H, c[2], c[3])
		}
	}
}

func TestAspectRatioRejects(t *testing.T) {
	for _, bad := range []float32{-1, float32(math.NaN())} {
		refuses(t, "mujica: AspectRatio Ratio must be positive", func() { AspectRatio(AspectRatioOptions{Ratio: bad}, func() {}) })
	}
	refuses(t, "mujica: AspectRatio needs a child", func() { AspectRatio(AspectRatioOptions{}, nil) })
}

func TestAspectRatioSnapshot(t *testing.T) {
	snapshot(t, "aspect_ratio", 420, 160, func() {
		k := core.Tokens()
		ui.Row().Style(s.Padding(16), s.Gap(16), s.Height(160), s.Align(s.Stretch)).Children(func() {
			for _, r := range []float32{1, 16.0 / 9, 3.0 / 4} {
				ui.Box().Style(s.Width(120)).Children(func() {
					AspectRatio(AspectRatioOptions{Ratio: r}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
							s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4)).Children(func() {
							ui.Text(aspectRatioLabel(r)).Style(s.TextColor(k.TextMuted))
						})
					})
				})
			}
		})
	})
}

func aspectRatioLabel(r float32) string {
	switch r {
	case 1:
		return "1 : 1"
	case 3.0 / 4:
		return "3 : 4"
	}
	return "16 : 9"
}
