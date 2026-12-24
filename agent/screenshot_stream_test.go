package agent

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// screenshotFrames makes n solid frames of shifting colors.
func screenshotFrames(n int) []ScreenshotFrame {
	out := make([]ScreenshotFrame, n)
	for i := range out {
		img := image.NewRGBA(image.Rect(0, 0, 160, 90))
		for p := 0; p < len(img.Pix); p += 4 {
			img.Pix[p], img.Pix[p+1], img.Pix[p+2], img.Pix[p+3] = uint8(60+i*40), 90, uint8(160-i*20), 255
		}
		img.Set(10, 10, color.White)
		out[i] = ScreenshotFrame{Image: ui.NewBitmap(img), Caption: fmt.Sprintf("Step %d", i+1), At: time.Duration(i) * time.Second}
	}
	return out
}

func screenshotTester(st *ui.Signal[ScreenshotStreamState], frames *ui.Signal[[]ScreenshotFrame], changes *int, disabled bool) *ui.Tester {
	tt := ui.NewTester(view(func() {
		ScreenshotStream(st, frames, ScreenshotStreamOptions{}).Disabled(disabled).OnChange(func() { *changes++ })
	}), 600, 420)
	tt.Frame()
	return tt
}

func frameSignal(v []ScreenshotFrame) *ui.Signal[[]ScreenshotFrame] { return ui.NewSignalFunc(v, nil) }

func TestScreenshotStreamFollowsPausesAndSteps(t *testing.T) {
	sig := ui.NewSignal(ScreenshotStreamState{})
	st := sig.Peek
	frames := frameSignal(screenshotFrames(3))
	changes := 0
	tt := screenshotTester(sig, frames, &changes, false)
	if st().Index != 2 || !tt.HasText("Frame 3 of 3") || !tt.HasText("Live") {
		t.Fatalf("live: %+v %q", st(), tt.Texts())
	}
	frames.Set(append(slices.Clone(frames.Peek()), screenshotFrames(4)[3]))
	tt.Frame()
	if st().Index != 3 || !tt.HasText("Step 4") {
		t.Fatalf("new frame not followed: %+v", st())
	}
	_ = tt.Click("Previous frame")
	if !st().Paused || st().Index != 2 || changes != 1 || !tt.HasText("Step 3") {
		t.Fatalf("step back: %+v", st())
	}
	frames.Set(append(slices.Clone(frames.Peek()), screenshotFrames(5)[4]))
	tt.Frame()
	if st().Index != 2 {
		t.Fatal("paused viewer moved")
	}
	_ = tt.Click("Go live")
	if st().Paused || st().Index != 4 {
		t.Fatalf("go live: %+v", st())
	}
}

func TestScreenshotStreamKeyboard(t *testing.T) {
	sig := ui.NewSignal(ScreenshotStreamState{})
	st := sig.Peek
	frames := frameSignal(screenshotFrames(3))
	n := 0
	tt := screenshotTester(sig, frames, &n, false)
	tt.Key(0, ui.KeyTab) // the viewport
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft) // stops at the first
	if st().Index != 0 || !st().Paused {
		t.Fatalf("left: %+v", st())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if st().Paused || st().Index != 2 {
		t.Fatalf("space: %+v", st())
	}
}

func TestScreenshotStreamEmptyAndDisabled(t *testing.T) {
	sig := ui.NewSignal(ScreenshotStreamState{})
	st := sig.Peek
	frames := frameSignal(nil)
	n := 0
	tt := screenshotTester(sig, frames, &n, false)
	if !tt.HasText("Waiting for frames") || !tt.HasText("Frame 0 of 0") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	frames.Set(screenshotFrames(3))
	sig.Set(ScreenshotStreamState{})
	tt = screenshotTester(sig, frames, &n, true)
	_ = tt.Click("Previous frame")
	_ = tt.Click("Pause")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if n != 0 || st().Paused || st().Index != 2 {
		t.Fatalf("disabled moved: %+v", st())
	}
}

func TestScreenshotStreamSnapshot(t *testing.T) {
	snapshot(t, "screenshot_stream", 520, 330, func() {
		st := ui.NewSignal(ScreenshotStreamState{Index: 1, Paused: true})
		ui.Column().Style(s.Padding(16)).Children(func() {
			ScreenshotStream(st, frameSignal(screenshotFrames(3)), ScreenshotStreamOptions{Height: 200})
		})
	})
}

func TestScreenshotStreamFollowsState(t *testing.T) {
	sig, n := ui.NewSignal(ScreenshotStreamState{}), 0
	tt := screenshotTester(sig, frameSignal(screenshotFrames(3)), &n, false)
	sig.Set(ScreenshotStreamState{Paused: true})
	tt.Frame()
	if !tt.HasText("Frame 1 of 3") || !tt.HasText("Step 1") || n != 0 {
		t.Fatalf("outside set: %q changes %d", tt.Texts(), n)
	}
}
