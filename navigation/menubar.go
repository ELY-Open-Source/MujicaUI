package navigation

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MenubarItemKind is what a menu item does.
type MenubarItemKind int

const (
	// MenubarAction runs a command.
	MenubarAction MenubarItemKind = iota
	// MenubarCheck toggles a setting the caller keeps in Checked.
	MenubarCheck
	// MenubarRadio picks one of a group; the caller sets Checked on one.
	MenubarRadio
	// MenubarSeparator draws a line between groups of items.
	MenubarSeparator
)

// MenubarShortcut is the key hint shown beside an item; Key zero shows none.
type MenubarShortcut struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// MenubarItem is an item of a menu, or with Items a submenu.
type MenubarItem struct {
	// ID is handed to onChoose and unique in its menu; only separators need none.
	ID       string
	Label    string
	Kind     MenubarItemKind
	Checked  bool
	Disabled bool
	// Shortcut is only shown; handle the key with ui.Shortcut.
	Shortcut MenubarShortcut
	Items    []MenubarItem
}

// MenubarMenu is a title of the bar and the menu it opens; ID is unique in the bar.
type MenubarMenu struct {
	ID    string
	Label string
	Items []MenubarItem
}

// MenubarOptions configure a Menubar.
type MenubarOptions struct {
	// Label names the bar; empty uses the built-in name.
	Label string
}

// menubar is what the titles of a Menubar share.
type menubar struct {
	c      *ui.Context
	ids    func() []string
	titles map[string]ui.Element
	opens  map[string]*ui.Signal[bool]
	choose func(id string)
	// first makes the next menu open on its first item.
	first bool
}

// Menubar is an in-window menu bar drawn by MujicaUI, with submenus and full keyboard control; onChoose gets the ID of the chosen item.
func Menubar[V ui.ListValue[MenubarMenu]](menus V, onChoose func(id string), opts MenubarOptions) ui.Element {
	name := titled("Menubar", opts.Label)
	list := followed[MenubarMenu](menus, name, "menus", "mujica: Menubar needs menus")
	if onChoose == nil {
		panic(name + " requires non-nil onChoose")
	}
	id := func(m MenubarMenu) string { return m.ID }
	of := byID(list, id, name, func(m MenubarMenu) {
		if m.Label == "" {
			panic("mujica: MenubarMenu needs a Label")
		}
		menubarCheck(m.Items, name)
	})
	label := opts.Label
	if label == "" {
		label = core.Msg("menubar.label")
	}
	k, u := core.Tokens(), core.Density().Unit()
	m := &menubar{c: ui.Current(), ids: idsOf(list, id), titles: map[string]ui.Element{}, opens: map[string]*ui.Signal[bool]{}, choose: func(id string) {
		slog.Debug("mujica: menubar choose", "id", id)
		onChoose(id)
	}}
	return ui.Row().Style(s.Gap(u*0.5), s.Padding(u), s.Background(k.Surface)).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(label).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, k.Border, 0)
		}).
		Children(func() {
			ui.For(func() []string {
				of.Get()
				return m.ids()
			}, self, func(id string) { m.title(id, func() MenubarMenu { return of.Get()[id] }) })
		})
}

// menubarCheck panics on items that cannot work.
func menubarCheck(items []MenubarItem, name string) {
	var chosen []MenubarItem
	for _, it := range items {
		if it.Kind == MenubarSeparator {
			continue
		}
		if it.Label == "" {
			panic("mujica: MenubarItem needs a Label")
		}
		if it.Items != nil && it.Kind != MenubarAction {
			panic("mujica: a submenu item must be of kind MenubarAction")
		}
		if it.ID == "" {
			panic("mujica: MenubarItem " + it.Label + " needs an ID")
		}
		menubarCheck(it.Items, name)
		chosen = append(chosen, it)
	}
	core.Unique(chosen, func(it MenubarItem) string { return it.ID }, name)
}

func (m *menubar) title(id string, menu func() MenubarMenu) {
	k, d, open := core.Tokens(), core.Density(), ui.NewSignal(false)
	label := func() string { return menu().Label }
	parts := ui.MenuBase(open)
	t := parts.Trigger.Label(label).Style(s.MinHeight(d.ControlHeight()-4), s.Padding(0, d.Unit()*3), s.Radius(theme.ControlRadius),
		s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)), s.When(open, steady(s.Background(k.Selection))), core.Ease())
	m.titles[id], m.opens[id] = t, open
	ui.OnCleanup(func() {
		delete(m.titles, id)
		delete(m.opens, id)
	})
	t.OnHover(func(in bool) {
		if at := m.shown(); in && at != "" && at != id {
			m.open(id, false)
		}
	}).OnKey(func(e ui.KeyEvent) bool {
		// MyGo's Up opens on the last item.
		if e.Mods != 0 || e.Key != ui.KeyUp || open.Peek() {
			return false
		}
		m.open(id, true)
		return true
	}).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	ui.Watch(open.Get, func(on, was bool) {
		if on != was {
			slog.Debug("mujica: menubar menu", "menu", ui.Untrack(label), "open", on)
		}
	})
	core.CloseBlocked(t, open, nil, func() {
		parts.Popup(func(panel ui.Element) {
			first := m.first
			m.first = false
			if into := m.panel(parts, panel, id, true, func() []MenubarItem { return menu().Items }); first {
				into().AutoFocus()
			}
		}, ui.Placement{Offset: 2})
	})
}

// shown returns the ID of the open menu, "" for none.
func (m *menubar) shown() string {
	for id, open := range m.opens {
		if open.Peek() {
			return id
		}
	}
	return ""
}

// open shows the menu id in place of the one shown, on its first item when first.
func (m *menubar) open(id string, first bool) {
	if at := m.shown(); at != "" {
		m.opens[at].Set(false)
		// The menu gives its focus back before the other title takes it.
		ui.Flush()
	}
	m.titles[id].Focus()
	m.first = first
	m.opens[id].Set(true)
}

// step opens the menu by places after id, round, on its first item.
func (m *menubar) step(id string, by int) {
	ids := ui.Untrack(m.ids)
	m.open(ids[(slices.Index(ids, id)+by+len(ids))%len(ids)], true)
}
