package navigation

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// NavigationLink is a page of a NavigationMenu, or with Items a group of pages.
type NavigationLink struct {
	// ID is unique among the links beside it.
	ID    string
	Label string
	// Path is pushed on the router; groups need none.
	Path        string
	Icon        *ui.SVG
	Description string
	Items       []NavigationLink
}

// NavigationMenuOptions configure a NavigationMenu.
type NavigationMenuOptions struct {
	// History shows back and forward buttons for the router.
	History bool
	// Label names the menu for assistive technology.
	Label string
}

// NavigationMenu shows links pushing pages on router; the router's path marks the current one.
func NavigationMenu[V ui.ListValue[NavigationLink]](router *ui.Router, links V, opts NavigationMenuOptions) ui.Element {
	if router == nil {
		panic("mujica: NavigationMenu needs a router")
	}
	name := titled("NavigationMenu", opts.Label)
	list := followed[NavigationLink](links, name, "links", "mujica: NavigationMenu needs links")
	of := byID(list, navigationMenuID, name, func(l NavigationLink) { navigationMenuCheck(l, name) })
	u, label := core.Density().Unit(), opts.Label
	if label == "" {
		label = core.Msg("navigation_menu.label")
	}
	push := func(to string) {
		if from := ui.Untrack(router.Path); to != from {
			slog.Debug("mujica: navigation menu push", "from", from, "to", to)
			router.Push(to)
		}
	}
	return ui.Row().Style(s.Gap(u * 2)).Children(func() {
		if opts.History {
			ui.Row().Style(s.Gap(u)).Children(func() {
				navigationMenuHistory(ui.BackButton(router), core.Msg("navigation_menu.back"))
				navigationMenuHistory(ui.ForwardButton(router), core.Msg("navigation_menu.forward"))
			})
			ui.Box().Style(s.Size(1, 20), s.Background(core.Tokens().Ornament)).Role(ui.RoleNone)
		}
		ui.Row().Style(s.Gap(u)).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(label).Children(func() {
			ui.For(func() []navigationMenuPart {
				of.Get()
				all := list()
				parts := make([]navigationMenuPart, len(all))
				for i, l := range all {
					parts[i] = navigationMenuPart{l.ID, l.Items != nil}
				}
				return parts
			}, func(p navigationMenuPart) string { return p.id }, func(p navigationMenuPart) {
				navigationMenuTop(func() NavigationLink { return of.Get()[p.id] }, p.group, router.Path, push)
			})
		})
	})
}

type navigationMenuPart struct {
	id    string
	group bool
}

func navigationMenuID(l NavigationLink) string { return l.ID }

// navigationMenuCheck panics on links that cannot work.
func navigationMenuCheck(l NavigationLink, name string) {
	if l.Label == "" {
		panic("mujica: NavigationLink needs a Label")
	}
	if l.Items == nil && l.Path == "" {
		panic("mujica: NavigationLink needs a Path or Items")
	}
	core.Unique(l.Items, navigationMenuID, name)
	for _, it := range l.Items {
		navigationMenuCheck(it, name)
	}
}

func navigationMenuHistory(b ui.Element, name string) {
	d := core.Density()
	b.Label(name).Style(s.MinHeight(d.ControlHeight()), s.MinWidth(d.ControlHeight()), s.Radius(theme.ControlRadius), s.Background(core.Tokens().Surface))
}

// navigationMenuActive reports whether l or a link inside it is the page at path.
func navigationMenuActive(l NavigationLink, path string) bool {
	// The root page is current only on itself, not under every path.
	if l.Path != "" && (path == l.Path || l.Path != "/" && strings.HasPrefix(path, strings.TrimSuffix(l.Path, "/")+"/")) {
		return true
	}
	for _, it := range l.Items {
		if navigationMenuActive(it, path) {
			return true
		}
	}
	return false
}

func navigationMenuTop(l func() NavigationLink, group bool, path func() string, push func(string)) {
	k, d, open := core.Tokens(), core.Density(), ui.NewSignal(false)
	u := d.Unit()
	on := ui.NewMemo(func() bool { return navigationMenuActive(l(), path()) })
	b := ui.ButtonBase().Label(func() string { return l().Label })
	b.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*3), s.Gap(u*1.5), s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer),
		s.TextColor(k.TextMuted), s.When(on, s.FontWeight(s.Semibold), s.TextColor(k.Text)),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.When(open, s.Background(k.SurfaceHover), s.TextColor(k.Text)), core.Ease())
	b.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if on.Peek() {
			p.Fill(ui.Rect{X: r.X + u*3, Y: r.Y + r.H - 2, W: r.W - u*6, H: 2}, k.AccentText, 1)
		}
		if b.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		on.Get()
		b.Repaint()
	})
	b.Children(func() {
		iconOf(func() *ui.SVG { return l().Icon }, s.Size(16, 16))
		ui.Text(func() string { return l().Label }).Style(s.SingleLine(true))
		if group {
			ui.Icon(icons.Must("chevron-down")).Style(s.Size(12, 12), s.TextColor(k.TextMuted))
		}
	})
	if !group {
		b.Role(ui.RoleLink).OnClick(func() { push(ui.Untrack(l).Path) })
		return
	}
	b.Role(ui.RoleMenuButton).OnClick(func() { open.Set(!open.Peek()) }).OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyDown {
			return false
		}
		open.Set(true)
		return true
	})
	c := ui.Current()
	ui.PopoverBase(b, open, func(panel ui.Element) {
		// Capped to the room beside the anchor; the links scroll inside.
		size, r := c.Size(), b.Bounds()
		panel.Style(core.OverlayStyle(), s.Padding(u*2), s.MinWidth(240), s.MaxWidth(360),
			s.MaxHeight(func() float32 { return max(r.Y, size.Get().Height-r.Y-r.H) - 16 }))
		ui.ScrollView().Style(s.Shrink(1), s.Gap(u)).FocusGroup(ui.Vertical).Children(func() {
			first := navigationMenuPanel(func() []NavigationLink { return l().Items }, path, func(to string) {
				open.Set(false)
				push(to)
			})
			first().AutoFocus()
			keepKeys(panel, first)
		})
	}, ui.Placement{Offset: u})
}

// navigationMenuPanel lists a group's links, its subgroups under serif headings, and returns what finds the first link, invalid for none.
func navigationMenuPanel(items func() []NavigationLink, path func() string, choose func(to string)) func() ui.Element {
	of := ui.NewMemoFunc(func() map[string]NavigationLink {
		of := map[string]NavigationLink{}
		navigationMenuWalk(items(), "", func(at string, l NavigationLink) { of[at] = l })
		return of
	}, nil)
	rows := map[string]ui.Element{}
	ui.For(func() []navigationMenuPart {
		var parts []navigationMenuPart
		navigationMenuWalk(items(), "", func(at string, l NavigationLink) {
			parts = append(parts, navigationMenuPart{at, l.Items != nil})
		})
		return parts
	}, func(p navigationMenuPart) string { return p.id }, func(p navigationMenuPart) {
		l := func() NavigationLink { return of.Get()[p.id] }
		if p.group {
			navigationHeading(func() string { return l().Label })
			return
		}
		rows[p.id] = navigationMenuItem(l, func() bool { return l().Path == path() }, func() { choose(ui.Untrack(l).Path) })
	})
	return func() ui.Element {
		var first ui.Element
		navigationMenuWalk(ui.Untrack(items), "", func(at string, l NavigationLink) {
			if !first.Valid() && l.Items == nil {
				first = rows[at]
			}
		})
		return first
	}
}

// navigationMenuWalk calls fn with each link at and under parent, in order, and the IDs leading to it.
func navigationMenuWalk(items []NavigationLink, parent string, fn func(at string, l NavigationLink)) {
	for _, l := range items {
		at := sidebarPath(parent, l.ID)
		fn(at, l)
		navigationMenuWalk(l.Items, at, fn)
	}
}

// navigationHeading is a serif title over a group in a popup.
func navigationHeading[L ui.StringValue](text L) {
	u := core.Density().Unit()
	ui.Text(text).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.Padding(u*2, u*2, u, u*2), s.SingleLine(true),
		s.TextColor(func() s.Color {
			k := core.Resolved()
			return k.Ornament.Mix(k.Text, 0.35)
		}))
}

func navigationMenuItem(l func() NavigationLink, on func() bool, onClick func()) ui.Element {
	k, u := core.Tokens(), core.Density().Unit()
	e := ui.ButtonBase().Role(ui.RoleLink).Label(func() string { return l().Label }).OnClick(onClick).Style(s.Justify(s.Start), s.Align(s.Start), s.Gap(u*3),
		s.Padding(u*2, u*3), s.Radius(theme.ControlRadius), s.TextColor(k.Text), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(k.SurfaceHover)), s.When(on, steady(s.Background(k.Selection), s.FontWeight(s.Semibold))), core.Ease())
	markChosen(e, on)
	return e.Children(func() {
		iconOf(func() *ui.SVG { return l().Icon }, s.Size(16, 16), s.Margin(2, 0, 0, 0))
		ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(func() string { return l().Label }).Style(s.SingleLine(true))
			ui.Show(func() bool { return l().Description != "" }, func() {
				ui.Text(func() string { return l().Description }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontWeight(s.Regular))
			})
		})
	})
}

// markChosen draws a bar at the start of e while on.
func markChosen(e ui.Element, on func() bool) {
	chosen, accent := ui.NewMemo(on), core.Tokens().AccentText
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		if chosen.Peek() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + 4, W: 3, H: r.H - 8}, accent, 1.5)
		}
	})
	ui.Effect(func() {
		chosen.Get()
		e.Repaint()
	})
}
