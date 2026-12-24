package messaging

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Member supplies a unique ID, name, presence and role.
type Member struct {
	ID, Name string
	Image    *ui.Bitmap
	Presence PresenceStatus
	// Role, as "Owner"; empty shows none.
	Role string
}

// MemberListOptions configure a MemberList.
type MemberListOptions struct {
	// Height is the list's height; zero means 360.
	Height float32
	// OnOpen runs on Enter or double-click.
	OnOpen func(id string)
}

type memberData struct {
	rows            []string
	members         map[string]Member
	online, offline int
}

// Row keys: the two headers, and a member's ID after memberKey.
const (
	memberOnline  = "h:online"
	memberOffline = "h:offline"
	memberKey     = "m:"
)

// MemberList virtualizes online and offline groups; selected is the chosen member's ID, empty for none.
func MemberList[V ui.ListValue[Member]](selected *ui.Signal[string], members V, opts MemberListOptions) ui.Element {
	if selected == nil {
		panic("mujica: MemberList requires non-nil selected")
	}
	if core.IsNil(members) {
		panic("mujica: MemberList requires non-nil members")
	}
	if opts.Height < 0 {
		panic("mujica: MemberList Height must not be negative")
	}
	h := opts.Height
	if h == 0 {
		h = 360
	}
	read := core.List[Member](members)
	all := ui.NewMemoFunc(func() memberData { return memberGroup(read()) }, func(_, _ memberData) bool { return false })
	cursorOf := func(id string) string {
		if id == "" {
			return ""
		}
		return memberKey + id
	}
	cursor := ui.NewSignal(cursorOf(selected.Peek()))
	ui.Watch(selected.Get, func(id, _ string) { cursor.Set(cursorOf(id)) })
	k := core.Tokens()
	d := core.Density()
	onlineText, offlineText := core.Msg("member_list.online"), core.Msg("member_list.offline")
	header := func(key string) string {
		if key == memberOnline {
			return fmt.Sprintf(onlineText, all.Get().online)
		}
		return fmt.Sprintf(offlineText, all.Get().offline)
	}
	isHeader := func(key string) bool { return !strings.HasPrefix(key, memberKey) }
	member := func(key string) Member { return all.Get().members[key] }
	box := ui.Column().Style(s.Height(h))
	return box.Children(func() {
		ui.Show(func() bool { return len(all.Get().rows) == 0 }, func() {
			ui.Text(core.Msg("member_list.empty")).Style(s.TextColor(k.TextMuted))
		}, func() {
			list := ui.List(func() []string { return all.Get().rows }, func(key string) string { return key },
				func(key string, _ ui.ListRow) {
					if isHeader(key) {
						ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Align(s.Center), s.Grow(1),
							s.Background(k.Surface)).Children(func() {
							ui.Text(func() string { return header(key) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)),
								s.FontWeight(600), s.TextColor(k.TextMuted))
						})
						return
					}
					memberRow(k, func() Member { return member(key) }, func() bool { return cursor.Get() == key })
				})
			list.Header(isHeader).Select(cursor).RowLabel(func(key string) string {
				if isHeader(key) {
					return header(key)
				}
				return member(key).Name
			}).SelectionColor(k.Selection).OnActivate(func(key string) {
				id := strings.TrimPrefix(key, memberKey)
				slog.Debug("mujica: member_list choose", "id", id, "opened", id)
				if opts.OnOpen != nil {
					opts.OnOpen(id)
				}
			}).Style(s.Grow(1), s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
				s.Radius(theme.ControlRadius), s.Padding(d.Unit())).OnChange(func() {
				id := strings.TrimPrefix(cursor.Peek(), memberKey)
				if id == selected.Peek() {
					return
				}
				selected.Set(id)
				slog.Debug("mujica: member_list choose", "id", id)
				box.SetChanged()
			})
		})
	})
}

func memberRow(k theme.Tokens, m func() Member, chosen func() bool) {
	d := core.Density()
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.Align(s.Center), s.Grow(1)).
		Children(func() {
			ui.Box().Style(s.NoShrink(true)).Children(func() {
				display.Avatar(func() string { return m().Name },
					display.AvatarOptions{Image: func() *ui.Bitmap { return m().Image }, Size: 28})
				ui.Box().Style(s.Position(s.Absolute), s.Right(-2), s.Bottom(-2), s.Padding(1.5), s.Radius(6),
					s.Background(k.Surface)).Children(func() {
					OnlineStatus(func() PresenceStatus { return m().Presence }, OnlineStatusOptions{HideText: true, Size: 9})
				})
			})
			ui.Text(func() string { return m().Name }).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0),
				s.When(func() bool { return m().Presence == PresenceOffline }, s.TextColor(k.TextMuted)))
			ui.Show(func() bool { return m().Role != "" }, func() {
				display.Badge(display.BadgeOptions{Text: func() string { return m().Role }, Tone: display.BadgeNeutral}, nil)
			})
			ui.Show(chosen, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText)) })
		})
}

// memberGroup splits members into the online and offline sections.
func memberGroup(members []Member) memberData {
	data := memberData{members: make(map[string]Member, len(members))}
	on, off := []string{memberOnline}, []string{memberOffline}
	for _, m := range members {
		key := memberKey + m.ID
		if _, twin := data.members[key]; m.ID == "" || m.Name == "" || twin {
			panic("mujica: MemberList members need unique IDs and names: " + m.ID)
		}
		data.members[key] = m
		m.Presence.key()
		if m.Presence == PresenceOffline {
			off = append(off, key)
		} else {
			on = append(on, key)
		}
	}
	data.online, data.offline = len(on)-1, len(off)-1
	if data.online > 0 {
		data.rows = append(data.rows, on...)
	}
	if data.offline > 0 {
		data.rows = append(data.rows, off...)
	}
	slog.Debug("mujica: member_list grouped", "online", data.online, "offline", data.offline)
	return data
}
