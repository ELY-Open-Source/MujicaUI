package feedback

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sampleNotifications() []Notification {
	return []Notification{
		{ID: "a", Title: "Build failed", Body: "main · 3 tests failing", Time: "2 min ago", Action: "View log"},
		{ID: "b", Title: "Invite accepted", Body: "Mira joined the workspace", Time: "1 h ago"},
		{ID: "c", Title: "Backup complete", Time: "Yesterday", Read: true},
	}
}

type notificationLog struct {
	Opened, Action, Toggled, Removed string
	MarkedAllRead, ClearedAll        bool
	changes                          int
}

func notificationTester(t *testing.T) (*ui.Tester, *ui.Signal[[]Notification], *notificationLog) {
	t.Helper()
	items := ui.NewSignalFunc(sampleNotifications(), nil)
	last := &notificationLog{}
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(560)).Children(func() {
			NotificationCenter(items, NotificationCenterOptions{
				OnOpen:        func(id string) { last.Opened = id },
				OnAction:      func(id string) { last.Action = id },
				OnToggle:      func(id string) { last.Toggled = id },
				OnRemove:      func(id string) { last.Removed = id },
				OnMarkAllRead: func() { last.MarkedAllRead = true },
				OnClearAll:    func() { last.ClearedAll = true },
			}).OnChange(func() { last.changes++ })
		})
	}, 640, 600)
	return tt, items, last
}

func TestNotificationCenterReadAndAction(t *testing.T) {
	tt, items, last := notificationTester(t)
	if !tt.HasText("2 unread") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Unread: Invite accepted")
	if !items.Peek()[1].Read || last.Opened != "b" || last.changes != 1 || !tt.HasText("1 unread") {
		t.Fatalf("open: %+v %+v", items.Peek()[1], last)
	}
	click(t, tt, "View log")
	if last.Action != "a" || items.Peek()[0].Read || last.changes != 1 {
		t.Fatalf("action: %+v %+v", last, items.Peek()[0])
	}
	click(t, tt, "Mark unread")
	if items.Peek()[1].Read || last.Toggled != "b" {
		t.Fatalf("toggle: %+v %+v", items.Peek()[1], last)
	}
	click(t, tt, "Mark all read")
	for _, n := range items.Peek() {
		if !n.Read {
			t.Fatalf("mark all: %+v", n)
		}
	}
	if !last.MarkedAllRead || tt.HasText("1 unread") || tt.HasText("2 unread") {
		t.Fatalf("mark all: %+v %q", last, tt.Texts())
	}
}

func TestNotificationCenterFollowsSet(t *testing.T) {
	tt, items, last := notificationTester(t)
	next := sampleNotifications()
	next[0].Title, next[0].Read = "Build fixed", true
	items.Set(next)
	tt.Frame()
	if !tt.HasText("Build fixed") || !tt.HasText("1 unread") || tt.HasText("Build failed") || last.changes != 0 {
		t.Fatalf("app's set: %q %d", tt.Texts(), last.changes)
	}
}

func TestNotificationCenterRemoveAndClear(t *testing.T) {
	tt, items, last := notificationTester(t)
	click(t, tt, "Clear")
	if len(items.Peek()) != 2 || items.Peek()[0].ID != "b" || last.Removed != "a" {
		t.Fatalf("remove: %+v %+v", items.Peek(), last)
	}
	click(t, tt, "Clear all")
	if len(items.Peek()) != 0 || !last.ClearedAll || !tt.HasText("You're all caught up") {
		t.Fatalf("clear all: %+v %q", items.Peek(), tt.Texts())
	}
}

func TestNotificationCenterKeyboard(t *testing.T) {
	tt, items, last := notificationTester(t)
	tt.Key(0, ui.KeyTab) // Mark all read
	tt.Key(0, ui.KeyTab) // Clear all
	tt.Key(0, ui.KeyTab) // first notification
	if !tt.Focused("Unread: Build failed") {
		t.Fatal("Tab did not enter the list")
	}
	tt.Key(0, ui.KeyEnter)
	if !items.Peek()[0].Read || last.Opened != "a" {
		t.Fatalf("Enter: %+v", items.Peek()[0])
	}
	tt.Key(0, ui.KeyDelete)
	if len(items.Peek()) != 2 || items.Peek()[0].ID != "b" {
		t.Fatalf("Delete: %+v", items.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Unread: Invite accepted") {
		t.Fatal("the list takes more than one Tab stop")
	}
}

func TestNotificationCenterPanicsOnRepeatedID(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	items := ui.NewSignalFunc([]Notification{{ID: "x"}, {ID: "x"}}, nil)
	ui.Render(used(func() { NotificationCenter(items, NotificationCenterOptions{}) }), 300, 200, 1)
}

func TestNotificationCenterSnapshot(t *testing.T) {
	items := ui.NewSignalFunc(sampleNotifications(), nil)
	snapshot(t, "notification_center", 520, 400, func() {
		ui.Column().Style(s.Padding(16), s.Height(400)).Children(func() {
			NotificationCenter(items, NotificationCenterOptions{})
		})
	})
}

// heldOnHeader holds Enter on label, which must keep the focus and read as off.
func heldOnHeader(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if !tt.Focused(label) {
		t.Fatalf("%s dropped the focus", label)
	}
	if info, ok := tt.AccessNamed(label); !ok || !info.Disabled {
		t.Fatalf("%s does not read as off: %+v", label, info)
	}
}

func TestNotificationCenterMarkAllKeepsFocus(t *testing.T) {
	tt, items, last := notificationTester(t)
	tt.Key(0, ui.KeyTab) // Mark all read
	heldOnHeader(t, tt, "Mark all read")
	if len(items.Peek()) != 3 || last.changes != 1 {
		t.Fatalf("held Enter: %d changes %d", len(items.Peek()), last.changes)
	}
}

func TestNotificationCenterClearAllKeepsFocus(t *testing.T) {
	tt, items, last := notificationTester(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab) // Clear all
	heldOnHeader(t, tt, "Clear all")
	if len(items.Peek()) != 0 || last.changes != 1 {
		t.Fatalf("held Enter: %d changes %d", len(items.Peek()), last.changes)
	}
}
