package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestShimmerTextSweepsAndStops(t *testing.T) {
	active := ui.NewSignal(true)
	text := ui.NewSignal("Thinking")
	tt := motionFrames(t, func() {
		ShimmerText(text, ShimmerTextOptions{Active: active.Get})
	}, 200, 60)
	if _, ok := tt.Find("Thinking"); !ok {
		t.Fatal("text not named")
	}
	a := encode(t, tt.Image())
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) || !motionBusy(tt) {
		t.Fatal("no sweep")
	}
	active.Set(false)
	tt.Frame()
	tt.Frame()
	if motionBusy(tt) || !tt.HasText("Thinking") {
		t.Fatal("inactive text still sweeps")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	active.Set(true)
	tt.Frame()
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("sweeps under reduced motion")
	}
	text.Set("Planning")
	tt.Frame()
	if !tt.HasText("Planning") {
		t.Fatalf("app's set not shown: %q", tt.Texts())
	}
	mustPanic(t, "empty text", func() { ShimmerText("", ShimmerTextOptions{}) })
}

func TestShimmerTextSnapshot(t *testing.T) {
	snapshot(t, "shimmer_text", 300, 80, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ShimmerText("Thinking…", ShimmerTextOptions{Active: func() bool { return true }})
			ShimmerText("思考中…", ShimmerTextOptions{})
		})
	})
}

func TestShimmerTextConstrainedWidth(t *testing.T) {
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			ShimmerText("Thinking about the complete program and planning the next steps",
				ShimmerTextOptions{Active: ui.NewSignal(true).Get}).Style(s.Width(80))
		})
	}, 500, 100)
	background := ui.LightTheme().Resolve(theme.Light().Background)
	for _, reduce := range []bool{false, true} {
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduce, TextScale: 1})
		tt.Frame()
		img := tt.Image()
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 92; x < img.Bounds().Dx(); x++ {
				pixel := img.RGBAAt(x, y)
				if pixel.R != background.R || pixel.G != background.G || pixel.B != background.B {
					t.Fatalf("text escaped 80 DIP width at %d,%d", x, y)
				}
			}
		}
	}
}
