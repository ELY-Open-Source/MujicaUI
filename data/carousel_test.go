package data

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type carouselHarness struct {
	index   *ui.Signal[int]
	slides  *ui.Signal[[]int]
	opts    CarouselOptions
	changes int
}

func newCarousel(opts CarouselOptions) *carouselHarness {
	return &carouselHarness{index: ui.NewSignal(0), slides: ui.NewSignalFunc([]int{1, 2, 3, 4}, nil), opts: opts}
}

func (h *carouselHarness) view() {
	ui.Column().Style(s.Padding(10), s.Size(400, 260)).Children(func() {
		Carousel(h.index, h.slides, func(n int) int { return n }, h.opts, func(n int) {
			ui.Text(fmt.Sprintf("Window %d", n)).Style(s.Padding(20))
		}).Style(s.Grow(1)).OnChange(func() { h.changes++ })
	})
}

func TestCarouselButtonsAndDots(t *testing.T) {
	h := newCarousel(CarouselOptions{})
	tt := show(t, 420, 280, h.view)
	_ = tt.Click("Previous slide")
	if h.index.Peek() != 0 || h.changes != 0 {
		t.Fatal("previous moved past the first slide")
	}
	_ = tt.Click("Next slide")
	if h.index.Peek() != 1 || !tt.HasText("Window 2") || h.changes != 1 {
		t.Fatalf("next: %d changes %d %q", h.index.Peek(), h.changes, tt.Texts())
	}
	_ = tt.Click("Slide 4 of 4")
	if h.index.Peek() != 3 || h.changes != 2 {
		t.Fatalf("dot: %d changes %d", h.index.Peek(), h.changes)
	}
	_ = tt.Click("Next slide")
	if h.index.Peek() != 3 {
		t.Fatal("next moved past the last slide without Loop")
	}
	loop := newCarousel(CarouselOptions{Loop: true})
	loop.index.Set(3)
	tt = show(t, 420, 280, loop.view)
	_ = tt.Click("Next slide")
	if loop.index.Peek() != 0 {
		t.Fatalf("loop: %d", loop.index.Peek())
	}
}

func TestCarouselFollows(t *testing.T) {
	h := newCarousel(CarouselOptions{})
	tt := show(t, 420, 280, h.view)
	h.index.Set(2)
	tt.Frame()
	if !tt.HasText("Window 3") || h.changes != 0 {
		t.Fatalf("outside index: %q changes %d", tt.Texts(), h.changes)
	}
	h.slides.Set([]int{1, 2})
	tt.Frame()
	if h.index.Peek() != 1 || !tt.HasText("Window 2") || h.changes != 0 {
		t.Fatalf("index %d not clamped: %q changes %d", h.index.Peek(), tt.Texts(), h.changes)
	}
}

func TestCarouselKeyboard(t *testing.T) {
	h := newCarousel(CarouselOptions{})
	tt := show(t, 420, 280, h.view)
	tt.Key(0, ui.KeyTab) // previous is disabled: focus lands on next
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if h.index.Peek() != 2 {
		t.Fatalf("Right×2: %d", h.index.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnd)
	if h.index.Peek() != 3 {
		t.Fatalf("End: %d", h.index.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	if h.index.Peek() != 0 {
		t.Fatalf("Home, Left: %d", h.index.Peek())
	}
	if got := tt.Announcements(); len(got) == 0 || got[len(got)-1] != "Slide 1 of 4" {
		t.Fatalf("announcements %q", got)
	}
}

func TestCarouselNoAutoplayByDefault(t *testing.T) {
	h := newCarousel(CarouselOptions{Interval: 10 * time.Millisecond})
	tt := show(t, 420, 280, h.view)
	tt.Advance(30 * time.Millisecond)
	if h.index.Peek() != 0 || tt.HasText("Pause autoplay") {
		t.Fatalf("advanced without Autoplay: %d", h.index.Peek())
	}
}

func TestCarouselAutoplayPause(t *testing.T) {
	h := newCarousel(CarouselOptions{Autoplay: true, Interval: 100 * time.Millisecond})
	tt := show(t, 420, 280, h.view)
	tt.Advance(100 * time.Millisecond)
	if h.index.Peek() != 1 || h.changes != 1 {
		t.Fatalf("autoplay did not advance: %d changes %d", h.index.Peek(), h.changes)
	}
	_ = tt.Click("Pause autoplay")
	tt.MoveTo(ui.Point{X: 1, Y: 1}) // away from the carousel
	tt.SetFocused(false)
	tt.SetFocused(true)
	at := h.index.Peek()
	tt.Advance(250 * time.Millisecond)
	if h.index.Peek() != at || !tt.HasText("") {
		t.Fatalf("paused carousel advanced: %d -> %d", at, h.index.Peek())
	}
	if _, ok := tt.Find("Resume autoplay"); !ok {
		t.Fatal("no resume button")
	}
	r, _ := tt.Find("Window " + fmt.Sprint(at+1))
	_ = tt.Click("Resume autoplay")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + 2}) // hover pauses too
	tt.Advance(250 * time.Millisecond)
	if h.index.Peek() != at {
		t.Fatalf("hovered carousel advanced: %d -> %d", at, h.index.Peek())
	}
}

func TestCarouselSnapshot(t *testing.T) {
	snapshot(t, "carousel", 440, 240, func() {
		ui.Column().Style(s.Padding(16), s.Size(440, 240)).Children(func() {
			Carousel(ui.NewSignal(1), []int{1, 2, 3, 4}, func(n int) int { return n }, CarouselOptions{Autoplay: true, Label: "Windows"}, func(n int) {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(fmt.Sprintf("Rose window %d", n)).Style(s.FontSize(core.FontSize(18)))
				})
			}).Style(s.Grow(1))
		})
	})
}

func TestCarouselEmptyAutoplayKeys(t *testing.T) {
	h := newCarousel(CarouselOptions{Autoplay: true})
	h.slides.Set(nil)
	tt := show(t, 320, 240, h.view)
	for range 4 {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyLeft)
	}
	if h.index.Peek() != 0 {
		t.Fatalf("index %d", h.index.Peek())
	}
}

func TestCarouselDotsFollowArrows(t *testing.T) {
	h := newCarousel(CarouselOptions{})
	tt := show(t, 420, 280, h.view)
	tabTo(t, tt, "Slide 1 of 4")
	tt.Key(0, ui.KeyRight)
	if h.index.Peek() != 1 || !tt.Focused("Slide 2 of 4") {
		t.Fatalf("Right: index %d, focus on dot 2 %v", h.index.Peek(), tt.Focused("Slide 2 of 4"))
	}
	tt.Key(0, ui.KeyEnter)
	if h.index.Peek() != 1 {
		t.Fatalf("Enter on the focused dot moved to %d", h.index.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if h.index.Peek() != 3 || !tt.Focused("Slide 4 of 4") {
		t.Fatalf("End: index %d", h.index.Peek())
	}
}
