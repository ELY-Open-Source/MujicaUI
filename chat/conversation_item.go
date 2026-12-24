package chat

import (
	"cmp"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ConversationItemOptions configure a ConversationItem.
type ConversationItemOptions struct {
	// Today decides the time stamp; zero uses the clock.
	Today core.Date
	// Selected follows; nil is not selected.
	Selected func() bool
	// Draggable lets the row be dropped on a ProjectList.
	Draggable bool
	// OnOpen, OnDelete, OnExport and OnPin are requests for the caller.
	OnOpen, OnDelete, OnExport, OnPin func()
	// OnRename reports a confirmed new title, already in conv.
	OnRename func(title string)
}

// ConversationDrag is the value a dragged conversation carries.
type ConversationDrag struct{ ID string }

// ConversationItem is a conversation row with rename, pin, export, delete.
func ConversationItem(conv *ui.Signal[ChatConversation], opts ConversationItemOptions) ui.Element {
	if conv == nil {
		panic("mujica: ConversationItem needs a conversation with an ID")
	}
	checked := ui.NewMemo(func() ChatConversation {
		v := conv.Get()
		if v.ID == "" {
			panic("mujica: ConversationItem needs a conversation with an ID")
		}
		return v
	})
	k := core.Tokens()
	d := core.Density()
	today := core.DatetimeToday(opts.Today)
	selected := func() bool { return opts.Selected != nil && opts.Selected() }
	title := func() string { return cmp.Or(checked.Get().Title, core.Msg("conversation_list.untitled")) }
	row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()), s.Align(s.Center),
		s.Radius(theme.ControlRadius), s.When(selected, s.Background(k.Selection)))
	off := core.Disabled(row)
	editing, draft := ui.NewSignal(false), ui.NewSignal("")
	run := func(action string, fn func()) {
		if off() {
			return
		}
		slog.Debug("mujica: conversation_item "+action, "id", checked.Peek().ID)
		if fn != nil {
			fn()
		}
	}
	rename := func() {
		if off() {
			return
		}
		draft.Set(checked.Peek().Title)
		editing.Set(true)
	}
	return row.Children(func() {
		ui.Show(editing, func() { conversationItemEditor(row, conv, editing, draft, opts.OnRename) }, func() {
			main := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Grow(1), s.MinWidth(0),
				s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius), core.ColorFade,
				s.When(func() bool { return !selected() }, s.Hover(s.Background(k.SurfaceHover)))).Label(title)
			if opts.Draggable {
				main.Drag(ConversationDrag{ID: checked.Peek().ID})
			}
			main.OnClick(func() { run("open", opts.OnOpen) })
			main.OnKey(func(e ui.KeyEvent) bool {
				switch {
				case e.Mods == 0 && e.Key == ui.KeyF2:
					rename()
				case e.Mods == 0 && e.Key == ui.KeyDelete:
					if !e.Repeat {
						run("delete", opts.OnDelete)
					}
				default:
					return false
				}
				return true
			})
			main.Children(func() {
				ui.Show(func() bool { return checked.Get().Pinned }, func() {
					ui.Icon(icons.Must("star")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.AccentText)).Label(core.Msg("conversation_item.pinned"))
				})
				ui.Text(title).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.When(selected, s.TextColor(k.AccentText)))
				ui.Text(func() string { return DateSeparatorWhen(checked.Get().Updated, today()) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.NoShrink(true))
			})
		})
		conversationItemMenu(core.Msg("conversation_item.actions"), func(m *overlay.PopupMenu) {
			m.Item(core.Msg("conversation_item.rename"), overlay.PopupMenuItemOptions{}, func() {
				// The closing menu gives the focus back first.
				ui.Current().Post(rename)
			})
			pin := core.Msg("conversation_item.pin")
			if checked.Peek().Pinned {
				pin = core.Msg("conversation_item.unpin")
			}
			m.Item(pin, overlay.PopupMenuItemOptions{}, func() { run("pin", opts.OnPin) })
			m.Item(core.Msg("conversation_item.export"), overlay.PopupMenuItemOptions{}, func() { run("export", opts.OnExport) })
			m.Separator()
			m.Item(core.Msg("conversation_item.delete"), overlay.PopupMenuItemOptions{}, func() { run("delete", opts.OnDelete) })
		})
	})
}

// conversationItemEditor edits the title in place; Escape cancels.
func conversationItemEditor(root ui.Element, conv *ui.Signal[ChatConversation], editing *ui.Signal[bool], draft *ui.Signal[string], onRename func(string)) {
	k := core.Tokens()
	d := core.Density()
	in := ui.TextInputBase(draft)
	in.Style(s.Grow(1), s.MinHeight(d.ControlHeight()-4), s.Padding(0, d.Unit()*2), s.Radius(theme.ControlRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText)).
		Label(core.Msg("conversation_item.rename")).AutoFocus()
	in.OnSubmit(func() {
		v := conv.Peek()
		t := strings.TrimSpace(draft.Peek())
		changed := t != "" && t != v.Title
		editing.Set(false)
		slog.Debug("mujica: conversation_item rename", "id", v.ID, "changed", changed)
		if changed {
			v.Title = t
			conv.Set(v)
			root.SetChanged()
			if onRename != nil {
				onRename(t)
			}
		}
	})
	// Disabling takes the focus and ends the rename.
	off := core.Disabled(root)
	in.OnFocus(func(on bool) {
		if !on && off() {
			editing.Set(false)
		}
	})
	in.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyEscape {
			return false
		}
		editing.Set(false)
		return true
	})
}

// conversationItemMenu is a borderless ellipsis button opening a menu.
func conversationItemMenu(label string, build func(m *overlay.PopupMenu)) ui.Element {
	open := ui.NewSignal(false)
	b := core.IconAction(icons.Must("ellipsis"), label, func() { open.Set(true) })
	b.Role(ui.RoleMenuButton).Style(s.NoShrink(true))
	b.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyDown {
			return false
		}
		open.Set(true)
		return true
	})
	overlay.PopupMenuOpen(b, open, build)
	return b
}
