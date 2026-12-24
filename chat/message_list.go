package chat

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MessageListState keeps what a MessageList's user has seen and reaches its list.
type MessageListState struct {
	seen    int
	started bool
	unread  *ui.Signal[int]
	scroll  func()
	atEnd   func() bool
}

// ScrollToEnd shows the newest message and follows new ones again.
func (st *MessageListState) ScrollToEnd() {
	if st.scroll != nil {
		st.scroll()
	}
}

// AtEnd reports whether the newest message is in view.
func (st *MessageListState) AtEnd() bool { return st.atEnd == nil || st.atEnd() }

// Unread returns how many messages arrived since the user scrolled away from the end.
func (st *MessageListState) Unread() int { return st.count().Get() }

func (st *MessageListState) count() *ui.Signal[int] {
	if st.unread == nil {
		st.unread = ui.NewSignal(0)
	}
	return st.unread
}

// MessageListOptions configure a MessageList.
type MessageListOptions[T any] struct {
	// Date returns a message's time; set, a separator heads each new day.
	Date func(item T) time.Time
	// Label returns a message's text for assistive technology and typing to find.
	Label func(item T) string
}

// messageListRow is a message and whether a day separator heads it.
type messageListRow[T any] struct {
	item T
	head bool
}

// MessageList shows items, building only those in view, and follows the end until the user scrolls up.
func MessageList[T any, K comparable, V ui.ListValue[T]](st *MessageListState, items V, key func(item T) K, opts MessageListOptions[T], row func(item T)) ui.Element {
	if st == nil {
		panic("mujica: MessageList requires non-nil state")
	}
	if core.IsNil(items) {
		panic("mujica: MessageList requires non-nil items")
	}
	if key == nil || row == nil {
		panic("mujica: MessageList needs ID and row")
	}
	u := core.Density().Unit()
	read := core.List[T](items)
	rows := ui.NewMemoFunc(func() []messageListRow[T] {
		all := read()
		core.Unique(all, key, "mujica: MessageList")
		out := make([]messageListRow[T], len(all))
		for i, it := range all {
			out[i] = messageListRow[T]{it, opts.Date != nil && (i == 0 || !messageListSameDay(opts.Date(all[i-1]), opts.Date(it)))}
		}
		return out
	}, func(_, _ []messageListRow[T]) bool { return false })
	today := core.DatetimeToday(core.Date{})
	root := ui.Box().Style(s.Grow(1), s.MinHeight(0))
	return root.Children(func() {
		list := ui.List(rows, func(r messageListRow[T]) K { return key(r.item) }, func(r messageListRow[T], _ ui.ListRow) {
			ui.Column().Style(s.Padding(u*2, u*4), s.Gap(u*2)).Children(func() {
				if r.head {
					messageListDay(opts.Date(r.item), today)
				}
				row(r.item)
			})
		})
		list.Style(s.Grow(1), s.Height(s.Fill), s.Justify(s.End)).Label(core.Msg("message_list.label"))
		list.FollowEnd()
		if opts.Label != nil {
			list.RowLabel(func(r messageListRow[T]) string { return opts.Label(r.item) })
		}
		st.scroll, st.atEnd = list.ScrollToEnd, list.AtEnd
		total := func() int { return len(rows.Get()) }
		unread := st.count()
		if !st.started {
			st.seen, st.started = ui.Untrack(total), true
		}
		see := func(n int, at bool) {
			if at || n < st.seen {
				st.seen = n
			}
			unread.Set(n - st.seen)
		}
		type place struct {
			n  int
			at bool
		}
		ui.Watch(func() place { return place{total(), list.AtEnd()} }, func(p, _ place) { see(p.n, p.at) })
		ScrollToBottomButton(func() bool { return !list.AtEnd() }, unread.Get, func() {
			slog.Debug("mujica: message_list jump", "unread", unread.Peek())
			list.ScrollToEnd()
			see(ui.Untrack(total), true)
		})
	})
}

func messageListSameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// messageListDay is a separator naming the day: today, yesterday or the date.
func messageListDay(t time.Time, today func() core.Date) {
	k := core.Tokens()
	u := core.Density().Unit()
	c := ui.Current()
	label := func() string {
		today() // Named again as the day turns.
		now := c.Now().In(t.Location())
		switch {
		case messageListSameDay(t, now):
			return core.Msg("message_list.today")
		case messageListSameDay(t, now.AddDate(0, 0, -1)):
			return core.Msg("message_list.yesterday")
		}
		return t.Format(core.Msg("message_list.date"))
	}
	ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.Padding(u*2, 0)).Role(ui.RoleText).Label(label).Children(func() {
		rule := func() {
			ui.Box().Style(s.Grow(1), s.Height(theme.BorderWidth), s.Background(k.Border))
		}
		rule()
		ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		rule()
	})
}
