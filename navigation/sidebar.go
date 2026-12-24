package navigation

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SidebarItem is a destination of a Sidebar, or with Items a nested group.
type SidebarItem struct {
	// ID is what choosing the item stores; unique among the items beside it, groups too.
	ID    string
	Label string
	Icon  *ui.SVG
	// Count shows beside the label when positive.
	Count int
	// Items nest under the item, which then expands and collapses.
	Items []SidebarItem
}

// SidebarSection is a titled group of a Sidebar; its title collapses it. ID is unique in the sidebar.
type SidebarSection struct {
	ID    string
	Title string
	Items []SidebarItem
}

// SidebarOptions configure a Sidebar.
type SidebarOptions struct {
	// Compact shows only icons, labels as tooltips; every item needs an Icon.
	Compact bool
	// Width is 240 DIPs when zero, 56 when Compact.
	Width float32
}

// sidebarPart is what makes a row anew when it changes.
type sidebarPart struct {
	id    string
	icon  *ui.SVG
	group bool
}

// sidebarTree keeps what outlives the rows: which groups are open and their titles, by path.
type sidebarTree struct {
	selected *ui.Signal[string]
	// ring is on while the sidebar has the focus by the keyboard, which its chosen item shows.
	ring     *ui.Signal[bool]
	open     map[string]*ui.Signal[bool]
	triggers map[string]ui.Element
}

// Sidebar is a source list choosing an item ID into selected, built on MyGo's Sidebar.
func Sidebar[V ui.ListValue[SidebarSection]](selected *ui.Signal[string], sections V, opts SidebarOptions) ui.Element {
	const name = "mujica: Sidebar"
	if selected == nil {
		panic(name + " requires non-nil selected signal")
	}
	list := followed[SidebarSection](sections, name, "sections", "")
	id := func(t SidebarSection) string { return t.ID }
	of := byID(list, id, name, func(t SidebarSection) {
		if !opts.Compact && t.Title == "" {
			panic("mujica: SidebarSection needs a Title")
		}
		sidebarCheck(t.Items, opts.Compact)
	})
	width := opts.Width
	if width == 0 {
		width = 240
		if opts.Compact {
			width = 56
		}
	}
	c, k := ui.Current(), core.Tokens()
	t := &sidebarTree{selected: selected, ring: ui.NewSignal(false), open: map[string]*ui.Signal[bool]{}, triggers: map[string]ui.Element{}}
	// MyGo draws icons in Accent: swap in readable state colors for the sidebar.
	look := ui.NewMemo(func() *ui.Theme {
		th, text := *c.Theme(), core.Resolved().AccentText
		th.Accent, th.AccentText = text, text
		return &th
	})
	root := ui.Themed(look).Style(s.Width(width), s.Height(s.Fill), s.Align(s.Stretch), s.NoShrink(true), s.Background(s.Transparent))
	return root.Children(func() {
		prev := ""
		ui.Watch(selected.Get, func(v, _ string) { prev = v })
		var sb ui.Element
		sb = ui.Sidebar(selected, func() {
			ids := idsOf(list, id)
			ui.For(func() []string {
				of.Get()
				return ids()
			}, self, func(id string) {
				items := func() []SidebarItem { return of.Get()[id].Items }
				if opts.Compact {
					ui.Show(func() bool { return slices.Index(ids(), id) > 0 }, sidebarRule)
					t.flat(items)
					return
				}
				t.group(id, func() string { return of.Get()[id].Title }, true, 0, func() { t.items(items, id, 0) })
			})
		}).Style(s.Height(s.Fill), s.Width(s.Fill)).FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y, W: 1, H: r.H}, k.Border, 0)
		})
		ui.Watch(sb.FocusVisible, func(on, _ bool) { t.ring.Set(on) })
		sb.OnChange(func() {
			slog.Debug("mujica: sidebar choose", "from", prev, "to", selected.Peek())
			root.SetChanged()
		})
		// MyGo's sidebar is one Tab stop, titles included; here each title is one.
		sb.OnKey(func(e ui.KeyEvent) bool {
			if e.Key != ui.KeyTab || e.Mods&^ui.Shift != 0 {
				return false
			}
			stops := []ui.Element{sb}
			if !opts.Compact {
				for _, it := range ui.Untrack(list) {
					stops = t.stops(stops, it.ID, it.Items)
				}
			}
			at := 0
			for i, el := range stops {
				if el.Focused() {
					at = i
				}
			}
			if e.Mods == ui.Shift {
				at--
			} else {
				at++
			}
			if at < 0 || at >= len(stops) {
				return false
			}
			stops[at].Focus(ui.FocusOptions{FocusVisible: true})
			return true
		})
	})
}

// sidebarCheck panics on items that cannot work.
func sidebarCheck(items []SidebarItem, compact bool) {
	core.Unique(items, func(it SidebarItem) string { return it.ID }, "mujica: Sidebar")
	for _, it := range items {
		if !compact && it.Label == "" {
			panic("mujica: SidebarItem needs a Label")
		}
		if it.Items != nil {
			sidebarCheck(it.Items, compact)
			continue
		}
		if compact && it.Icon == nil {
			panic("mujica: compact Sidebar items need an Icon")
		}
		if it.ID == "" {
			panic("mujica: SidebarItem needs an ID")
		}
	}
}

// sidebarPath joins the IDs from the section on, so equal IDs in two groups stay apart.
func sidebarPath(parent, id string) string { return parent + "\x00" + id }

// opened returns the shown state of a collapsible part, open at first.
func (t *sidebarTree) opened(path string) *ui.Signal[bool] {
	if t.open[path] == nil {
		t.open[path] = ui.NewSignal(true)
	}
	return t.open[path]
}

// stops appends the titles shown at and under path, in order.
func (t *sidebarTree) stops(to []ui.Element, path string, items []SidebarItem) []ui.Element {
	to = append(to, t.triggers[path])
	if !t.opened(path).Peek() {
		return to
	}
	for _, it := range items {
		if it.Items != nil {
			to = t.stops(to, sidebarPath(path, it.ID), it.Items)
		}
	}
	return to
}

// sidebarFind returns the item with id, the zero one when it is gone.
func sidebarFind(items func() []SidebarItem, id string) SidebarItem {
	for _, it := range items() {
		if it.ID == id {
			return it
		}
	}
	return SidebarItem{}
}

func (t *sidebarTree) items(items func() []SidebarItem, parent string, depth int) {
	u := core.Density().Unit()
	ui.For(func() []sidebarPart {
		all := items()
		parts := make([]sidebarPart, len(all))
		for i, it := range all {
			parts[i] = sidebarPart{it.ID, it.Icon, it.Items != nil}
		}
		return parts
	}, func(p sidebarPart) string { return p.id }, func(p sidebarPart) {
		it := func() SidebarItem { return sidebarFind(items, p.id) }
		if p.group {
			// The key holds the whole path, so same-named groups stay apart.
			path := sidebarPath(parent, p.id)
			t.group(path, func() string { return it().Label }, false, depth, func() {
				t.items(func() []SidebarItem { return it().Items }, path, depth+1)
			})
			return
		}
		ui.Column().Style(s.Padding(0, 0, 0, float32(depth)*u*4), s.NoShrink(true)).Children(func() {
			t.item(p, it, false)
		})
	})
}

// group is a section title or nested group that Enter, Space or a click opens and closes.
func (t *sidebarTree) group(path string, title func() string, section bool, depth int, fn func()) {
	k, d, open := core.Tokens(), core.Density(), t.opened(path)
	u := d.Unit()
	ui.Column().Style(s.Gap(u*0.5), s.NoShrink(true), s.Padding(0, 0, 0, float32(depth)*u*4)).Children(func() {
		tr := ui.CollapsibleBase(open).Trigger
		t.triggers[path] = tr
		tr.OnChange(func() {
			slog.Debug("mujica: sidebar group toggle", "group", ui.Untrack(title), "open", open.Peek())
		}).Label(title).Style(s.Gap(u*2), s.Padding(u, u*2), s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(k.SurfaceHover)), core.Ease())
		if section {
			tr.Style(s.Margin(u*2, 0, 0, 0), s.FontWeight(s.Semibold), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		} else {
			tr.Style(s.MinHeight(d.ControlHeight()), s.TextColor(k.Text))
		}
		tr.Children(func() {
			ui.Icon(icons.Must("chevron-right")).Style(s.Size(12, 12), s.NoShrink(true), s.TextColor(k.TextMuted), s.When(open, s.Rotate(90)),
				core.Motion(&ui.Transition{Animation: ui.Animation{Duration: theme.StateDuration}}))
			ui.Text(title).Style(s.SingleLine(true), s.Grow(1))
		})
		ui.Show(open, fn)
	})
}

// flat lists every leaf for the compact rail.
func (t *sidebarTree) flat(items func() []SidebarItem) {
	ui.For(func() []sidebarPart {
		all := items()
		parts := make([]sidebarPart, len(all))
		for i, it := range all {
			parts[i] = sidebarPart{it.ID, it.Icon, it.Items != nil}
		}
		return parts
	}, func(p sidebarPart) string { return p.id }, func(p sidebarPart) {
		it := func() SidebarItem { return sidebarFind(items, p.id) }
		if p.group {
			t.flat(func() []SidebarItem { return it().Items })
			return
		}
		t.item(p, it, true)
	})
}

func (t *sidebarTree) item(p sidebarPart, it func() SidebarItem, compact bool) {
	k, d := core.Tokens(), core.Density()
	on := func() bool { return t.selected.Get() == p.id }
	name := func() string {
		if v := it(); v.Count > 0 {
			return fmt.Sprintf("%s (%d)", v.Label, v.Count)
		}
		return it().Label
	}
	e := ui.SidebarItem(p.id, p.icon, func() string {
		if compact {
			return ""
		}
		return it().Label
	}).Label(name).Style(s.MinHeight(d.ControlHeight()), s.Radius(theme.ControlRadius), s.TextColor(k.Text),
		s.When(on, steady(s.Background(k.Selection), s.FontWeight(s.Semibold), s.TextColor(k.Text))), core.Ease())
	markChosen(e, on)
	ring := ui.NewMemo(func() bool { return on() && t.ring.Get() })
	e.FocusRingOffset(0).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ring.Peek() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		ring.Get()
		e.Repaint()
	})
	if compact {
		e.Tooltip(name)
		return
	}
	e.Children(func() {
		ui.Show(func() bool { return it().Count > 0 }, func() {
			ui.Text(func() string { return sidebarCount(it().Count) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"),
				s.TextColor(k.TextMuted), s.Padding(0, d.Unit()*1.5), s.Radius(theme.ControlRadius), s.Background(k.Background))
		})
	})
}

func sidebarCount(n int) string {
	if n > 999 {
		return "999+"
	}
	return fmt.Sprint(n)
}

func sidebarRule() {
	ui.Box().Style(s.Height(1), s.Margin(core.Density().Unit()*2, 4), s.Background(core.Tokens().Ornament), s.NoShrink(true)).Role(ui.RoleNone)
}
