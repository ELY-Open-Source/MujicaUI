package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollToBottomButtonShowsWhenAway(t *testing.T) {
	away, unread, clicks := ui.NewSignal(false), ui.NewSignal(0), 0
	tt := open(t, 300, 200, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ScrollToBottomButton(away.Get, unread.Get, func() { clicks++ })
		})
	})
	if _, ok := tt.Find("Scroll to latest"); ok {
		t.Fatal("shown while at the bottom")
	}
	away.Set(true)
	unread.Set(4)
	tt.Frame()
	if !tt.HasText("4") {
		t.Fatalf("unread count missing: %q", tt.Texts())
	}
	_ = tt.Click("Scroll to latest, 4 new")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatalf("clicks %d", clicks)
	}
}

func TestScrollToBottomButtonNegativeUnread(t *testing.T) {
	mustPanic(t, "mujica: ScrollToBottomButton unread must not be negative", func() {
		render(func() {
			ScrollToBottomButton(func() bool { return true }, func() int { return -1 }, func() {})
		})
	})
}

func TestScrollToBottomButtonSnapshot(t *testing.T) {
	snapshot(t, "scroll_to_bottom_button", 240, 80, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ScrollToBottomButton(func() bool { return true }, func() int { return 12 }, func() {})
		})
	})
}
