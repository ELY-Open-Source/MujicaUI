package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestSkeletonSizes(t *testing.T) {
	var text, circle, rect, fixed ui.Element
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Density: theme.Compact} }, func() {
			ui.Column().Style(s.Width(300), s.Align(s.Start)).Children(func() {
				text = Skeleton(SkeletonOptions{Lines: 3})
				circle = Skeleton(SkeletonOptions{Shape: SkeletonCircle})
				rect = Skeleton(SkeletonOptions{Shape: SkeletonRect})
				fixed = Skeleton(SkeletonOptions{Shape: SkeletonRect, Width: 120, Height: 80})
			})
		})
	}, 400, 400)
	tt.Frame()
	if r := text.Bounds(); r.W != 300 || r.H != 63 {
		t.Errorf("text %v", r)
	}
	if r := circle.Bounds(); r.W != 40 || r.H != 40 {
		t.Errorf("circle %v", r)
	}
	if r := rect.Bounds(); r.W != 300 || r.H != 28 {
		t.Errorf("rect %v", r)
	}
	if r := fixed.Bounds(); r.W != 120 || r.H != 80 {
		t.Errorf("fixed %v", r)
	}
}

func TestSkeletonStaticUnderReducedMotion(t *testing.T) {
	tt := motionFrames(t, func() { Skeleton(SkeletonOptions{Shape: SkeletonRect}) }, 200, 100)
	a := encode(t, tt.Image())
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("skeleton did not pulse")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	a = encode(t, tt.Image())
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("skeleton moved under reduced motion")
	}
}

func TestSkeletonPanicsOnNegativeSize(t *testing.T) {
	mustPanic(t, "negative lines", func() { Skeleton(SkeletonOptions{Lines: -1}) })
}

func TestSkeletonSnapshot(t *testing.T) {
	snapshot(t, "skeleton", 420, 200, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				Skeleton(SkeletonOptions{Shape: SkeletonCircle})
				ui.Column().Style(s.Grow(1)).Children(func() {
					Skeleton(SkeletonOptions{Lines: 2})
				})
			})
			Skeleton(SkeletonOptions{Shape: SkeletonRect, Height: 72})
		})
	})
}
