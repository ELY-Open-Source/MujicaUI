package chat

import (
	"cmp"
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SessionRole is who wrote a message; zero is SessionUser.
type SessionRole int

const (
	SessionUser SessionRole = iota
	SessionAssistant
	SessionSystem
)

// SessionMessage is one saved message, as plain text.
type SessionMessage struct {
	Role SessionRole
	// Author names the writer; empty uses the role's name.
	Author string
	Text   string
	Time   time.Time
}

// SharedConversationViewOptions configure a SharedConversationView.
type SharedConversationViewOptions struct {
	Title    string
	SharedBy string
	SharedAt time.Time
}

// sharedRow is a message and its place: a saved conversation only grows at its end.
type sharedRow struct {
	i int
	m SessionMessage
}

// SharedConversationView shows a shared conversation read-only with Copy link.
func SharedConversationView[V ui.ListValue[SessionMessage]](messages V, onCopyLink func(), opts SharedConversationViewOptions) ui.Element {
	if core.IsNil(messages) {
		panic(chatName("SharedConversationView", opts.Title) + " requires non-nil messages")
	}
	if onCopyLink == nil {
		panic(chatName("SharedConversationView", opts.Title) + " requires non-nil onCopyLink")
	}
	if opts.Title == "" {
		panic("mujica: SharedConversationView needs a Title")
	}
	read := core.List[SessionMessage](messages)
	rows := ui.NewMemoFunc(func() []sharedRow {
		all := read()
		out := make([]sharedRow, len(all))
		for i, m := range all {
			if m.Role < SessionUser || m.Role > SessionSystem {
				panic("mujica: SessionMessage Role out of range")
			}
			out[i] = sharedRow{i, m}
		}
		return out
	}, func(_, _ []sharedRow) bool { return false })
	k := core.Tokens()
	d := core.Density()
	c := ui.Current()
	today := core.DatetimeToday(core.Date{})
	root := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(d.Unit()*3))
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(opts.Title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.TextColor(k.Text))
				by := func() string {
					text := fmt.Sprintf(core.Msg("shared_conversation_view.shared_by"), cmp.Or(opts.SharedBy, core.Msg("shared_conversation_view.someone")))
					if !opts.SharedAt.IsZero() {
						today() // Named again as the day turns.
						text += " · " + dateSeparatorLabel(core.DateOf(opts.SharedAt), core.DateOf(c.Now()))
					}
					return text
				}
				ui.Text(by).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			})
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Children(func() {
				ui.Icon(icons.Must("lock")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
				ui.Text(core.Msg("shared_conversation_view.read_only")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			})
			input.Button(core.Msg("shared_conversation_view.copy_link"), func() {
				slog.Debug("mujica: shared_conversation_view copy_link")
				onCopyLink()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("copy") }})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(9)).Draw(func(p *ui.Painter, r ui.Rect) { internal.RuleDiamond(p, r, 6, 5, k.Ornament) })
		list := ui.List(rows, func(r sharedRow) int { return r.i }, func(r sharedRow, _ ui.ListRow) { sessionMessageView(r.m) })
		list.Style(s.Grow(1), s.MinHeight(0), s.Gap(d.Unit()*3))
	})
}

// sessionMessageView shows one read-only message with author and time.
func sessionMessageView(m SessionMessage) {
	k := core.Tokens()
	d := core.Density()
	author := cmp.Or(m.Author, core.Msg(sessionRoleKeys[m.Role]))
	box := ui.Column().Style(s.Gap(d.Unit()), s.Padding(d.Unit()*2, d.Unit()*3), s.Radius(theme.CardRadius))
	if m.Role == SessionUser {
		box.Style(s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	}
	box.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(author).Style(s.FontWeight(700), s.TextColor(k.Text))
			if !m.Time.IsZero() {
				ui.Text(m.Time.Format("15:04")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
		// Plain text: Markdown is not rendered here.
		display.Text(m.Text, display.TextOptions{Selectable: true})
	})
}

var sessionRoleKeys = map[SessionRole]string{
	SessionUser: "shared_conversation_view.user", SessionAssistant: "shared_conversation_view.assistant",
	SessionSystem: "shared_conversation_view.system",
}
