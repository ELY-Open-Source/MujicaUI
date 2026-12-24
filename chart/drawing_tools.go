package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// DrawingTool selects annotation creation or selection behavior.
type DrawingTool int

const (
	ToolSelect DrawingTool = iota
	ToolTrendLine
	ToolHorizontal
	ToolFibonacci
	ToolRectangle
	ToolText
)

// DrawingPoint anchors annotations to candle time and price.
type DrawingPoint struct {
	Time  time.Time
	Price float64
}

// Drawing is one annotation; one-point tools use A only.
type Drawing struct {
	Tool DrawingTool
	A, B DrawingPoint
	Text string
}

// DrawingTools holds annotations, the current tool, and undo history.
type DrawingTools struct {
	Items []Drawing
	Tool  DrawingTool
	// Text is what the next text annotation says.
	Text string
	// Locked stops selecting, moving, deleting and drawing.
	Locked bool

	sel     int // selected item plus one; zero is none
	pending *Drawing
	undo    [][]Drawing
	moving  bool
	down    bool
	lastX   float32
	lastY   float32
	rev     *ui.Signal[int]
}

// changes counts edits; call it in a component body before a binding reads it.
func (d *DrawingTools) changes() *ui.Signal[int] {
	if d.rev == nil {
		d.rev = ui.NewSignal(0)
	}
	return d.rev
}

// changed tells the bindings that follow the drawings.
func (d *DrawingTools) changed() {
	if d.rev != nil {
		d.rev.Set(d.rev.Peek() + 1)
	}
}

// fibLevels lists Fibonacci retracement ratios.
var fibLevels = []float64{0, 0.236, 0.382, 0.5, 0.618, 0.786, 1}

// Selected returns the selected drawing's index, or -1.
func (d *DrawingTools) Selected() int { return d.sel - 1 }

// CanUndo reports whether Undo has a step to take back.
func (d *DrawingTools) CanUndo() bool { return len(d.undo) > 0 }

func (d *DrawingTools) save() {
	d.undo = append(d.undo, slices.Clone(d.Items))
}

// Undo restores the preceding annotations unless locked.
func (d *DrawingTools) Undo() bool {
	n := len(d.undo)
	if d.Locked || n == 0 {
		return false
	}
	d.Items, d.undo = d.undo[n-1], d.undo[:n-1]
	d.sel, d.pending = 0, nil
	slog.Debug("mujica: drawing_tools undo", "items", len(d.Items))
	d.changed()
	return true
}

// Delete removes the selected drawing, undoably.
func (d *DrawingTools) Delete() bool {
	if d.Locked || d.sel == 0 || d.sel > len(d.Items) {
		return false
	}
	d.save()
	d.Items = slices.Delete(slices.Clone(d.Items), d.sel-1, d.sel)
	d.sel = 0
	slog.Debug("mujica: drawing_tools delete")
	d.changed()
	return true
}

// Clear removes every drawing, undoably.
func (d *DrawingTools) Clear() bool {
	if d.Locked || len(d.Items) == 0 {
		return false
	}
	d.save()
	d.Items, d.sel, d.pending = nil, 0, nil
	slog.Debug("mujica: drawing_tools clear")
	d.changed()
	return true
}

// twoPoint reports whether t needs a second click.
func (t DrawingTool) twoPoint() bool {
	return t == ToolTrendLine || t == ToolFibonacci || t == ToolRectangle
}

// point maps plot coordinates onto the nearest candle.
func (d *DrawingTools) point(m *mktCore, g mktGeom, x, y float32) DrawingPoint {
	return DrawingPoint{Time: m.candles[g.index(m, x)].Time, Price: m.priceAt(g.ys.Invert(y))}
}

// priceAt resolves an axis value into a rounded price.
func (m *mktCore) priceAt(v float64) float64 {
	if m.base != 0 {
		v = m.base * (1 + v/100)
	}
	p := math.Pow(10, float64(m.dec))
	return math.Round(v*p) / p
}

// xy places a drawing point in the plot.
func (d *DrawingTools) xy(m *mktCore, g mktGeom, pt DrawingPoint) (float32, float32) {
	i := max(0, marketIndexAt(m.candles, pt.Time))
	return g.x(m, i), g.ys.Map(m.val(pt.Price))
}

// check panics on a tool outside the list.
func (d *DrawingTools) check() {
	if d.Tool < ToolSelect || d.Tool > ToolText {
		panic(fmt.Sprintf("mujica: unknown DrawingTool %d", d.Tool))
	}
	if d.pending != nil && d.pending.Tool != d.Tool {
		d.pending, d.moving = nil, false
	}
}

// key selects, moves and deletes annotations; it reports whether it took ev.
func (d *DrawingTools) key(m *mktCore, ev ui.KeyEvent) bool {
	d.check()
	step := map[ui.Key][2]int{ui.KeyLeft: {-1, 0}, ui.KeyRight: {1, 0}, ui.KeyUp: {0, 1}, ui.KeyDown: {0, -1}}
	v, arrow := step[ev.Key]
	s := d.sel - 1
	switch {
	case ev.Mods == ui.Alt && ev.Key == ui.KeyEnter && !d.Locked && len(d.Items) > 0:
		d.sel = d.sel%len(d.Items) + 1
		m.st.alertFocus = -1
		ui.Current().Announce(fmt.Sprintf(m.words.selected, d.sel))
		d.changed()
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyZ:
		if d.Undo() {
			m.ch.root.SetChanged()
		}
	case d.Locked:
		d.pending, d.moving = nil, false
		return false
	case ev.Mods == 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace):
		if d.Delete() {
			m.ch.root.SetChanged()
		}
	case ev.Mods == 0 && ev.Key == ui.KeyEscape && (d.pending != nil || d.sel != 0):
		d.pending, d.sel = nil, 0
		d.changed()
	case ev.Mods == ui.Alt && arrow && s >= 0 && s < len(d.Items):
		g := m.geom(m.local())
		d.save()
		d.nudge(m, s, v[0], float64(v[1])*g.step/10)
		d.changed()
		m.ch.root.SetChanged()
	default:
		return false
	}
	return true
}

// hover moves the end of a pending annotation with the pointer.
func (d *DrawingTools) hover(m *mktCore, g mktGeom, x, y float32) {
	if d.pending != nil && !d.Locked && m.to > m.from {
		d.pending.B = d.point(m, g, x, y)
	}
}

// pointer places, selects and drags annotations; it reports whether the press is its own.
func (d *DrawingTools) pointer(m *mktCore, g mktGeom, ev ui.PointerEvent) bool {
	d.check()
	if d.Locked {
		d.pending, d.moving, d.down = nil, false, false
		return false
	}
	if m.to <= m.from {
		return false
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return false
		}
		d.down, d.lastX, d.lastY = true, ev.X, ev.Y
		if d.Tool != ToolSelect {
			return true
		}
		hit := d.hit(m, g, ev.X, ev.Y)
		if hit < 0 {
			d.sel = 0
			d.changed()
			return false
		}
		d.sel, d.moving = hit+1, true
		d.save()
		d.changed()
		return true
	case ui.PointerMove:
		if !d.down {
			return false
		}
		dx, dy := ev.X-d.lastX, ev.Y-d.lastY
		d.lastX, d.lastY = ev.X, ev.Y
		if d.pending != nil {
			d.hover(m, g, ev.X, ev.Y)
			d.changed()
			return true
		}
		if d.Tool != ToolSelect {
			return true
		}
		if !d.moving {
			return false
		}
		if dx != 0 || dy != 0 {
			steps := int(math.Round(float64(dx / g.band.Step())))
			d.nudge(m, d.sel-1, steps, m.priceAt(g.ys.Invert(ev.Y))-m.priceAt(g.ys.Invert(ev.Y-dy)))
			d.changed()
			m.ch.root.SetChanged()
		}
		return true
	case ui.PointerRelease:
		was := d.down
		d.down, d.moving = false, false
		inside := ui.Rect{W: m.local().W, H: m.local().H}.Contains(ui.Point{X: ev.X, Y: ev.Y})
		if was && d.Tool != ToolSelect && inside {
			d.place(m, d.point(m, g, ev.X, ev.Y))
			return true
		}
	case ui.PointerCancel:
		d.down, d.moving = false, false
	}
	return false
}

// nudge moves annotations by candles and price.
func (d *DrawingTools) nudge(m *mktCore, i, candles int, price float64) {
	it := &d.Items[i]
	move := func(pt *DrawingPoint) {
		j := max(0, min(len(m.candles)-1, marketIndexAt(m.candles, pt.Time)+candles))
		pt.Time, pt.Price = m.candles[j].Time, pt.Price+price
	}
	move(&it.A)
	move(&it.B)
}

// hit finds the newest annotation within 6 DIPs.
func (d *DrawingTools) hit(m *mktCore, g mktGeom, x, y float32) int {
	for i := len(d.Items) - 1; i >= 0; i-- {
		it := d.Items[i]
		ax, ay := d.xy(m, g, it.A)
		bx, by := d.xy(m, g, it.B)
		near := false
		switch it.Tool {
		case ToolHorizontal:
			near = math.Abs(float64(y-ay)) <= 6
		case ToolText:
			near = math.Abs(float64(x-ax)) <= 40 && math.Abs(float64(y-ay)) <= 10
		case ToolRectangle, ToolFibonacci:
			l, r, t, b := min(ax, bx)-6, max(ax, bx)+6, min(ay, by)-6, max(ay, by)+6
			near = x >= l && x <= r && y >= t && y <= b
		default:
			near = drawingSegmentDist(x, y, ax, ay, bx, by) <= 6
		}
		if near {
			return i
		}
	}
	return -1
}

// drawingSegmentDist measures distance to a line segment.
func drawingSegmentDist(x, y, ax, ay, bx, by float32) float64 {
	vx, vy := float64(bx-ax), float64(by-ay)
	t := 0.0
	if l := vx*vx + vy*vy; l > 0 {
		t = max(0, min(1, (float64(x-ax)*vx+float64(y-ay)*vy)/l))
	}
	return math.Hypot(float64(x-ax)-t*vx, float64(y-ay)-t*vy)
}

func (d *DrawingTools) place(m *mktCore, pt DrawingPoint) {
	if d.Tool.twoPoint() && d.pending == nil {
		d.pending = &Drawing{Tool: d.Tool, A: pt, B: pt}
	} else {
		item := Drawing{Tool: d.Tool, A: pt, B: pt, Text: d.Text}
		if d.pending != nil {
			item.A = d.pending.A
		}
		if d.Tool == ToolText && item.Text == "" {
			item.Text = m.words.note
		}
		d.save()
		d.Items = append(slices.Clone(d.Items), item)
		d.sel, d.pending, d.Tool = len(d.Items), nil, ToolSelect
		slog.Debug("mujica: drawing_tools add", "tool", item.Tool)
		d.changed()
		m.ch.root.SetChanged()
		return
	}
	d.changed()
}
