package input

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DockZone is an area of a DockPanel.
type DockZone int

const (
	DockCenter DockZone = iota
	DockLeft
	DockRight
	DockBottom
)

// DockLayout is the caller-held arrangement: panel IDs per zone in tab order, and each zone's shown tab.
type DockLayout struct {
	Zones  [4][]string
	Active [4]string
}

// DockItem is one dockable panel; Build makes its content as it is shown, and is read then.
type DockItem struct {
	ID, Title string
	Build     func()
}

// dockPanelDrag is a tab being dragged.
type dockPanelDrag struct{ id string }

// dockPanel is the state of one DockPanel.
type dockPanel struct {
	root   ui.Element
	off    func() bool
	layout *ui.Signal[DockLayout]
	items  *ui.Memo[map[string]DockItem]
	// shape is layout with every item placed and a tab shown in every zone.
	shape *ui.Memo[DockLayout]
	// dragged is the ID of the tab being dragged, or "".
	dragged *ui.Signal[string]
	tabs    map[string]ui.Element
	// follow is the tab that moved; it takes the focus as its new zone makes it.
	follow string
}

// DockPanel arranges panels in left, center, right and bottom zones; tabs drag to an edge or zone to dock there.
func DockPanel[V ui.ListValue[DockItem]](layout *ui.Signal[DockLayout], items V) ui.Element {
	list := core.List[DockItem](items)
	if layout == nil || list == nil || len(ui.Untrack(list)) == 0 {
		panic("mujica: DockPanel needs a layout and items")
	}
	p := &dockPanel{layout: layout, dragged: ui.NewSignal(""), tabs: map[string]ui.Element{}}
	p.items = ui.NewMemoFunc(func() map[string]DockItem { return dockPanelItems(list()) }, nil)
	p.shape = ui.NewMemoFunc(func() DockLayout {
		p.items.Get()
		return dockPanelPlace(layout.Get(), list())
	}, dockPanelSame)
	ui.WatchFunc(p.shape.Get, func(l, _ DockLayout) {
		if !dockPanelSame(l, layout.Peek()) {
			layout.Set(l)
		}
	}, nil)
	p.root = ui.Box().Style(s.MinHeight(0))
	p.off = core.Disabled(p.root)
	return p.root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				p.zone(DockLeft)
				p.zone(DockCenter)
				p.zone(DockRight)
			})
			p.zone(DockBottom)
		})
		ui.Show(func() bool { return p.dragged.Get() != "" }, p.edges)
	})
}

// dockPanelItems checks the items and finds each by its ID.
func dockPanelItems(items []DockItem) map[string]DockItem {
	of := map[string]DockItem{}
	for _, it := range items {
		if it.ID == "" || it.Title == "" || it.Build == nil {
			panic("mujica: DockPanel item needs an ID, Title and Build")
		}
		if _, dup := of[it.ID]; dup {
			panic("mujica: DockPanel item ID repeated: " + it.ID)
		}
		of[it.ID] = it
	}
	return of
}

// dockPanelPlace returns l with the items it misses in the center and the first tab of a zone shown when none is.
func dockPanelPlace(l DockLayout, items []DockItem) DockLayout {
	placed := map[string]bool{}
	for z, ids := range l.Zones {
		for _, id := range ids {
			known := slices.ContainsFunc(items, func(it DockItem) bool { return it.ID == id })
			if !known || placed[id] {
				panic(fmt.Sprintf("mujica: DockPanel zone %d holds unknown or repeated %q", z, id))
			}
			placed[id] = true
		}
	}
	for _, it := range items {
		if !placed[it.ID] {
			l.Zones[DockCenter] = append(slices.Clip(l.Zones[DockCenter]), it.ID)
		}
	}
	for z, ids := range l.Zones {
		if len(ids) > 0 && !slices.Contains(ids, l.Active[z]) {
			l.Active[z] = ids[0]
		}
	}
	return l
}

func dockPanelSame(a, b DockLayout) bool {
	return a.Active == b.Active && slices.EqualFunc(a.Zones[:], b.Zones[:], slices.Equal[[]string])
}

// set takes the user's arrangement and reports it when it is another.
func (p *dockPanel) set(l DockLayout) {
	if !dockPanelSame(l, p.shape.Peek()) {
		p.layout.Set(l)
		p.root.SetChanged()
	}
}

// move docks panel id last in zone to and shows it there.
func (p *dockPanel) move(id string, to DockZone) {
	// A tab can come from another DockPanel, or go while it is dragged.
	if _, ok := p.items.Peek()[id]; !ok || p.off() {
		return
	}
	l := p.shape.Peek()
	if slices.Contains(l.Zones[to], id) {
		p.tabs[id].Focus()
	} else {
		p.follow = id
	}
	for z := range l.Zones {
		l.Zones[z] = slices.DeleteFunc(slices.Clone(l.Zones[z]), func(v string) bool { return v == id })
	}
	l.Zones[to] = append(l.Zones[to], id)
	l.Active[to] = id
	slog.Debug("mujica: dock_panel docked", "panel", id, "zone", to)
	p.set(l)
}

// zone shows z's tabs and its chosen panel while it holds any.
func (p *dockPanel) zone(z DockZone) {
	k, u := core.Tokens(), core.Density().Unit()
	ids, active := func() []string { return p.shape.Get().Zones[z] }, func() string { return p.shape.Get().Active[z] }
	name := core.Msg(fmt.Sprintf("dock_panel.zone%d", z))
	ui.Show(func() bool { return len(ids()) > 0 }, func() {
		box, over := ui.Column().Role(ui.RoleGroup).Label(name), ui.NewSignal(false)
		box.Style(s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch), s.Background(k.Surface), s.Overflow(s.Clip))
		switch z {
		case DockLeft, DockRight:
			box.Style(s.Width(220), s.NoShrink(true), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
		case DockBottom:
			box.Style(s.Height(160), s.NoShrink(true), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
		default:
			box.Style(s.Grow(1))
		}
		box.Style(s.When(over, s.BorderWidth(2), s.BorderColor(k.AccentText)))
		box.OnDragOver(func(d dockPanelDrag, in bool) { over.Set(in && !slices.Contains(ui.Untrack(ids), d.id)) }).
			OnDrop(func(d dockPanelDrag, _ ui.Point) { p.move(d.id, z) })
		box.Children(func() {
			at := ui.NewSignal(0)
			ui.Watch(func() int { return slices.Index(ids(), active()) }, func(i, _ int) { at.Set(i) })
			base := ui.TabsBase(at)
			base.List.Style(s.Direction(s.Horizontal), s.Gap(u), s.Padding(theme.FocusGap+theme.FocusWidth, u*2, 0, u*2)).OnChange(func() {
				l := p.shape.Peek()
				l.Active[z] = l.Zones[z][at.Peek()]
				p.set(l)
			}).Children(func() {
				ui.For(ids, func(id string) string { return id }, func(id string) {
					p.tab(base.Tab(), id, z, func() bool { return active() == id })
				})
			})
			ui.Box().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Height(theme.BorderWidth), s.Background(k.Border), s.NoShrink(true))
			ui.ScrollView().Focusable().Label(func() string { return p.items.Get()[active()].Title }).FocusRingOffset(-2).
				Style(s.Grow(1), s.MinHeight(0), s.Padding(u*3)).Children(func() {
				ui.DynamicOn(active, func(id string) { p.items.Peek()[id].Build() })
			})
		})
	})
}

// tab makes the tab of panel id in zone z, which drags, and docks elsewhere with Shift+Alt+arrow.
func (p *dockPanel) tab(tab ui.Element, id string, z DockZone, on func() bool) {
	p.tabs[id] = tab
	navigation.TabsStyle(tab, func() navigation.Tab { return navigation.Tab{Label: p.items.Get()[id].Title} }, on, false)
	tab.Description(core.Msg("dock_panel.hint")).Drag(dockPanelDrag{id}).OnDragging(func(on bool) {
		if on {
			p.dragged.Set(id)
		} else {
			p.dragged.Set("")
		}
	})
	// A tab that goes while it is dragged hears no end.
	ui.OnCleanup(func() {
		if p.dragged.Peek() == id {
			p.dragged.Set("")
		}
	})
	for key, to := range map[ui.Key]DockZone{ui.KeyLeft: DockLeft, ui.KeyRight: DockRight, ui.KeyDown: DockBottom, ui.KeyUp: DockCenter} {
		tab.OnShortcut(ui.Shift|ui.Alt, key, func() {
			if to != z {
				p.move(id, to)
			}
		})
	}
	if p.follow == id {
		p.follow = ""
		tab.AutoFocus()
	}
}

// edges shows drop strips on the four edges while a tab is dragged.
func (p *dockPanel) edges() {
	k, u := core.Tokens(), core.Density().Unit()
	for _, z := range []DockZone{DockLeft, DockRight, DockBottom, DockCenter} {
		e, over := ui.Box().Role(ui.RoleNone).Style(s.Position(s.Absolute)), ui.NewSignal(false)
		switch z {
		case DockLeft:
			e.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Width(12*u))
		case DockRight:
			e.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Width(12*u))
		case DockBottom:
			e.Style(s.Left(12*u), s.Right(12*u), s.Bottom(0), s.Height(10*u))
		default:
			e.Style(s.Left(0), s.Right(0), s.Top(0), s.Height(4*u))
		}
		e.Style(s.When(over, s.Background(k.Selection), s.BorderWidth(2), s.BorderColor(k.AccentText)))
		e.OnDragOver(func(_ dockPanelDrag, in bool) { over.Set(in) }).OnDrop(func(d dockPanelDrag, _ ui.Point) { p.move(d.id, z) })
	}
}
