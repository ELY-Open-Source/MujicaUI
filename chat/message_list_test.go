package chat

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// messageListApp is a chat of messages with stable IDs.
type messageListApp struct {
	ids   *ui.Signal[[]string]
	state MessageListState
	built int
}

func newMessageListApp(n int) *messageListApp {
	var ids []string
	for i := range n {
		ids = append(ids, fmt.Sprintf("m%d", i))
	}
	return &messageListApp{ids: ui.NewSignalFunc(ids, func(a, b []string) bool { return false })}
}

func (a *messageListApp) view() {
	day := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	id := func(s string) string { return s }
	MessageList(&a.state, a.ids, id, MessageListOptions[string]{
		Date: func(s string) time.Time {
			var i int
			fmt.Sscanf(s, "m%d", &i)
			return day.Add(time.Duration(i/3) * 24 * time.Hour)
		},
	}, func(s string) {
		a.built++
		ui.Text("Message " + s).Style(sPad())
	})
}

func (a *messageListApp) add(ids ...string) { a.ids.Set(append(a.ids.Peek(), ids...)) }

func sPad() s.Attr { return s.Padding(8) }

func TestMessageListVirtualizedAndFollowsEnd(t *testing.T) {
	a := newMessageListApp(100000)
	tt := open(t, 400, 300, a.view)
	tt.Frame()
	if a.built == 0 || a.built > 60 {
		t.Fatalf("built %d rows of 100000", a.built)
	}
	if !tt.HasText("Message m99999") || !a.state.AtEnd() {
		t.Fatal("list did not start at the newest message")
	}
	a.add("m100000")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Message m100000") || a.state.Unread() != 0 {
		t.Fatalf("new message not followed, unread %d", a.state.Unread())
	}
}

func TestMessageListStopsFollowingAndCountsUnread(t *testing.T) {
	a := newMessageListApp(50)
	tt := open(t, 400, 300, a.view)
	tt.Frame()
	tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -2000)
	tt.Frame()
	if a.state.AtEnd() {
		t.Fatal("still at end after scrolling up")
	}
	a.add("n1", "n2")
	tt.Frame()
	tt.Frame()
	if tt.HasText("Message n2") || a.state.Unread() != 2 {
		t.Fatalf("followed while scrolled up, unread %d", a.state.Unread())
	}
	if err := tt.Click("Scroll to latest, 2 new"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Message n2") || a.state.Unread() != 0 {
		t.Fatalf("jump did not reach the end, unread %d", a.state.Unread())
	}
}

func TestMessageListKeepsPlaceByID(t *testing.T) {
	a := newMessageListApp(50)
	tt := open(t, 400, 300, a.view)
	tt.Frame()
	tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -600)
	tt.Frame()
	r, _ := tt.Find("Message m40")
	// Older messages load above; the one in view stays put.
	a.ids.Set(append([]string{"old1", "old2", "old3"}, a.ids.Peek()...))
	tt.Frame()
	r2, ok := tt.Find("Message m40")
	if !ok || r2.Y != r.Y {
		t.Fatalf("m40 moved from %v to %v (found %v)", r.Y, r2.Y, ok)
	}
}

func TestMessageListDaySeparators(t *testing.T) {
	a := newMessageListApp(6)
	tt := open(t, 400, 600, a.view)
	tt.Frame()
	for _, d := range []string{"Mar 1, 2026", "Mar 2, 2026"} {
		if !tt.HasText(d) {
			t.Errorf("missing separator %q in %q", d, tt.Texts())
		}
	}
}

func TestMessageListNeedsID(t *testing.T) {
	var st MessageListState
	mustPanic(t, "mujica: MessageList needs ID and row", func() {
		render(func() {
			MessageList(&st, []string{"a"}, (func(string) string)(nil), MessageListOptions[string]{}, func(string) {})
		})
	})
	mustPanic(t, "mujica: MessageList duplicate key a", func() {
		render(func() {
			MessageList(&st, []string{"a", "a"}, func(s string) string { return s }, MessageListOptions[string]{}, func(string) {})
		})
	})
}

func TestMessageListSnapshot(t *testing.T) {
	a := newMessageListApp(6)
	snapshot(t, "message_list", 420, 320, func() {
		a.state = MessageListState{}
		a.view()
	})
}
