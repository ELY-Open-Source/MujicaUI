package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Account is a signed-in account a user can switch to.
type Account struct {
	ID, Name, Email string
	Avatar          *ui.Bitmap
}

// AccountSwitcherOptions configure an AccountSwitcher.
type AccountSwitcherOptions struct {
	// OnAdd runs as the user asks to sign in another account.
	OnAdd func()
}

// AccountSwitcher offers account switching and an addition action.
func AccountSwitcher[V ui.ListValue[Account]](current *ui.Signal[string], accounts V, opts AccountSwitcherOptions) ui.Element {
	if current == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "AccountSwitcher", "current signal"))
	}
	if core.IsNil(accounts) {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "AccountSwitcher", "accounts"))
	}
	read := core.List[Account](accounts)
	id := func(a Account) string { return a.ID }
	items := ui.NewMemoFunc(func() []Account {
		all := read()
		for _, a := range all {
			if a.ID == "" || a.Name == "" {
				panic("mujica: Account needs an ID and a Name")
			}
		}
		core.Unique(all, id, "mujica: AccountSwitcher")
		return all
	}, nil)
	cur := ui.NewMemo(func() Account {
		want := current.Get()
		for _, a := range items.Get() {
			if a.ID == want {
				return a
			}
		}
		panic(fmt.Sprintf("mujica: AccountSwitcher current %q is not an account", want))
	})
	menu, large := ui.NewSignal(false), ui.NewSignal(false)
	b := accountTrigger(func() string { return cur.Get().Name }, func() string { return cur.Get().Email },
		func() *ui.Bitmap { return cur.Get().Avatar })
	open := func() {
		if len(items.Get()) > 8 {
			large.Set(true)
		} else {
			menu.Set(true)
		}
	}
	b.OnClick(open).OnShortcut(0, ui.KeyDown, open)
	pick := func(to string) {
		if to != current.Peek() {
			current.Set(to)
			b.SetChanged()
			slog.Debug("mujica: account_switcher switched")
		}
	}
	add := func() {
		slog.Debug("mujica: account_switcher add")
		if opts.OnAdd != nil {
			opts.OnAdd()
		}
	}
	overlay.PopupMenuOpen(b, menu, func(m *overlay.PopupMenu) {
		m.Group(core.Msg("account_switcher.accounts"), func() {
			ui.For(items.Get, id, func(a Account) {
				label := a.Name
				if a.Email != "" {
					label += " · " + a.Email
				}
				on := ui.NewSignal(a.ID == current.Peek())
				ui.Watch(current.Get, func(v, _ string) { on.Set(a.ID == v) })
				m.Check(label, on, overlay.PopupMenuItemOptions{}).OnChange(func() { pick(a.ID) })
			})
		})
		m.Separator()
		m.Item(core.Msg("account_switcher.add"), overlay.PopupMenuItemOptions{}, add)
	})
	core.CloseBlocked(b, large, nil, func() {
		overlay.Popover(b, large, overlay.PopoverOptions{Label: core.Msg("account_switcher.accounts"), Width: 320}, func() {
			accountSwitcherLarge(items.Get, current, func(to string) {
				large.Set(false)
				pick(to)
			}, func() {
				large.Set(false)
				add()
			})
		})
	})
	return b
}

func accountSwitcherLarge(items func() []Account, current *ui.Signal[string], pick func(id string), add func()) {
	cursor := ui.NewSignal("")
	list := ui.List(items, func(a Account) string { return a.ID }, func(a Account, _ ui.ListRow) {
		row := workspaceRow(Workspace{ID: a.ID, Name: a.Name, Detail: a.Email},
			func() bool { return current.Get() == a.ID }, func() bool { return cursor.Get() == a.ID })
		row.OnClick(func() { pick(a.ID) })
		row.OnFocus(func(on bool) {
			if on {
				cursor.Set(a.ID)
			}
		})
	})
	list.Select(cursor).RowLabel(func(a Account) string { return a.Name })
	list.OnActivate(func(a Account) { pick(a.ID) })
	list.Style(s.Height(280), s.MinHeight(0), s.Radius(theme.ControlRadius)).Label(core.Msg("account_switcher.accounts")).AutoFocus()
	list.OnChange(func() { list.Focus() })
	input.Button(core.Msg("account_switcher.add"), add, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
}

// accountTrigger displays an avatar, name and detail.
func accountTrigger(name, detail func() string, avatar func() *ui.Bitmap) ui.Element {
	k, d := core.Tokens(), core.Density()
	b := ui.ButtonBase().Role(ui.RoleMenuButton).Label(name).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
		s.MinHeight(d.ControlHeight()+d.Unit()*2), s.Padding(d.Unit(), d.Unit()*3, d.Unit(), d.Unit()*2), s.Gap(d.Unit()*2),
		s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)), core.ColorFade)
	return b.Children(func() {
		display.Avatar(name, display.AvatarOptions{Image: avatar, Size: 28})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(name).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"))
			ui.Show(func() bool { return detail() != "" }, func() {
				ui.Text(detail).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.Ellipsis("…"))
			})
		})
		ui.Icon(icons.Must("chevron-down")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
	})
}
