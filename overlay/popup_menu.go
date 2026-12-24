package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PopupMenuItemOptions configure one item of a PopupMenu.
type PopupMenuItemOptions struct {
	// Disabled follows.
	Disabled func() bool
	// KeepOpen keeps the menu open after the item is chosen.
	KeepOpen bool
}

// PopupMenu builds the items of a DropdownMenu, SplitButton or ContextMenu at each opening.
type PopupMenu struct {
	parts *ui.MenuParts
	rows  []popupMenuRow
}

type popupMenuRow struct {
	el       ui.Element
	disabled func() bool
}

// Item adds an item; choosing it closes the menu, unless KeepOpen, and runs onClick.
func (m *PopupMenu) Item[L ui.StringValue](label L, opts PopupMenuItemOptions, onClick func()) ui.Element {
	text := core.Str(label)
	need(onClick != nil, named("PopupMenu Item", ui.Untrack(text)), "onClick")
	it := m.row(m.parts.Item(), text, opts, nil, nil)
	return it.OnClick(func() {
		slog.Debug("mujica: popup_menu choose", "item", ui.Untrack(text))
		onClick()
	})
}

// Check adds an item toggling checked; its OnChange runs as the user does.
func (m *PopupMenu) Check[L ui.StringValue](label L, checked *ui.Signal[bool], opts PopupMenuItemOptions) ui.Element {
	text := core.Str(label)
	need(checked != nil, named("PopupMenu Check", ui.Untrack(text)), "checked signal")
	it := m.row(m.parts.CheckItem(checked), text, opts, checked, nil)
	return it.OnClick(func() {
		slog.Debug("mujica: popup_menu check", "item", ui.Untrack(text), "checked", checked.Peek())
		it.SetChanged()
	})
}

// Submenu adds an item opening a nested menu that build fills.
func (m *PopupMenu) Submenu[L ui.StringValue](label L, opts PopupMenuItemOptions, build func(m *PopupMenu)) ui.Element {
	if build == nil {
		panic("mujica: PopupMenu Submenu needs a build function")
	}
	c, u, sub, open := ui.Current(), core.Density().Unit(), m.parts.Submenu(), ui.NewSignal(false)
	sub.Popup(func(panel ui.Element) {
		shift := ui.NewSignal[float32](0)
		ui.Watch(panel.Size().Get, func(size, _ ui.Size) {
			open.Set(true)
			// With no room on either side, MyGo lets it out of the window; it covers the menu instead.
			if x := panel.LayoutBounds().X; size.Width > 0 && (x < 4 || x+size.Width > c.Size().Peek().Width-4) {
				shift.Set(4 - x)
			}
		})
		ui.OnCleanup(func() { open.Set(false) })
		// Its first item stands beside the item opening it.
		panel.Style(popupMenuPanel(), s.MinWidth(PopoverWide(180)), s.MaxHeight(within8()), s.X(shift), s.Y(theme.BorderWidth-u))
		build(&PopupMenu{parts: sub})
	}, ui.Placement{Side: ui.SideRight, Offset: u + theme.BorderWidth})
	return m.row(sub.Trigger, core.Str(label), opts, nil, open)
}

// Group adds a captioned group of items, separated from what comes before.
func (m *PopupMenu) Group[L ui.StringValue](label L, fn func()) {
	u, text := core.Density().Unit(), core.Str(label)
	need(fn != nil, named("PopupMenu Group", ui.Untrack(text)), "fn")
	if len(m.rows) > 0 {
		m.Separator()
	}
	showText(text, s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Palette.TextMuted), s.Padding(u, u*3, u/2, u*3+16+u*2), s.NoShrink(true))
	fn()
}

// Separator adds a line between items.
func (m *PopupMenu) Separator() {
	u := core.Density().Unit()
	m.parts.Separator().Style(s.Height(theme.BorderWidth), s.Margin(u, u*2), s.Background(core.Tokens().Border), s.NoShrink(true))
}

// row styles and fills an item; checked and sub, the state of its submenu, may be nil.
func (m *PopupMenu) row(it ui.Element, text func() string, opts PopupMenuItemOptions, checked, sub *ui.Signal[bool]) ui.Element {
	d, disabled := core.Density(), optional(opts.Disabled)
	u, bar := d.Unit(), core.Tokens().AccentText
	lit := func() bool { return it.Focused() || sub != nil && sub.Get() }
	it.Label(text).Disabled(disabled).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.MinHeight(max(theme.MinHitSize, d.ControlHeight()-4)),
		s.Padding(0, u*3), s.Gap(u*2), s.Radius(theme.ControlRadius), s.TextColor(s.Palette.Text), s.NoShrink(true), s.When(lit, s.Background(core.Tokens().Selection)))
	it.Draw(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(lit) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + 4, W: 2, H: r.H - 8}, bar, 1)
		}
	})
	ui.Effect(func() {
		lit()
		it.Repaint()
	})
	if opts.KeepOpen {
		it.KeepOpen()
	}
	it.Children(func() {
		ui.Box().Style(s.Size(16, 16), s.NoShrink(true)).Children(func() {
			if checked != nil {
				ui.Show(checked, func() { ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.TextColor(bar)) })
			}
		})
		ui.Text(text).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1))
		if sub != nil {
			ui.Icon(icons.Must("chevron-right")).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
	m.rows = append(m.rows, popupMenuRow{it, disabled})
	return it
}

// PopupMenuOpen shows the menu build fills below anchor while open is true; anchor's own handlers open it.
func PopupMenuOpen(anchor ui.Element, open *ui.Signal[bool], build func(m *PopupMenu)) {
	need(anchor.Valid(), "PopupMenuOpen", "anchor")
	need(open != nil, "PopupMenuOpen", "open signal")
	need(build != nil, "PopupMenuOpen", "build")
	core.CloseBlocked(anchor, open, nil, func() {
		// The menu hangs on a box over anchor, as MyGo's menu takes the clicks and keys of its trigger.
		var over ui.Element
		anchor.Children(func() {
			over = ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).PassThrough(true).AccessHidden(true).FocusRing(false)
		})
		ui.OnCleanup(over.Remove)
		parts := over.MenuBase(open)
		over.TabStop(false)
		popupMenu(parts, open, func() float32 { return anchor.LayoutBounds().W }, build)
	})
}

// popupMenu shows the menu of parts, at least as wide as wide.
func popupMenu(parts *ui.MenuParts, open *ui.Signal[bool], wide func() float32, build func(m *PopupMenu)) {
	c, trigger, offset := ui.Current(), parts.Trigger, float32(4)
	if wide == nil {
		// The pointer covers its first DIP.
		offset++
	}
	core.OverlaySite(open)
	watchClose("popup_menu", open)
	parts.Popup(func(panel ui.Element) {
		m, height := &PopupMenu{parts: parts}, within8()
		if wide != nil {
			panel.Style(s.MinWidth(PopoverWide(min(360, max(wide(), 200)))))
			height = PopoverRoom(trigger)
		} else {
			panel.Style(s.MinWidth(PopoverWide(200)))
		}
		panel.FocusRing(false).Style(popupMenuPanel(), s.MaxHeight(height))
		// The key that opened the menu, still held, chooses nothing.
		held := true
		panel.OnKey(func(k ui.KeyEvent) bool {
			held = held && k.Repeat
			return held && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace)
		})
		panel.OnFocus(func(on bool) {
			if !on {
				return
			}
			// MyGo gives the panel the focus for a menu the pointer opened.
			c.Post(func() {
				if !panel.Valid() || !panel.Focused() {
					return
				}
				for _, r := range m.rows {
					if r.el.Valid() && !ui.Untrack(r.disabled) {
						r.el.Focus()
						return
					}
				}
			})
		})
		build(m)
	}, ui.Placement{Offset: offset, SwallowOutside: true})
}

// popupMenuPanel is the look of every level; its padding leaves room for the items' focus rings.
func popupMenuPanel() s.Attr {
	return s.Of(core.OverlayStyle(), s.Padding(core.Density().Unit()+theme.FocusGap+theme.FocusWidth), s.Align(s.Stretch), s.Overflow(s.Scroll), s.MaxWidth(PopoverWide(360)))
}

// within8 is the window's height less the margins of a popup.
func within8() func() float32 {
	size := ui.Current().Size()
	return func() float32 { return size.Get().Height - 8 }
}

// openColor keeps a trigger in the color of a press while its menu shows.
func openColor(open *ui.Signal[bool], v input.ButtonVariant) s.Attr {
	k := core.Tokens()
	bg := k.Selection
	if v == input.Primary {
		bg = k.AccentPressed
	}
	return s.When(open, s.Background(bg), s.Hover(s.Background(bg)))
}

// popupMenuTrigger styles a menu trigger button with a trailing chevron.
func popupMenuTrigger(b ui.Element, text func() string, icon *ui.SVG, open *ui.Signal[bool]) {
	d := core.Density()
	u := d.Unit()
	b.Style(s.MinHeight(d.ControlHeight()), s.MinWidth(theme.MinHitSize), s.Padding(0, u*3, 0, u*4), s.Gap(u*2), s.Radius(theme.ControlRadius),
		input.ButtonColors(core.Tokens(), input.Secondary, true), openColor(open, input.Secondary))
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(16, 16))
		}
		showText(text, s.SingleLine(true))
		ui.Icon(icons.Must("chevron-down")).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted))
	})
}

// checkVariant panics unless v is one a SplitButton has.
func checkVariant(v input.ButtonVariant) {
	if v != input.Primary && v != input.Secondary {
		panic(fmt.Sprintf("mujica: SplitButton Variant %d must be Primary or Secondary", v))
	}
}
