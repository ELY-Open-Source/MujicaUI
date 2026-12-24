package messaging

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/media"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MailItem supplies a unique ID and mail preview data.
type MailItem struct {
	ID, From, Subject, Snippet string
	Time                       time.Time
	Unread, Starred            bool
	Attachments                int
}

// MailListOptions configure a MailList.
type MailListOptions struct {
	// Height is the list's height; zero means 420.
	Height float32
	// Selection holds the chosen IDs; nil keeps them inside.
	Selection *ui.Set[string]
	// OnOpen runs on Enter or double-click.
	OnOpen func(id string)
	// OnStar runs as the user toggles a star.
	OnStar func(id string)
}

// MailList virtualizes previews, selection and star actions; selected is the chosen mail's ID.
func MailList[V ui.ListValue[MailItem]](selected *ui.Signal[string], mails V, opts MailListOptions) ui.Element {
	if selected == nil {
		panic("mujica: MailList requires non-nil selected")
	}
	if core.IsNil(mails) {
		panic("mujica: MailList requires non-nil mails")
	}
	if opts.Height < 0 {
		panic("mujica: MailList Height must not be negative")
	}
	h := opts.Height
	if h == 0 {
		h = 420
	}
	set := opts.Selection
	if set == nil {
		set = ui.NewSet[string]()
	}
	read := core.List[MailItem](mails)
	items := ui.NewMemoFunc(func() []MailItem {
		all := read()
		for _, m := range all {
			if m.ID == "" {
				panic("mujica: MailList item without an ID")
			}
		}
		return all
	}, func(_, _ []MailItem) bool { return false })
	star := func(id string) {
		slog.Debug("mujica: mail_list action", "starred", id)
		if opts.OnStar != nil {
			opts.OnStar(id)
		}
	}
	box := ui.Column().Style(s.Height(h))
	starChosen := func() {
		id := selected.Peek()
		for _, m := range ui.Untrack(items.Get) {
			if m.ID == id {
				star(id)
				return
			}
		}
	}
	return box.Children(func() {
		// A shortcut, unlike a key handler, comes before the list's type-ahead; it lasts while the focus is here.
		ui.Show(box.FocusWithin, func() { ui.Shortcut(0, ui.KeyS, starChosen) })
		unread, starred := core.Msg("mail_list.unread"), core.Msg("mail_list.starred")
		empty := core.Msg("mail_list.empty")
		starText, clips := core.Msg("mail_list.star"), core.Msg("mail_list.attachments")
		date := core.Msg("mail_list.date")
		list := data.List(selected, items, data.ListOptions[MailItem, string]{
			Key: func(m MailItem) string { return m.ID },
			// A row reads unread, starred, from, subject.
			Label: func(m MailItem) string {
				text := m.From + ", " + m.Subject
				if m.Starred {
					text = starred + ", " + text
				}
				if m.Unread {
					text = unread + ", " + text
				}
				return text
			},
			Selection: set,
			Empty:     func() string { return empty },
			OnSubmit: func(m MailItem) {
				slog.Debug("mujica: mail_list action", "opened", m.ID)
				if opts.OnOpen != nil {
					opts.OnOpen(m.ID)
				}
			},
		}, func(m MailItem) {
			mailRow(m, fmt.Sprintf(starText, m.Subject), fmt.Sprintf(clips, m.Attachments), date, func() { star(m.ID) })
		}).Style(s.Grow(1))
		list.OnChange(func() { box.SetChanged() })
	})
}

func mailRow(m MailItem, starName, clipName, date string, star func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	ui.Box().Style(s.Width(8), s.NoShrink(true)).Children(func() {
		if m.Unread {
			ui.Box().Style(s.Size(8, 8), s.Radius(4), s.Background(k.AccentText))
		}
	})
	mark := media.MediaToggleAction(icons.Must("star"), starName, func() bool { return m.Starred }, star)
	if m.Starred {
		mark.Style(s.TextColor(k.Warning))
	}
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.Padding(u, 0)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			from := ui.Text(m.From).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			if m.Unread {
				from.Style(s.FontWeight(700))
			}
			if m.Attachments > 0 {
				ui.Icon(msgPaperclip).Style(s.Size(13, 13), s.TextColor(k.TextMuted)).Label(clipName)
			}
			if !m.Time.IsZero() {
				ui.Text(mailTime(m.Time, date)).Style(small, s.FontFeatures("tnum"), s.SingleLine(true))
			}
		})
		subject := ui.Text(m.Subject).Style(s.SingleLine(true))
		if m.Unread {
			subject.Style(s.FontWeight(700))
		}
		ui.Text(m.Snippet).Style(small, s.SingleLine(true))
	})
}

// mailTime shows today's mails by time, older ones by date.
func mailTime(t time.Time, date string) string {
	now := ui.Current().Now().In(t.Location())
	if y, m, d := t.Date(); y == now.Year() && m == now.Month() && d == now.Day() {
		return t.Format("15:04")
	}
	return t.Format(date)
}
