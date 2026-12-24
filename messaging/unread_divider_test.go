package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUnreadDivider(t *testing.T) {
	count := ui.NewSignal(12)
	tt := mediaOpen(t, 400, 120, func() {
		ui.Column().Children(func() {
			UnreadDivider(count.Get)
			UnreadDivider(func() int { return 0 })
		})
	})
	if !tt.HasText("12 new messages") || !tt.HasText("New") {
		t.Fatalf("texts %v", tt.Texts())
	}
	count.Set(5)
	tt.Frame()
	if !tt.HasText("5 new messages") || tt.HasText("12 new messages") {
		t.Fatalf("count does not follow: %v", tt.Texts())
	}
	mediaPanics(t, "mujica: UnreadDivider count must not be negative", func() { UnreadDivider(func() int { return -1 }) })
	mediaPanics(t, "mujica: UnreadDivider requires non-nil count", func() { UnreadDivider(nil) })
}

func TestUnreadDividerSnapshot(t *testing.T) {
	snapshot(t, "unread_divider", 420, 70, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { UnreadDivider(func() int { return 3 }) })
	})
}
