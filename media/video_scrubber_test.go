package media

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func minute() time.Duration { return time.Minute }

func scrubberTester(t *testing.T, pos *ui.Signal[time.Duration], opts VideoScrubberOptions, disabled bool, changes *int) *ui.Tester {
	return snaptest.Open(t, 500, 300, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(40)).Disabled(disabled).Children(func() {
			VideoScrubber(pos, opts).OnChange(func() { *changes++ })
		})
	})
}

func TestVideoScrubberKeys(t *testing.T) {
	pos, n := ui.NewSignal(10*time.Second), 0
	tt := scrubberTester(t, pos, VideoScrubberOptions{Duration: minute}, false, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if pos.Peek() != 15*time.Second {
		t.Fatalf("Right: %v", pos.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if pos.Peek() != 5*time.Second {
		t.Fatalf("Left twice: %v", pos.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if pos.Peek() != time.Minute {
		t.Fatalf("End: %v", pos.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if pos.Peek() != 0 || n != 5 {
		t.Fatalf("Home: %v, changes %d", pos.Peek(), n)
	}
	before := snaptest.Encode(t, tt.Image())
	pos.Set(30 * time.Second)
	tt.Frame()
	if n != 5 || bytes.Equal(before, snaptest.Encode(t, tt.Image())) {
		t.Fatalf("the app's position: changes %d, or not drawn", n)
	}
}

func TestVideoScrubberClickAndHover(t *testing.T) {
	pos, n := ui.NewSignal(time.Duration(0)), 0
	var asked time.Duration
	opts := VideoScrubberOptions{Duration: func() time.Duration { return 100 * time.Second }, Preview: func(at time.Duration) { asked = at }}
	tt := scrubberTester(t, pos, opts, false, &n)
	r, ok := tt.Find("Timeline")
	if !ok {
		t.Fatal("no timeline")
	}
	mid := r.X + r.W/2
	tt.MoveTo(ui.Point{X: mid, Y: r.Y + r.H/2})
	if asked < 45*time.Second || asked > 55*time.Second || !tt.HasText(core.MediaClock(asked)) {
		t.Fatalf("hover preview at %v, texts %v", asked, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: mid, Y: r.Y + r.H/2})
	if pos.Peek() < 45*time.Second || pos.Peek() > 55*time.Second || n != 1 {
		t.Fatalf("click seek %v, changes %d", pos.Peek(), n)
	}
}

func TestVideoScrubberDisabled(t *testing.T) {
	pos, n := ui.NewSignal(10*time.Second), 0
	tt := scrubberTester(t, pos, VideoScrubberOptions{Duration: minute}, true, &n)
	r, _ := tt.Find("Timeline")
	tt.ClickAt(ui.Point{X: r.X + r.W - 10, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if pos.Peek() != 10*time.Second || n != 0 {
		t.Fatalf("disabled moved to %v", pos.Peek())
	}
}

func TestVideoScrubberBadOptions(t *testing.T) {
	pos := ui.NewSignal(time.Duration(0))
	mediaPanics(t, "no duration", func() { VideoScrubber(pos, VideoScrubberOptions{}) })
	far := ui.NewSignal(2 * time.Minute)
	mediaPanics(t, "past end", func() { VideoScrubber(far, VideoScrubberOptions{Duration: minute}) })
}

func TestVideoScrubberSnapshot(t *testing.T) {
	pos := ui.NewSignal(40 * time.Second)
	snapshot(t, "video_scrubber", 420, 80, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			VideoScrubber(pos, VideoScrubberOptions{Duration: func() time.Duration { return 2 * time.Minute },
				Buffered: func() []MediaRange { return []MediaRange{{0, 70 * time.Second}, {90 * time.Second, 100 * time.Second}} }})
		})
	})
}
