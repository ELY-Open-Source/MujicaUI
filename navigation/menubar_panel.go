package navigation

import (
	"runtime"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// menubarPart is what makes a row anew when it changes.
type menubarPart struct {
	id   string
	kind MenubarItemKind
	sub  bool
}

// menubarParts keys separators by their count, as they have no ID.
func menubarParts(items []MenubarItem) []menubarPart {
	parts, rules := make([]menubarPart, len(items)), 0
	for i, it := range items {
		parts[i] = menubarPart{it.ID, it.Kind, it.Items != nil}
		if it.Kind == MenubarSeparator {
			parts[i] = menubarPart{id: strconv.Itoa(rules), kind: it.Kind}
			rules++
		}
	}
	return parts
}

// panel fills a panel of the menu id, top or a submenu, and returns what finds its first enabled row, invalid for none.
func (m *menubar) panel(parts *ui.MenuParts, panel ui.Element, id string, top bool, items func() []MenubarItem) func() ui.Element {
	u, size := core.Density().Unit(), m.c.Size()
	// Long menus scroll within the window instead of running off it.
	panel.FocusRing(false).Style(core.OverlayStyle(), s.Padding(u), s.MinWidth(200), s.Overflow(s.Scroll), s.Align(s.Stretch),
		s.MaxHeight(func() float32 { return size.Get().Height - 8 }))
	var subs []*ui.MenuParts
	rows := map[string]ui.Element{}
	body := ui.Column().TabStop(false).FocusRing(false)
	body.Children(func() {
		ui.For(func() []menubarPart { return menubarParts(items()) }, func(p menubarPart) menubarPart { return p }, func(p menubarPart) {
			if p.kind == MenubarSeparator {
				parts.Separator().Style(s.Height(1), s.Margin(u, u*2), s.NoShrink(true), s.Background(core.Tokens().Border))
				return
			}
			it := func() MenubarItem {
				for _, it := range items() {
					if it.ID == p.id && it.Kind == p.kind {
						return it
					}
				}
				return MenubarItem{}
			}
			var row ui.Element
			if p.sub {
				sub := parts.Submenu()
				subs = append(subs, sub)
				row = m.submenu(sub, id, func() []MenubarItem { return it().Items })
			} else {
				row = parts.Item().OnClick(func() { m.choose(p.id) }).OnHover(func(bool) {})
				// MyGo's hover also takes rows that scroll under the pointer.
				row.OnPointerMove(func(float32, float32) {
					if row.Focused() || ui.Untrack(it).Disabled {
						return
					}
					for _, sub := range subs {
						sub.Close()
					}
					row.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
				})
			}
			menubarRow(row, it, p)
			rows[p.id] = row
		})
	})
	panel.OnFocus(func(on bool) {
		if !on {
			return
		}
		m.c.Post(func() {
			if panel.Focused() {
				body.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
			}
		})
	})
	keepKeys(panel, func() ui.Element { return panel })
	panel.OnKey(func(e ui.KeyEvent) bool {
		onSub := slices.ContainsFunc(subs, func(sub *ui.MenuParts) bool { return sub.Trigger.Focused() })
		switch {
		case e.Mods != 0:
			return false
		case e.Key == ui.KeyRight && !onSub:
			m.step(id, 1)
		case e.Key == ui.KeyLeft && top:
			m.step(id, -1)
		default:
			return false
		}
		return true
	})
	body.OnKey(func(e ui.KeyEvent) bool {
		if e.Key == ui.KeyTab && e.Mods&^ui.Shift == 0 {
			// MyGo's menu keeps Tab: out of the panel, the key goes on from the title.
			m.titles[id].Focus()
			body.Remove()
			m.opens[id].Set(false)
		}
		return false
	})
	return func() ui.Element {
		all := ui.Untrack(items)
		i := slices.IndexFunc(all, func(it MenubarItem) bool { return it.Kind != MenubarSeparator && !it.Disabled })
		if i < 0 {
			return ui.Element{}
		}
		return rows[all[i].ID]
	}
}

// submenu makes the item opening sub; a click goes into it.
func (m *menubar) submenu(sub *ui.MenuParts, id string, items func() []MenubarItem) ui.Element {
	var first func() ui.Element
	u, open := core.Density().Unit(), ui.NewSignal(false)
	sub.Popup(func(panel ui.Element) {
		first = m.panel(sub, panel, id, false, items)
		// Its first item stands beside the item opening it.
		panel.Style(s.Translate(0, -u))
		ui.Watch(m.opens[id].Get, func(on, _ bool) { open.Set(on) })
		ui.OnCleanup(func() { open.Set(false) })
		// MyGo leaves the keys to the item opening it, as the pointer did.
		ui.Watch(sub.Trigger.Focused, func(on, _ bool) {
			if on {
				panel.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
			}
		})
	}, ui.Placement{Side: ui.SideRight, Offset: u - 1})
	return sub.Trigger.Style(s.When(open, s.Background(core.Tokens().Selection))).OnClick(func() {
		// The click made the submenu, which shows once applied.
		ui.Flush()
		first().Focus(ui.FocusOptions{NoRing: true})
	})
}

// menubarRow fills row with an item.
func menubarRow(row ui.Element, it func() MenubarItem, p menubarPart) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	checked := ui.NewMemo(func() bool { return it().Checked })
	row.FocusRing(false).Label(func() string { return it().Label }).Disabled(func() bool { return it().Disabled }).
		Style(s.Gap(u*2), s.MinHeight(d.ControlHeight()-4), s.Padding(0, u*2), s.NoShrink(true), s.Radius(theme.ControlRadius),
			s.TextColor(k.Text), s.Focused(s.Background(k.Selection)), core.Ease())
	switch p.kind {
	case MenubarCheck:
		row.Role(ui.RoleMenuItemCheckBox).Checked(checked)
	case MenubarRadio:
		row.Role(ui.RoleMenuItemRadio).Checked(checked)
	}
	row.Children(func() {
		mark := ui.Box().Style(s.Size(16, 16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.TextColor(k.AccentText)).Role(ui.RoleNone)
		switch p.kind {
		case MenubarCheck:
			mark.Children(func() { ui.Show(checked, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14)) }) })
		case MenubarRadio:
			mark.Draw(func(p *ui.Painter, r ui.Rect) {
				if checked.Peek() {
					p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, 8), k.AccentText)
				}
			})
			ui.Effect(func() {
				checked.Get()
				mark.Repaint()
			})
		}
		ui.Text(func() string { return it().Label }).Style(s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.MinWidth(u*6))
		ui.Show(func() bool { return it().Shortcut.Key != 0 }, func() {
			ui.Text(func() string {
				if sc := it().Shortcut; sc.Key != 0 {
					return MenubarShortcutText(sc)
				}
				return ""
			}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
		if p.sub {
			ui.Icon(icons.Must("chevron-right")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		}
	})
}

var menubarKeyNames = map[ui.Key]string{
	ui.KeyEnter: "Enter", ui.KeyEscape: "Esc", ui.KeyBackspace: "Backspace", ui.KeyTab: "Tab", ui.KeySpace: "Space",
	ui.KeyDelete: "Del", ui.KeyHome: "Home", ui.KeyEnd: "End", ui.KeyPageUp: "PgUp", ui.KeyPageDown: "PgDn",
	ui.KeyLeft: "←", ui.KeyRight: "→", ui.KeyUp: "↑", ui.KeyDown: "↓", ui.KeyMinus: "-", ui.KeyEqual: "=",
	ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'",
	ui.KeyF1: "F1", ui.KeyF2: "F2", ui.KeyF3: "F3", ui.KeyF4: "F4", ui.KeyF5: "F5", ui.KeyF6: "F6",
	ui.KeyF7: "F7", ui.KeyF8: "F8", ui.KeyF9: "F9", ui.KeyF10: "F10", ui.KeyF11: "F11", ui.KeyF12: "F12",
	ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\", ui.KeyBackquote: "`",
}

// MenubarShortcutText spells a shortcut the platform's way: ⌘S on macOS, Ctrl+S elsewhere.
func MenubarShortcutText(s MenubarShortcut) string {
	key, ok := menubarKeyNames[s.Key]
	switch {
	case ok:
	case s.Key >= ui.KeyA && s.Key <= ui.KeyZ:
		key = string(rune('A' + s.Key - ui.KeyA))
	case s.Key >= ui.Key0 && s.Key <= ui.Key9:
		key = string(rune('0' + s.Key - ui.Key0))
	default:
		panic("mujica: MenubarShortcut key has no name")
	}
	mac := runtime.GOOS == "darwin"
	var parts []string
	for _, m := range []struct {
		mod       ui.Modifiers
		mac, name string
	}{{ui.Ctrl, "⌃", "Ctrl"}, {ui.Alt, "⌥", "Alt"}, {ui.Shift, "⇧", "Shift"}, {ui.Super, "⌘", "Win"}} {
		if s.Mods&m.mod != 0 {
			if mac {
				parts = append(parts, m.mac)
			} else {
				parts = append(parts, m.name)
			}
		}
	}
	if mac {
		return strings.Join(parts, "") + key
	}
	return strings.Join(append(parts, key), "+")
}
