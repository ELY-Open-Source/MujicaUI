package chart

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartBrushOptions configure a ChartBrush.
type ChartBrushOptions struct {
	// Label names the brush for assistive technology; required.
	Label string
	// Min and Max span the track; Min < Max.
	Min, Max float64
	// Step defaults to one hundredth of the span.
	Step float64
	// Values draws a preview line across the track.
	Values []float64
	// Height is the track height; 0 means 48 DIPs.
	Height float32
	Format func(v float64) string
}

// The brush's parts, in the order of their drag.
const (
	brushStart = iota
	brushEnd
	brushWindow
	brushTrack
)

type brushDrag struct {
	part  int
	grab  float64
	start float64
}

// brush is one ChartBrush being built.
type brush struct {
	value  *ui.Signal[[2]float64]
	opts   ChartBrushOptions
	spec   input.NumberInputSpec
	root   ui.Element
	track  ui.Element
	drag   brushDrag
	height float32
}

// ChartBrush selects a range with dragging and keyboard controls.
func ChartBrush(value *ui.Signal[[2]float64], opts ChartBrushOptions) ui.Element {
	if opts.Label == "" || !(opts.Max > opts.Min) || math.IsInf(opts.Min, 0) || math.IsInf(opts.Max, 0) || math.IsNaN(opts.Step) || math.IsInf(opts.Step, 0) || opts.Step < 0 || math.IsNaN(float64(opts.Height)) || math.IsInf(float64(opts.Height), 0) || opts.Height != 0 && opts.Height < theme.MinHitSize {
		panic("mujica: ChartBrush needs a Label, finite domain and step, and Height ≥ 28")
	}
	if value == nil {
		panic(fmt.Sprintf("mujica: ChartBrush %q requires non-nil value", opts.Label))
	}
	step := opts.Step
	if step == 0 {
		step = (opts.Max - opts.Min) / 100
	}
	b := &brush{value: value, opts: opts, height: opts.Height, spec: input.NumberInputResolve(input.NumberInputOptions{Min: opts.Min, Max: opts.Max, Step: step})}
	if b.height == 0 {
		b.height = 48
	}
	check := func(v [2]float64) {
		if v[0] < opts.Min || v[1] > opts.Max || !(v[1] > v[0]) {
			panic("mujica: ChartBrush value must be an ascending range inside Min..Max")
		}
	}
	check(value.Peek())
	ui.Effect(func() { check(value.Get()) })
	preview := newBrushPreview(opts.Values)
	k, u := core.Tokens(), core.Density().Unit()
	b.root = ui.Column().Style(s.Gap(u), s.MinWidth(0))
	return b.root.Children(func() {
		b.track = ui.Box().Style(s.Height(b.height), s.Width(s.Fill), s.MinWidth(0), s.Radius(theme.ControlRadius), s.Background(k.SurfaceHover))
		b.track.Draw(func(p *ui.Painter, r ui.Rect) { brushPaint(p, r, value.Peek(), opts, k, preview) })
		ui.Effect(func() {
			value.Get()
			b.track.Repaint()
		})
		b.listen(b.track, brushTrack)
		b.track.Children(func() {
			// Tab order runs start, window, end.
			b.handle(brushStart, k)
			b.window()
			b.handle(brushEnd, k)
		})
		ui.Text(func() string { v := value.Get(); return b.format(v[0]) + " – " + b.format(v[1]) }).
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
	})
}

func (b *brush) format(v float64) string { return ChartValue(v, b.opts.Format) }

// at is where v stands across the track, following its width.
func (b *brush) at(v float64) float32 {
	return float32((v-b.opts.Min)/(b.opts.Max-b.opts.Min)) * b.track.Size().Get().Width
}

func (b *brush) windowText() string {
	v := b.value.Get()
	return fmt.Sprintf(core.Msg("chart_brush.window"), b.opts.Label, b.format(v[0]), b.format(v[1]))
}

// handle builds the slider of one end.
func (b *brush) handle(i int, k theme.Tokens) {
	name := core.Msg([]string{"chart_brush.start", "chart_brush.end"}[i])
	e := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Width(theme.MinHitSize), s.Height(b.height), s.Radius(theme.ControlRadius),
		s.Dynamic(func() s.Attr { return s.Left(b.at(b.value.Get()[i]) - theme.MinHitSize/2) })).
		Focusable().Role(ui.RoleSlider).Label(func() string { return fmt.Sprintf(name, b.format(b.value.Get()[i])) })
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx := chartSnap(p, r.X+r.W/2)
		p.Fill(ui.Rect{X: cx - 3, Y: r.Y + r.H/2 - 10, W: 6, H: 20}, k.Text, 2)
	})
	e.OnKey(func(ev ui.KeyEvent) bool {
		now := b.value.Peek()
		v, ok := brushKey(ev, now[i], b.spec)
		switch {
		case !ok:
		case i == brushStart:
			b.set(min(v, now[1]-b.spec.Step), now[1])
		default:
			b.set(now[0], max(v, now[0]+b.spec.Step))
		}
		return ok
	})
	b.listen(e, i)
}

// window builds the part that moves both ends together.
func (b *brush) window() {
	e := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Height(b.height), s.Radius(theme.ControlRadius), s.Dynamic(func() s.Attr {
		v := b.value.Get()
		x0, x1 := b.at(v[0]), b.at(v[1])
		return s.Of(s.Left(x0+theme.MinHitSize/2), s.Width(max(x1-x0-theme.MinHitSize, theme.MinHitSize)))
	})).Focusable().Role(ui.RoleGroup).Label(b.windowText)
	e.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		v := b.value.Peek()
		w := v[1] - v[0]
		switch ev.Key {
		case ui.KeyLeft:
			lo := max(b.spec.Lo, b.spec.StepBy(v[0], -1))
			b.set(lo, lo+w)
		case ui.KeyRight:
			hi := min(b.spec.Hi, b.spec.StepBy(v[1], 1))
			b.set(hi-w, hi)
		case ui.KeyHome:
			b.set(b.spec.Lo, b.spec.Lo+w)
		case ui.KeyEnd:
			b.set(b.spec.Hi-w, b.spec.Hi)
		default:
			return false
		}
		return true
	})
	b.listen(e, brushWindow)
}

// snap puts v on the step grid inside the domain.
func (b *brush) snap(v float64) float64 {
	sp := b.spec
	return max(sp.Lo, min(sp.Hi, sp.Round(sp.Lo+math.Round((v-sp.Lo)/sp.Step)*sp.Step)))
}

// set stores a new range the user chose and reports it.
func (b *brush) set(lo, hi float64) {
	lo, hi = b.snap(lo), b.snap(hi)
	next := [2]float64{lo, hi}
	if hi-lo < b.spec.Step-1e-9 || next == b.value.Peek() {
		return
	}
	b.value.Set(next)
	ui.Current().Announce(fmt.Sprintf(core.Msg("chart_brush.window"), b.opts.Label, b.format(lo), b.format(hi)))
	slog.Debug("mujica: chart_brush range", "from", lo, "to", hi)
	b.root.SetChanged()
}

// brushKey handles arrow, Page, Home and End keys.
func brushKey(ev ui.KeyEvent, v float64, spec input.NumberInputSpec) (float64, bool) {
	if ev.Mods != 0 {
		return v, false
	}
	switch ev.Key {
	case ui.KeyLeft, ui.KeyDown:
		return spec.StepBy(v, -1), true
	case ui.KeyRight, ui.KeyUp:
		return spec.StepBy(v, 1), true
	case ui.KeyPageDown:
		return spec.StepBy(v, -10), true
	case ui.KeyPageUp:
		return spec.StepBy(v, 10), true
	case ui.KeyHome:
		return spec.Lo, true
	case ui.KeyEnd:
		return spec.Hi, true
	}
	return v, false
}

// listen drags an end, the window, or a new range from a press on e.
func (b *brush) listen(e ui.Element, part int) {
	held := false
	e.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
			held = false
			return
		}
		r := b.track.Bounds()
		at := b.opts.Min + float64((ev.Window.X-r.X)/max(r.W, 1))*(b.opts.Max-b.opts.Min)
		v := b.value.Peek()
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			held, b.drag = true, brushDrag{part: part, grab: at - v[0], start: at}
		case !held:
			return
		}
		w := v[1] - v[0]
		switch b.drag.part {
		case brushStart:
			b.set(min(at, v[1]), v[1])
		case brushEnd:
			b.set(v[0], max(at, v[0]))
		case brushWindow:
			// Shift both ends together at a boundary.
			lo := max(b.spec.Lo, min(at-b.drag.grab, b.spec.Hi-w))
			b.set(lo, lo+w)
		default:
			b.set(min(b.drag.start, at), max(b.drag.start, at))
		}
	})
}

type brushPreview struct {
	values []float64
	lo, hi float64
	width  float32
	runs   [][]int
}

func newBrushPreview(values []float64) *brushPreview {
	p := &brushPreview{values: values, lo: math.Inf(1), hi: math.Inf(-1)}
	for _, v := range values {
		if math.IsInf(v, 0) {
			panic("mujica: ChartBrush preview values must be finite or NaN")
		}
		if !math.IsNaN(v) {
			p.lo, p.hi = min(p.lo, v), max(p.hi, v)
		}
	}
	return p
}

// brushPaint draws the preview and frames the selected range.
func brushPaint(p *ui.Painter, r ui.Rect, value [2]float64, opts ChartBrushOptions, k theme.Tokens, preview *brushPreview) {
	lo, hi := preview.lo, preview.hi
	if n := len(preview.values); n > 1 && hi > lo {
		x := func(i int) float32 { return r.W * float32(i) / float32(n-1) }
		if preview.width != r.W || preview.runs == nil {
			preview.width, preview.runs = r.W, nil
			chartRuns(preview.values, x, func(idx []int) { preview.runs = append(preview.runs, idx) })
		}
		for _, idx := range preview.runs {
			var line ui.Path
			for j, i := range idx {
				px := chartSnap(p, r.X+x(i))
				py := chartSnap(p, r.Y+4+(r.H-8)*float32(1-(preview.values[i]-lo)/(hi-lo)))
				if j == 0 {
					line.MoveTo(px, py)
				} else {
					line.LineTo(px, py)
				}
			}
			p.StrokePath(&line, 1.25, k.TextMuted)
		}
	}
	x0 := r.X + r.W*float32((value[0]-opts.Min)/(opts.Max-opts.Min))
	x1 := r.X + r.W*float32((value[1]-opts.Min)/(opts.Max-opts.Min))
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: x0 - r.X, H: r.H}, k.Background.Alpha(0.6), 0)
	p.Fill(ui.Rect{X: x1, Y: r.Y, W: r.X + r.W - x1, H: r.H}, k.Background.Alpha(0.6), 0)
	p.Border(ui.Rect{X: x0, Y: r.Y, W: x1 - x0, H: r.H}, k.AccentText, 1.5, 0)
}
