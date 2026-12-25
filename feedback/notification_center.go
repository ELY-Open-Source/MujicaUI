package feedback

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Notification is one in-app message. The caller owns and persists the list.
type Notification struct {
	// ID is required and unique within the list.
	ID    string
	Title string
	Body  string
	// Time shows as given, as "5 min ago".
	Time string
	Read bool
	// Action labels a button; empty shows none.
	Action string
}

// NotificationCenterOptions configure a NotificationCenter. Its funcs run after the list changed; OnChange hears every edit.
type NotificationCenterOptions struct {
	// Title uses the built-in "Notifications" when empty.
	Title string
	// OnAction runs as a notification's action button is clicked.
	OnAction func(id string)
	// OnToggle runs as a Read state is switched; OnOpen as an unread one is clicked, now read.
	OnToggle func(id string)
	OnOpen   func(id string)
	OnRemove func(id string)
	// OnMarkAllRead and OnClearAll report the header buttons.
	OnMarkAllRead func()
	OnClearAll    func()
}

// NotificationCenter lists items and edits them: read, unread, remove, clear.
func NotificationCenter(items *ui.Signal[[]Notification], opts NotificationCenterOptions) ui.Element {
	if items == nil {
		panic("mujica: NotificationCenter needs items")
	}
	list := ui.NewMemoFunc(func() []Notification {
		all := items.Get()
		seen := map[string]bool{}
		for _, n := range all {
			if n.ID == "" || seen[n.ID] {
				panic(fmt.Sprintf("mujica: notification ID %q empty or repeated", n.ID))
			}
			seen[n.ID] = true
		}
		return all
	}, nil)
	unread := ui.NewMemo(func() int {
		count := 0
		for _, n := range list.Get() {
			if !n.Read {
				count++
			}
		}
		return count
	})
	k := core.Tokens()
	u := core.Density().Unit()
	title := cmp.Or(opts.Title, core.Msg("notification_center.title"))
	unreadText := core.Msg("notification_center.unread")
	empty, hint := core.Msg("notification_center.empty"), core.Msg("notification_center.empty_hint")
	panel := ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Radius(theme.CardRadius), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(title)
	edit := func(next []Notification) {
		items.Set(next)
		panel.SetChanged()
	}
	// change edits the notification with id and reports whether it was there.
	change := func(id string, fn func(n *Notification)) {
		next := slices.Clone(items.Peek())
		if i := slices.IndexFunc(next, func(n Notification) bool { return n.ID == id }); i >= 0 {
			fn(&next[i])
			edit(next)
		}
	}
	report := func(fn func(string), id string) {
		if fn != nil {
			fn(id)
		}
	}
	remove := func(id string) {
		next := slices.DeleteFunc(slices.Clone(items.Peek()), func(n Notification) bool { return n.ID == id })
		slog.Debug("mujica: notification_center removed", "id", id)
		edit(next)
		report(opts.OnRemove, id)
	}
	header := func(text string, off func() bool, click func()) {
		var b ui.Element
		b = input.Button(text, func() {
			if !off() {
				click()
			}
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		// A focused button only looks off: Disabled drops focus.
		held := func() bool { return off() && b.Focused() }
		b.Disabled(func() bool { return off() && !b.Focused() }).AccessDisabled(off).
			Style(s.When(held, s.Opacity(0.5), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent))))
	}
	return panel.Children(func() {
		// Wraps so title and actions stay whole when text is enlarged.
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(u*2), s.Padding(u*3, u*3, u*3, u*4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
				ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.SingleLine(true))
				ui.Show(func() bool { return unread.Get() > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf(unreadText, unread.Get()) }).
						Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.AccentText), s.SingleLine(true))
				})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
				header(core.Msg("notification_center.mark_all_read"), func() bool { return unread.Get() == 0 }, func() {
					count := unread.Peek()
					next := slices.Clone(items.Peek())
					for i := range next {
						next[i].Read = true
					}
					slog.Debug("mujica: notification_center mark all read", "count", count)
					edit(next)
					if opts.OnMarkAllRead != nil {
						opts.OnMarkAllRead()
					}
				})
				header(core.Msg("notification_center.clear_all"), func() bool { return len(list.Get()) == 0 }, func() {
					slog.Debug("mujica: notification_center clear all", "count", len(items.Peek()))
					edit([]Notification{})
					if opts.OnClearAll != nil {
						opts.OnClearAll()
					}
				})
			})
		})
		// Ornament hairline under the panel title.
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(k.Ornament)).Role(ui.RoleNone)
		ui.Show(func() bool { return len(list.Get()) == 0 }, func() {
			EmptyState(EmptyStateOptions{Title: empty, Description: hint, Icon: icons.Must("bell")})
		}, func() {
			scroll := ui.ScrollView().Style(s.Shrink(1), s.Width(s.Fill)).Role(ui.RoleList).FocusGroup(ui.Vertical | ui.Horizontal)
			scroll.Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border})
			scroll.Children(func() {
				// Rows go by ID, so an edit keeps the row and its focus.
				ids := ui.NewMemoFunc(func() []string {
					all := list.Get()
					out := make([]string, len(all))
					for i, n := range all {
						out[i] = n.ID
					}
					return out
				}, slices.Equal)
				ui.For(ids.Get, func(id string) string { return id }, func(id string) {
					var last Notification
					now := ui.NewMemo(func() Notification {
						all := list.Get()
						if i := slices.IndexFunc(all, func(n Notification) bool { return n.ID == id }); i >= 0 {
							last = all[i]
						}
						return last
					})
					notificationRow(now, notificationActs{
						open: func() {
							if !now.Peek().Read {
								slog.Debug("mujica: notification_center opened", "id", id)
								change(id, func(n *Notification) { n.Read = true })
								report(opts.OnOpen, id)
							}
						},
						action: func() {
							slog.Debug("mujica: notification_center action", "id", id)
							report(opts.OnAction, id)
						},
						toggle: func() {
							slog.Debug("mujica: notification_center toggled", "id", id, "read", !now.Peek().Read)
							change(id, func(n *Notification) { n.Read = !n.Read })
							report(opts.OnToggle, id)
						},
						remove: func() { remove(id) },
					})
				})
			})
		})
	})
}

// notificationActs are what a row's controls do.
type notificationActs struct{ open, action, toggle, remove func() }

func notificationRow(n *ui.Memo[Notification], acts notificationActs) {
	k, u := core.Tokens(), core.Density().Unit()
	read := ui.NewMemo(func() bool { return n.Get().Read })
	mark, unmarkText, markText := core.Msg("notification_center.unread_mark"), core.Msg("notification_center.mark_unread"), core.Msg("notification_center.mark_read")
	row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(u*2), s.Padding(u*3, u*3, u*3, u*2), s.Hover(s.Background(k.SurfaceHover))).
		Role(ui.RoleListItem)
	row.OnShortcut(0, ui.KeyDelete, acts.remove)
	row.OnShortcut(0, ui.KeyBackspace, acts.remove)
	row.Children(func() {
		// Unread mark: a diamond and bold title, not color alone.
		diamond := ui.Box().Style(s.Size(12, 20), s.Shrink(0)).Role(ui.RoleNone)
		diamond.Draw(func(p *ui.Painter, r ui.Rect) {
			if !read.Peek() {
				p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, 8), k.AccentText)
			}
		})
		ui.Effect(func() {
			read.Get()
			diamond.Repaint()
		})
		open := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.Grow(1), s.Shrink(1), s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start),
			s.Gap(u), s.Radius(theme.ControlRadius)).OnClick(acts.open)
		open.Label(func() string {
			if read.Get() {
				return n.Get().Title
			}
			return mark + ": " + n.Get().Title
		})
		open.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(u*2)).Children(func() {
				ui.Text(func() string { return n.Get().Title }).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1), s.FontWeight(func() s.Weight {
					if read.Get() {
						return s.Regular
					}
					return s.Bold
				}))
				ui.Show(func() bool { return n.Get().Time != "" }, func() {
					ui.Text(func() string { return n.Get().Time }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
				})
			})
			ui.Show(func() bool { return n.Get().Body != "" }, func() {
				ui.Text(func() string { return n.Get().Body }).Style(s.TextColor(k.TextMuted), s.LineHeight(theme.LineHeight))
			})
		})
		ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() string { return n.Get().Action }, func(label string) {
				if label != "" {
					input.Button(label, acts.action, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Outline }})
				}
			})
			toggle := func() string {
				if read.Get() {
					return unmarkText
				}
				return markText
			}
			icon := func() *ui.SVG {
				if read.Get() {
					return icons.Must("circle")
				}
				return icons.Must("check")
			}
			tall := s.MinHeight(core.Density().ControlHeight())
			core.IconAction(icon, toggle, acts.toggle).Style(tall).Tooltip(toggle)
			clearText := core.Msg("notification_center.clear")
			core.IconAction(icons.Must("x"), clearText, acts.remove).Style(tall).Tooltip(clearText)
		})
	})
}
