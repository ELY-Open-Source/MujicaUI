package messaging

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PinnedMessagesOptions configure a PinnedMessages.
type PinnedMessagesOptions struct {
	// Height caps the list; zero means 320.
	Height float32
	// OnJump requests navigation to a pin.
	OnJump func(id string)
	// OnUnpin requests removing a pin.
	OnUnpin func(id string)
}

// PinnedMessages virtualizes pins and reports navigation or removal requests.
func PinnedMessages[V ui.ListValue[ChatEntry]](pins V, opts PinnedMessagesOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: PinnedMessages Height must not be negative")
	}
	if core.IsNil(pins) {
		panic("mujica: PinnedMessages requires non-nil pins")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	read := core.List[ChatEntry](pins)
	all := ui.NewMemoFunc(func() []ChatEntry {
		list := read()
		for _, m := range list {
			if m.ID == "" || m.Author == "" {
				panic("mujica: PinnedMessages entries need ID and Author")
			}
		}
		core.Unique(list, func(m ChatEntry) string { return m.ID }, "mujica: PinnedMessages")
		return list
	}, nil)
	heading, unpin := core.Msg("pinned_messages.title"), core.Msg("pinned_messages.unpin")
	title := func() string { return fmt.Sprintf(heading, len(all.Get())) }
	col := ui.Column().Style(s.Gap(u * 2)).Role(ui.RoleGroup).Label(title)
	return col.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Icon(msgPin).Style(s.Size(16, 16), s.TextColor(k.Ornament))
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontWeight(600))
		})
		ui.Show(func() bool { return len(all.Get()) > 0 }, func() {
			list := ui.List(all, func(m ChatEntry) string { return m.ID }, func(m ChatEntry, _ ui.ListRow) {
				ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(u), s.Align(s.Center)).Children(func() {
					chat.QuoteReply(m.Author, m.Text, func() {
						slog.Debug("mujica: pinned_messages", "jump", m.ID)
						if opts.OnJump != nil {
							opts.OnJump(m.ID)
						}
					}).Style(s.Grow(1), s.MaxWidth(10000))
					core.IconAction(msgPin, fmt.Sprintf(unpin, m.Author), func() {
						slog.Debug("mujica: pinned_messages", "unpin", m.ID)
						if opts.OnUnpin != nil {
							opts.OnUnpin(m.ID)
						}
					})
				})
			})
			list.Style(s.Height(func() float32 { return min(h, float32(len(all.Get()))*d.ControlHeight()) }), s.Gap(u*2)).
				FocusGroup(ui.Vertical)
		}, func() {
			ui.Text(core.Msg("pinned_messages.empty")).Style(s.TextColor(k.TextMuted))
		})
	})
}
