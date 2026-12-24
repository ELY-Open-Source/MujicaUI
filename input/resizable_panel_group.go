package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ResizablePanel is one panel of a ResizablePanelGroup.
type ResizablePanel struct {
	// ID is unique in the group and stays as the label changes.
	ID string
	// Label names the panel; dividers read it out.
	Label string
	// Min is the smallest size in DIPs; zero is 10 spacing units.
	Min         float32
	Collapsible bool
	// Build makes the content, anew each time the panel comes back from collapsed.
	Build func()
}

// ResizablePanelGroupOptions configure a ResizablePanelGroup.
type ResizablePanelGroupOptions struct {
	// Vertical stacks the panels top to bottom; it is read once.
	Vertical bool
	// OnCommit runs when a change is done, to save: on a release, a key or a collapse. OnChange hears each move of a drag too.
	OnCommit func()
}

// resizablePanels is one group: its panels, sizes and the divider dragged.
type resizablePanels struct {
	opts   ResizablePanelGroupOptions
	c      *ui.Context
	unit   float32
	root   ui.Element
	sizes  *ui.Signal[[]float32]
	panels *ui.Memo[[]ResizablePanel]
	// shares are the sizes checked against the panels, equal while there are none.
	shares *ui.Memo[[]float32]
	// restored holds the sizes collapsed panels return to, by ID.
	restored map[string]float32
	// held is the ID of the panel after the divider dragged, "" for none.
	held *ui.Signal[string]
}

// ResizablePanelGroup lays panels in a row with dividers; sizes holds their fractions of 1, set in the same handler as panels, nil for equal ones.
func ResizablePanelGroup[V ui.ListValue[ResizablePanel]](sizes *ui.Signal[[]float32], panels V, opts ResizablePanelGroupOptions) ui.Element {
	list := core.List[ResizablePanel](panels)
	if sizes == nil || list == nil {
		panic("mujica: ResizablePanelGroup needs sizes and two panels or more")
	}
	g := &resizablePanels{opts: opts, c: ui.Current(), unit: core.Density().Unit(), sizes: sizes, restored: map[string]float32{}, held: ui.NewSignal("")}
	g.panels = ui.NewMemoFunc(func() []ResizablePanel {
		all := list()
		if len(all) < 2 {
			panic("mujica: ResizablePanelGroup needs sizes and two panels or more")
		}
		core.Unique(all, func(p ResizablePanel) string { return p.ID }, "mujica: ResizablePanelGroup")
		return all
	}, nil)
	g.shares = ui.NewMemoFunc(func() []float32 { return resizablePanelShares(sizes.Get(), g.panels.Get()) }, slices.Equal)
	ui.WatchFunc(func() []float32 { return sizes.Get() }, func(now, _ []float32) {
		if len(now) == 0 {
			sizes.Set(slices.Clone(g.shares.Peek()))
		}
	}, nil)
	box := ui.Row
	if opts.Vertical {
		box = ui.Column
	}
	g.root = box().Style(s.Align(s.Stretch))
	return g.root.Children(func() {
		ui.For(func() []string {
			var ids []string
			for _, p := range g.panels.Get() {
				ids = append(ids, p.ID)
			}
			return ids
		}, func(id string) string { return id }, func(id string) {
			ui.Show(func() bool { return g.at(id) > 0 }, func() { g.divider(id) })
			ui.Show(func() bool { return g.share(id) > 0 }, func() { g.pane(id) })
		})
	})
}

// resizablePanelShares checks sizes against panels; none yet are equal shares.
func resizablePanelShares(sizes []float32, panels []ResizablePanel) []float32 {
	n := len(panels)
	if len(sizes) == 0 {
		sizes = slices.Repeat([]float32{1 / float32(n)}, n)
	}
	if len(sizes) != n {
		panic(fmt.Sprintf("mujica: ResizablePanelGroup has %d sizes for %d panels", len(sizes), n))
	}
	var sum float32
	for i, f := range sizes {
		if p := panels[i]; !(f >= 0) || f == 0 && !p.Collapsible || p.Label == "" || p.Build == nil || p.Min < 0 {
			panic(fmt.Sprintf("mujica: ResizablePanelGroup panel %d is invalid", i))
		}
		sum += f
	}
	if math.Abs(float64(sum-1)) > 1e-3 {
		panic(fmt.Sprintf("mujica: ResizablePanelGroup sizes sum to %v, not 1", sum))
	}
	return sizes
}

// at is the place of panel id, -1 once it is gone.
func (g *resizablePanels) at(id string) int {
	return slices.IndexFunc(g.panels.Get(), func(p ResizablePanel) bool { return p.ID == id })
}

func (g *resizablePanels) share(id string) float32 {
	if i := g.at(id); i >= 0 {
		return g.shares.Get()[i]
	}
	return 0
}

func (g *resizablePanels) label(i int) string {
	if i < 0 {
		return ""
	}
	return g.panels.Get()[i].Label
}

// pane shows panel id at its share of the room.
func (g *resizablePanels) pane(id string) {
	// Shares that sum to a little under 1 still fill the room.
	grow := func() float32 { return 1000 * g.share(id) }
	ui.Box().Style(s.Basis(0), s.Grow(grow), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).
		Role(ui.RoleGroup).Label(func() string { return g.label(g.at(id)) }).
		Children(ui.Untrack(func() func() { return g.panels.Get()[g.at(id)].Build }))
}

// divider is the line before panel id, stepped with arrows, Enter collapsing, with a wider grip over it.
func (g *resizablePanels) divider(id string) {
	k := core.Tokens()
	name := func() string {
		i := g.at(id)
		return fmt.Sprintf(core.Msg("resizable_panel_group.divider"), g.label(i-1), g.label(i))
	}
	// part is how much of the two panels beside it the first takes, in percent.
	part := func() float64 {
		i := g.at(id)
		if i < 1 {
			return 0
		}
		a, b := g.shares.Get()[i-1], g.shares.Get()[i]
		return float64(100 * a / max(a+b, math.SmallestNonzeroFloat32))
	}
	div := ui.Box().Focusable().FocusRing(false).Role(ui.RoleSplitter).Label(name).Range(0, 100, part).Description(func() string {
		if v := part(); v > 0 && v < 100 {
			return fmt.Sprintf("%.0f%%", v)
		}
		return core.Msg("split_pane.collapsed")
	})
	// Above the panels, which its grip overlaps.
	div.Style(s.NoShrink(true), s.ZIndex(1))
	grip := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(-1.5*g.unit), s.Width(3*g.unit), s.Cursor(s.CursorResizeEW))
	if g.opts.Vertical {
		div.Orientation(ui.Horizontal).Style(s.Height(theme.BorderWidth))
		grip = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(-1.5*g.unit), s.Height(3*g.unit), s.Cursor(s.CursorResizeNS))
	} else {
		div.Orientation(ui.Vertical).Style(s.Width(theme.BorderWidth))
	}
	hover := ui.NewSignal(false)
	active := ui.NewMemo(func() bool { return hover.Get() || g.held.Get() == id })
	div.OnKey(func(ev ui.KeyEvent) bool { return ev.Mods == 0 && g.key(g.at(id)-1, ev.Key) }).Children(func() {
		ui.Box().Style(grip).OnHover(hover.Set).OnPointer(g.drag(id))
	})
	div.Draw(func(p *ui.Painter, r ui.Rect) {
		line := k.ControlBorder
		if active.Peek() {
			line = k.AccentText
		}
		p.Fill(r, line, 0)
		if div.FocusVisible() {
			p.FocusRing(r, 0)
		}
	})
	ui.Effect(func() {
		active.Get()
		div.Repaint()
	})
}

// room is what the panels share along the group, in DIPs.
func (g *resizablePanels) room() float32 {
	r := g.root.LayoutBounds()
	total := r.W
	if g.opts.Vertical {
		total = r.H
	}
	return max(0, total-float32(len(g.panels.Peek())-1)*theme.BorderWidth)
}

// forth is 1, or -1 where the panels run right to left.
func (g *resizablePanels) forth() float32 {
	if !g.opts.Vertical && g.c.Direction() == ui.RightToLeft {
		return -1
	}
	return 1
}

func (g *resizablePanels) least(i int) float32 { return cmp.Or(g.panels.Peek()[i].Min, 10*g.unit) }

// drag moves the divider before panel id with the pointer, counted from the press.
func (g *resizablePanels) drag(id string) func(ui.PointerEvent) {
	var from, start float32
	return func(ev ui.PointerEvent) {
		i, at := g.at(id)-1, ev.Window.X*g.forth()
		if g.opts.Vertical {
			at = ev.Window.Y
		}
		switch {
		case ev.Button != 0 || i < 0:
		case ev.Kind == ui.PointerPress:
			from, start = at, g.shares.Peek()[i]*g.room()
			g.held.Set(id)
		case g.held.Peek() != id:
		case ev.Kind == ui.PointerMove:
			g.move(i, start+at-from)
		default:
			g.held.Set("")
			slog.Debug("mujica: resizable_panel_group resized", "divider", i, "sizes", g.sizes.Peek())
			g.commit()
		}
	}
}

// key answers a key on the divider after panel i.
func (g *resizablePanels) key(i int, k ui.Key) bool {
	if i < 0 {
		return false
	}
	back, forth := ui.KeyLeft, ui.KeyRight
	if g.opts.Vertical {
		back, forth = ui.KeyUp, ui.KeyDown
	}
	size, moved := g.shares.Peek()[i]*g.room(), false
	switch k {
	case back:
		moved = g.move(i, size-4*g.unit*g.forth())
	case forth:
		moved = g.move(i, size+4*g.unit*g.forth())
	case ui.KeyHome:
		moved = g.move(i, 0)
	case ui.KeyEnd:
		moved = g.move(i, g.room())
	case ui.KeyEnter:
		moved = g.toggle(i)
	default:
		return false
	}
	if moved {
		g.commit()
	}
	return true
}

func (g *resizablePanels) commit() {
	if g.opts.OnCommit != nil {
		g.opts.OnCommit()
	}
}

// set gives panels i and i+1 new sizes in a new slice: the caller may hold the old one.
func (g *resizablePanels) set(i int, a, b float32) {
	sizes := slices.Clone(g.shares.Peek())
	sizes[i], sizes[i+1] = a, b
	g.sizes.Set(sizes)
	g.root.SetChanged()
}

// move makes panel i want DIPs long, trading with panel i+1 within their minimums, and tells whether that changed it.
func (g *resizablePanels) move(i int, want float32) bool {
	room, sizes, panels := g.room(), g.shares.Peek(), g.panels.Peek()
	if room <= 0 {
		return false
	}
	a, pair := sizes[i]*room, (sizes[i]+sizes[i+1])*room
	first, second := g.least(i), g.least(i+1)
	na := max(0, min(pair, want))
	switch {
	case panels[i].Collapsible && na < first/2:
		na = 0
	case panels[i+1].Collapsible && pair-na < second/2:
		na = pair
	case pair <= second:
		// Too little room for a minimum: nothing to trade.
		return false
	default:
		na = max(min(first, pair-second), min(na, pair-second))
	}
	if math.Abs(float64(na-a)) < 0.01 {
		return false
	}
	g.set(i, na/room, (pair-na)/room)
	return true
}

// toggle collapses the collapsible panel beside the divider after panel i, the later one first, or brings it back.
func (g *resizablePanels) toggle(i int) bool {
	sizes, panels, room := g.shares.Peek(), g.panels.Peek(), max(g.room(), 1)
	j, other := i+1, i
	if !panels[j].Collapsible {
		j, other = i, i+1
	}
	if !panels[j].Collapsible {
		return false
	}
	size, rest, id := sizes[j], sizes[other], panels[j].ID
	if size > 0 {
		g.restored[id] = size
		size, rest = 0, rest+size
	} else {
		size = min(cmp.Or(g.restored[id], g.least(j)/room), rest-g.least(other)/room)
		if size <= 0 {
			return false
		}
		rest -= size
	}
	slog.Debug("mujica: resizable_panel_group toggled", "panel", panels[j].Label, "size", size)
	if j == i {
		g.set(i, size, rest)
	} else {
		g.set(i, rest, size)
	}
	return true
}
