package messaging

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Channel supplies channel or direct-conversation data.
type Channel struct {
	ID, Name string
	// Direct marks a private conversation, shown with the person's presence.
	Direct   bool
	Presence PresenceStatus
	Unread   int
	Muted    bool
	Pinned   bool
}

// ChannelGroup is a titled, collapsible section of channels.
type ChannelGroup struct {
	ID, Title string
	Channels  []Channel
}

// ChannelListOptions configure a ChannelList.
type ChannelListOptions struct {
	// Height defaults to 360 DIP.
	Height float32
}

// channelRowKey names one row; group rows are the headers.
type channelRowKey struct {
	group bool
	id    string
}

type channelData struct {
	rows     []channelRowKey
	groups   map[string]ChannelGroup
	channels map[string]Channel
}

// ChannelList chooses a channel from collapsible, virtualized groups.
func ChannelList[V ui.ListValue[ChannelGroup]](selected *ui.Signal[string], groups V, opts ChannelListOptions) ui.Element {
	if selected == nil {
		panic("mujica: ChannelList requires non-nil selected")
	}
	if core.IsNil(groups) {
		panic("mujica: ChannelList requires non-nil groups")
	}
	if opts.Height < 0 {
		panic("mujica: ChannelList Height must be nonnegative")
	}
	k := core.Tokens()
	d := core.Density()
	read := core.List[ChannelGroup](groups)
	folded := ui.NewSignalFunc(map[string]bool{}, func(_, _ map[string]bool) bool { return false })
	all := ui.NewMemoFunc(func() channelData { return channelRows(read(), folded.Get()) },
		func(_, _ channelData) bool { return false })
	h := opts.Height
	if h == 0 {
		h = 360
	}
	col := ui.Column()
	return col.Children(func() {
		choose := func(id string) {
			if selected.Peek() == id {
				return
			}
			selected.Set(id)
			slog.Debug("mujica: channel_list select", "id", id)
			col.SetChanged()
		}
		fold := func(id string, shut bool) {
			m := folded.Peek()
			if m[id] == shut {
				return
			}
			m[id] = shut
			folded.Set(m)
			slog.Debug("mujica: channel_list fold", "group", id, "open", !shut)
		}
		rows := func() []channelRowKey { return all.Get().rows }
		ui.List(rows, func(r channelRowKey) channelRowKey { return r }, func(r channelRowKey, _ ui.ListRow) {
			if r.group {
				channelHeader(k, r.id, all, folded, fold)
				return
			}
			channelRow(k, r.id, all, selected, choose)
		}).Style(s.Height(func() float32 { return min(h, float32(len(all.Get().rows))*d.ControlHeight()) })).
			FocusGroup(ui.Vertical).Role(ui.RoleTree).Label(core.Msg("channel_list.label"))
	})
}

func channelRows(groups []ChannelGroup, folded map[string]bool) channelData {
	seen := map[string]bool{}
	data := channelData{groups: map[string]ChannelGroup{}, channels: map[string]Channel{}}
	for _, g := range groups {
		if _, twin := data.groups[g.ID]; g.ID == "" || g.Title == "" || twin {
			panic("mujica: ChannelList needs unique group IDs and titles")
		}
		data.groups[g.ID] = g
		data.rows = append(data.rows, channelRowKey{true, g.ID})
		for _, ch := range g.Channels {
			if ch.ID == "" || ch.Name == "" || seen[ch.ID] || ch.Unread < 0 {
				panic("mujica: ChannelList needs unique channel IDs, names and nonnegative Unread")
			}
			ch.Presence.key()
			seen[ch.ID] = true
			data.channels[ch.ID] = ch
		}
		if folded[g.ID] {
			continue
		}
		for _, pinned := range []bool{true, false} {
			for _, ch := range g.Channels {
				if ch.Pinned == pinned {
					data.rows = append(data.rows, channelRowKey{false, ch.ID})
				}
			}
		}
	}
	return data
}

func channelHeader(k theme.Tokens, id string, all *ui.Memo[channelData], folded *ui.Signal[map[string]bool], fold func(string, bool)) {
	d := core.Density()
	u := d.Unit()
	title := func() string { return all.Get().groups[id].Title }
	b := ui.ButtonBase().OnClick(func() { fold(id, !folded.Peek()[id]) })
	b.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Justify(s.Start), s.Gap(u),
		s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted), s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).
		Label(title).Role(ui.RoleTreeItem).
		OnKey(func(e ui.KeyEvent) bool {
			// Left folds an open group, Right opens a folded one; other keys pass.
			shut := folded.Peek()[id]
			if e.Mods != 0 || !(e.Key == ui.KeyLeft && !shut || e.Key == ui.KeyRight && shut) {
				return false
			}
			fold(id, !shut)
			return true
		})
	b.Children(func() {
		ui.Icon(func() *ui.SVG {
			if folded.Get()[id] {
				return icons.Must("chevron-right")
			}
			return icons.Must("chevron-down")
		}).Style(s.Size(14, 14))
		ui.Text(title).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.SingleLine(true))
	})
}

// channelRow is one channel button.
func channelRow(k theme.Tokens, id string, all *ui.Memo[channelData], selected *ui.Signal[string], choose func(string)) {
	d := core.Density()
	u := d.Unit()
	ch := func() Channel { return all.Get().channels[id] }
	on := func() bool { return selected.Get() == id }
	unread, pinnedText, mutedText := core.Msg("channel_list.unread"), core.Msg("channel_list.pinned"), core.Msg("channel_list.muted")
	b := ui.ButtonBase().OnClick(func() { choose(id) })
	b.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Justify(s.Start), s.Gap(u*2),
		s.Padding(0, u*2, 0, u*5), s.Radius(theme.ControlRadius), s.Background(s.Transparent), s.TextColor(k.Text),
		s.When(func() bool { return !on() }, s.Hover(s.Background(k.SurfaceHover))),
		s.When(func() bool { return ch().Muted && !on() }, s.TextColor(k.TextMuted)),
		s.When(on, s.BorderWidth(0, 0, 0, 3), s.BorderColor(k.AccentText)),
		s.Checked(s.Background(k.Selection), s.TextColor(k.Text)), core.ColorFade).
		Label(func() string {
			if c := ch(); c.Unread > 0 {
				return fmt.Sprintf(unread, c.Name, c.Unread)
			}
			return ch().Name
		}).Role(ui.RoleTreeItem).Selected(on)
	b.Children(func() {
		ui.Box().Style(s.Width(16), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return ch().Direct }, func() {
				OnlineStatus(func() PresenceStatus { return ch().Presence }, OnlineStatusOptions{HideText: true, Size: 9})
			}, func() { ui.Text("#").Style(s.TextColor(k.TextMuted)) })
		})
		ui.Text(func() string { return ch().Name }).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0),
			s.When(func() bool { c := ch(); return c.Unread > 0 && !c.Muted }, s.FontWeight(600)))
		mark := s.Of(s.Size(13, 13), s.TextColor(k.TextMuted))
		ui.Show(func() bool { return ch().Pinned }, func() { ui.Icon(msgPin).Style(mark).Label(pinnedText) })
		ui.Show(func() bool { return ch().Muted }, func() { ui.Icon(msgBellOff).Style(mark).Label(mutedText) })
		ui.Show(func() bool { return ch().Unread > 0 }, func() {
			ui.DynamicOn(func() bool { return ch().Muted }, func(muted bool) {
				tone := display.BadgeAccent
				if muted {
					tone = display.BadgeNeutral
				}
				display.Badge(display.BadgeOptions{Count: func() int { return ch().Unread }, Tone: tone}, nil)
			})
		})
	})
}
