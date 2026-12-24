package media

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func stripFrames(n int) []StripFrame {
	f := make([]StripFrame, n)
	for i := range f {
		f[i].ID, f[i].At = fmt.Sprint(i), time.Duration(i)*time.Second
	}
	return f
}

func stripTester(t *testing.T, cur *ui.Signal[int], frames []StripFrame, disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 600, 160, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(520)).Disabled(disabled).Children(func() {
			VideoThumbnailStrip(cur, frames, VideoThumbnailStripOptions{}).OnChange(func() { *n++ })
		})
	})
}

// stripBuilt counts the time labels the strip built.
func stripBuilt(tt *ui.Tester) int {
	k := 0
	for _, s := range tt.Texts() {
		if strings.Contains(s, ":") && !strings.Contains(s, " ") {
			k++
		}
	}
	return k
}

func TestVideoThumbnailStripKeysAndClick(t *testing.T) {
	cur, n := ui.NewSignal(0), 0
	tt := stripTester(t, cur, stripFrames(40), false, &n)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Frames") {
		t.Fatal("Tab did not reach the frames")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if cur.Peek() != 2 {
		t.Fatalf("Right twice: %d", cur.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if cur.Peek() != 39 || !tt.HasText("0:39") {
		t.Fatalf("End: %d, %v", cur.Peek(), tt.Texts())
	}
	r, _ := tt.Find("0:37")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y - 10})
	if cur.Peek() != 37 || n != 4 {
		t.Fatalf("click: %d, changes %d", cur.Peek(), n)
	}
	cur.Set(5)
	tt.Frame()
	if !tt.HasText("0:05") || n != 4 {
		t.Fatalf("the app's frame: changes %d, texts %v", n, tt.Texts())
	}
}

func TestVideoThumbnailStripBuildsOnlyVisible(t *testing.T) {
	cur, n := ui.NewSignal(50000), 0
	tt := stripTester(t, cur, stripFrames(100000), false, &n)
	tt.Frame()
	if b := stripBuilt(tt); b < 3 || b > 10 {
		t.Fatalf("built %d frames of 100000", b)
	}
	if !tt.HasText(core.MediaClock(50000 * time.Second)) {
		t.Fatal("current frame not built")
	}
}

func TestVideoThumbnailStripDisabledAndBad(t *testing.T) {
	cur, n := ui.NewSignal(3), 0
	tt := stripTester(t, cur, stripFrames(10), true, &n)
	_ = tt.Click("Next frame")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if cur.Peek() != 3 || n != 0 {
		t.Fatal("disabled strip moved")
	}
	bad := ui.NewSignal(5)
	mediaPanics(t, "out of range", func() {
		VideoThumbnailStrip(bad, stripFrames(3), VideoThumbnailStripOptions{})
	})
}

func TestVideoThumbnailStripSnapshot(t *testing.T) {
	frames := stripFrames(12)
	for i := range frames {
		frames[i].Image = mediaTestBitmap(64, 36)
	}
	cur := ui.NewSignal(2)
	snapshot(t, "video_thumbnail_strip", 560, 110, func() {
		ui.Column().Style(s.Padding(20), s.Width(520)).Children(func() {
			VideoThumbnailStrip(cur, frames, VideoThumbnailStripOptions{})
		})
	})
}
