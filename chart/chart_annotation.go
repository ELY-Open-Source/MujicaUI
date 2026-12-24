package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartNoteKind is what a ChartNote draws.
type ChartNoteKind int

const (
	// NoteHLine is a horizontal line at Y value Value.
	NoteHLine ChartNoteKind = iota
	// NoteVLine is a vertical line at X value Value.
	NoteVLine
	// NoteBand shades X values Value to End.
	NoteBand
	// NoteText writes Text at X Value, Y End.
	NoteText
)

// ChartNote is one annotation; Draggable lets the pointer move it.
type ChartNote struct {
	Kind       ChartNoteKind
	Value, End float64
	Text       string
	Draggable  bool
}

// ChartAnnotationOptions configure a ChartAnnotation; both axes are required.
type ChartAnnotationOptions struct {
	X, Y *ChartAxisPart
}

// ChartAnnotationPart is notes ready to draw, and to drag.
type ChartAnnotationPart struct {
	notes *ui.Signal[[]ChartNote]
	opts  ChartAnnotationOptions
	k     theme.Tokens
	size  float32
}

// ChartAnnotation draws notes and enables optional movement.
func ChartAnnotation(notes *ui.Signal[[]ChartNote], opts ChartAnnotationOptions) ChartAnnotationPart {
	if opts.X == nil || opts.Y == nil {
		panic("mujica: ChartAnnotation needs X and Y axes")
	}
	if notes == nil {
		panic("mujica: ChartAnnotation requires non-nil notes")
	}
	check := func(list []ChartNote) {
		for _, n := range list {
			if n.Kind < NoteHLine || n.Kind > NoteText || math.IsNaN(n.Value) || math.IsInf(n.Value, 0) || math.IsNaN(n.End) || math.IsInf(n.End, 0) || n.Kind == NoteBand && n.End <= n.Value || n.Kind == NoteText && n.Text == "" {
				panic("mujica: ChartAnnotation note needs a known kind, a band End above Value, and text")
			}
		}
	}
	check(notes.Peek())
	ui.Effect(func() { check(notes.Get()) })
	return ChartAnnotationPart{notes: notes, opts: opts, k: core.Tokens(), size: core.FontSize(theme.CaptionSize)}
}

// Draw paints bands first, then lines and text, inside plot.
func (a ChartAnnotationPart) Draw(p *ui.Painter, plot ui.Rect) {
	k, x, y := a.k, a.opts.X, a.opts.Y
	for _, n := range a.notes.Peek() {
		if n.Kind == NoteBand {
			x0, x1 := x.Map(plot, n.Value), x.Map(plot, n.End)
			p.Fill(ui.Rect{X: x0, Y: plot.Y, W: x1 - x0, H: plot.H}, k.Info.Alpha(0.12), 0)
			ChartText(p, n.Text, x0+4, plot.Y+4, a.size, k.Text, 0, 0)
		}
	}
	for _, n := range a.notes.Peek() {
		switch n.Kind {
		case NoteHLine:
			at := chartSnap(p, y.Map(plot, n.Value))
			chartDash(p, plot.X, at, plot.X+plot.W, at, k.Text)
			ChartText(p, chartNoteLabel(n, y), plot.X+plot.W-4, at-3, a.size, k.Text, 1, 1)
			if n.Draggable {
				p.FillPath(internal.Diamond(chartSnap(p, plot.X+8), at, 11), k.AccentText)
			}
		case NoteVLine:
			at := chartSnap(p, x.Map(plot, n.Value))
			chartDash(p, at, plot.Y, at, plot.Y+plot.H, k.Text)
			ChartText(p, chartNoteLabel(n, x), at+4, plot.Y+4, a.size, k.Text, 0, 0)
			if n.Draggable {
				p.FillPath(internal.Diamond(at, chartSnap(p, plot.Y+plot.H-8), 11), k.AccentText)
			}
		case NoteText:
			px, py := x.Map(plot, n.Value), y.Map(plot, n.End)
			p.FillPath(internal.Diamond(chartSnap(p, px), chartSnap(p, py), 8), k.Text)
			ChartText(p, n.Text, px+8, py, a.size, k.Text, 0, 0.5)
		}
	}
}

// chartDash draws a dashed horizontal or vertical line.
func chartDash(p *ui.Painter, x0, y0, x1, y1 float32, col s.Color) {
	const on, off = 6, 4
	if y0 == y1 {
		for x := x0; x < x1; x += on + off {
			p.Line(x, y0, min(x+on, x1), y0, 1.5, col)
		}
		return
	}
	for y := y0; y < y1; y += on + off {
		p.Line(x0, y, x0, min(y+on, y1), 1.5, col)
	}
}

// chartNoteLabel formats a line's label and value.
func chartNoteLabel(n ChartNote, a *ChartAxisPart) string {
	if n.Text != "" {
		return n.Text + " " + a.Label(n.Value)
	}
	return a.Label(n.Value)
}

type noteDrag struct {
	on   bool
	note int
	x, y float32
}

// Drag wires movement to plotElement; plot insets its box to the plot, in element coordinates.
func (a ChartAnnotationPart) Drag(plotElement ui.Element, plot func(r ui.Rect) ui.Rect) {
	if plot == nil {
		panic("mujica: ChartAnnotation requires non-nil plot")
	}
	ui.Effect(func() {
		a.notes.Get()
		plotElement.Repaint()
	})
	index := 0
	said := ui.NewSignal("")
	plotElement.Description(said)
	// A user's move reports a change on the plot.
	moved := func(edit func()) {
		before := a.notes.Peek()
		edit()
		if !slices.Equal(before, a.notes.Peek()) {
			plotElement.SetChanged()
		}
	}
	plotElement.OnKey(func(ev ui.KeyEvent) (took bool) {
		moved(func() { took = a.keyboard(ev, &index, said) })
		return took
	})
	st := noteDrag{note: -1}
	plotElement.OnPointer(func(ev ui.PointerEvent) {
		size := plotElement.Size().Peek()
		rect := plot(ui.Rect{W: size.Width, H: size.Height})
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			st = noteDrag{on: true, note: a.hit(rect, ev.X, ev.Y), x: ev.X, y: ev.Y}
		case ev.Kind == ui.PointerMove && st.on:
			dx, dy := ev.X-st.x, ev.Y-st.y
			st.x, st.y = ev.X, ev.Y
			moved(func() { a.drag(rect, st.note, ev.X, ev.Y, dx, dy) })
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			st = noteDrag{note: -1}
		}
	})
}

// hit is the draggable note under a press, or -1.
func (a ChartAnnotationPart) hit(plot ui.Rect, px, py float32) int {
	x, y := a.opts.X, a.opts.Y
	found := -1
	for i, n := range a.notes.Peek() {
		if !n.Draggable {
			continue
		}
		var d float32 = 1e9
		switch n.Kind {
		case NoteHLine:
			d = core.Abs32(y.Map(plot, n.Value) - py)
		case NoteVLine:
			d = core.Abs32(x.Map(plot, n.Value) - px)
		case NoteBand:
			if x0, x1 := x.Map(plot, n.Value), x.Map(plot, n.End); px >= x0 && px <= x1 {
				d = 0
			}
		case NoteText:
			d = max(core.Abs32(x.Map(plot, n.Value)-px), core.Abs32(y.Map(plot, n.End)-py))
		}
		if d <= 6 {
			found = i
		}
	}
	return found
}

// drag moves note i by a pointer step.
func (a ChartAnnotationPart) drag(plot ui.Rect, i int, px, py, dx, dy float32) {
	if i < 0 || i >= len(a.notes.Peek()) || dx == 0 && dy == 0 {
		return
	}
	n := a.notes.Peek()[i]
	x, y := a.opts.X, a.opts.Y
	shift := func(ax *ChartAxisPart, v float64, at, d float32) float64 {
		return v + ax.Invert(plot, at) - ax.Invert(plot, at-d)
	}
	switch n.Kind {
	case NoteHLine:
		n.Value = shift(y, n.Value, py, dy)
	case NoteVLine:
		n.Value = shift(x, n.Value, px, dx)
	case NoteBand:
		w := n.End - n.Value
		n.Value = shift(x, n.Value, px, dx)
		n.End = n.Value + w
	case NoteText:
		n.Value, n.End = shift(x, n.Value, px, dx), shift(y, n.End, py, dy)
	}
	if a.store(i, n) {
		slog.Debug("mujica: chart_annotation drag", "note", i, "value", n.Value)
	}
}

// store writes a moved note and reports whether it changed.
func (a ChartAnnotationPart) store(i int, n ChartNote) bool {
	list := slices.Clone(a.notes.Peek())
	if list[i] == n {
		return false
	}
	list[i] = n
	a.notes.Set(list)
	return true
}

// keyboard picks a note with Alt and PageUp or PageDown and moves it with Alt and an arrow.
func (a ChartAnnotationPart) keyboard(ev ui.KeyEvent, index *int, said *ui.Signal[string]) bool {
	if ev.Mods != ui.Alt {
		return false
	}
	dir, dx, dy := 0, 0.0, 0.0
	switch ev.Key {
	case ui.KeyPageDown:
		dir = 1
	case ui.KeyPageUp:
		dir = -1
	case ui.KeyRight:
		dx = 1
	case ui.KeyLeft:
		dx = -1
	case ui.KeyUp:
		dy = 1
	case ui.KeyDown:
		dy = -1
	default:
		return false
	}
	list := a.notes.Peek()
	var editable []int
	for i, n := range list {
		if n.Draggable {
			editable = append(editable, i)
		}
	}
	if len(editable) == 0 {
		return false
	}
	*index = (*index + dir + len(editable)) % len(editable)
	i := editable[*index]
	n := list[i]
	xstep := (a.opts.X.hi - a.opts.X.lo) / 100
	ystep := (a.opts.Y.hi - a.opts.Y.lo) / 100
	switch n.Kind {
	case NoteHLine:
		n.Value += dy * ystep
	case NoteVLine:
		n.Value += dx * xstep
	case NoteBand:
		n.Value, n.End = n.Value+dx*xstep, n.End+dx*xstep
	case NoteText:
		n.Value, n.End = n.Value+dx*xstep, n.End+dy*ystep
	}
	if a.store(i, n) || dir != 0 {
		key := "chart_annotation.x"
		value := a.opts.X.Label(n.Value)
		switch n.Kind {
		case NoteHLine:
			key, value = "chart_annotation.y", a.opts.Y.Label(n.Value)
		case NoteBand:
			value += "–" + a.opts.X.Label(n.End)
		case NoteText:
			value += " · " + fmt.Sprintf(core.Msg("chart_annotation.y"), a.opts.Y.Label(n.End))
		}
		text := fmt.Sprintf(core.Msg("chart_annotation.readout"), i+1, fmt.Sprintf(core.Msg(key), value))
		said.Set(text)
		ui.Current().Announce(text)
		slog.Debug("mujica: chart_annotation keyboard", "note", i, "value", n.Value)
	}
	return true
}
