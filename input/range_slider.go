package input

import (
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RangeSliderOptions configure a RangeSlider; all are read once. Min and Max both zero mean 0 to 100.
type RangeSliderOptions struct {
	Min, Max float64
	// Step snaps both ends to Min plus multiples of it; zero is continuous.
	Step  float64
	Marks []SliderMark
	// ShowValue shows both values above the thumbs while hovered, dragged or focused.
	ShowValue bool
	// Format writes a value; nil prints as many decimals as Min and Step need.
	Format func(float64) string
	// Label names the range; the thumbs read "<Label> minimum/maximum, value".
	Label string
}

// rangeSlider is the two ends of one RangeSlider, the low one first.
type rangeSlider struct {
	g     SliderGeom
	root  ui.Element
	label string
	ends  [2]*ui.Signal[float64]
	knobs [2]ui.Element
	// was is each end before the edit a handler makes.
	was [2]float64
	// held is the end the pointer drags, -1 for none.
	held *ui.Signal[int]
}

// RangeSlider sets low and high, which never cross; a press moves the nearer thumb, each takes the keys.
func RangeSlider(low, high *ui.Signal[float64], opts RangeSliderOptions) ui.Element {
	if low == nil || high == nil {
		panic(titled("RangeSlider", opts.Label) + " requires non-nil value signal")
	}
	g, h := SliderSetup(opts.Min, opts.Max, opts.Step, opts.Marks, opts.ShowValue)
	format, size, k := sliderFormat(opts.Format, g), core.FontSize(theme.CaptionSize), core.Tokens()
	ui.Watch(func() bool { return low.Get() > high.Get() }, func(swapped, _ bool) {
		if lo, hi := high.Peek(), low.Peek(); swapped {
			low.Set(lo)
			high.Set(hi)
		}
	})
	// The track is not mirrored, so the keys are not either.
	root := ui.Box().Style(s.Height(h), s.MinWidth(120), s.NoShrink(true), s.Cursor(s.CursorPointer)).Role(ui.RoleGroup).Direction(ui.LeftToRight)
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	r := &rangeSlider{g: g, root: root, label: opts.Label, ends: [2]*ui.Signal[float64]{low, high}, held: ui.NewSignal(-1)}
	root.Children(func() {
		// As wide as the way of the thumbs' left edges.
		ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(SliderThumb), s.Top(g.TrackY-SliderThumb/2), s.Height(SliderThumb)).Children(func() {
			r.knob(0, core.Msg("range_slider.min"))
			r.knob(1, core.Msg("range_slider.max"))
		})
	})
	hover, under := r.pointer()
	root.Draw(func(p *ui.Painter, box ui.Rect) {
		xs := [2]float32{g.X(box, low.Peek()), g.X(box, high.Peek())}
		SliderTrackPaint(p, box, g, k, opts.Marks, size, xs[0], xs[1])
		for i, x := range xs {
			hot := r.held.Peek() == i || under.Peek() == i
			SliderThumbPaint(p, k, x, box.Y+g.TrackY, hot, r.knobs[i].FocusVisible())
			if opts.ShowValue && (hot || hover.Peek() || r.knobs[i].Focused()) {
				rangeSliderBubble(p, k, x, box.Y+g.TrackY, format(r.ends[i].Peek()), i, size)
			}
		}
	})
	ui.Effect(func() {
		hover.Get()
		under.Get()
		r.held.Get()
		for i, end := range r.ends {
			end.Get()
			r.knobs[i].Focused()
			r.knobs[i].FocusVisible()
		}
		root.Repaint()
	})
	return root
}

// knob is the slider of end i for the keys and assistive technology; the root takes the pointer.
func (r *rangeSlider) knob(i int, name string) {
	if r.label != "" {
		name = r.label + " " + name
	}
	end := r.ends[i]
	kb := SliderControl(end, r.g, ui.Horizontal).PassThrough(true).Label(name)
	kb.Style(s.Position(s.Absolute), s.Top(0), s.Size(s.Length(SliderThumb), s.Length(SliderThumb)), s.Left(func() s.Length {
		return s.Percent(float32(100 * (end.Get() - r.g.lo) / (r.g.hi - r.g.lo)))
	}))
	kb.OnChange(func() { r.edit(i, end.Peek()) })
	ui.Watch(end.Get, func(v, _ float64) { r.was[i] = v })
	r.knobs[i] = kb
}

// edit moves end i to v, on the grid and not past the other end, and reports a change.
func (r *rangeSlider) edit(i int, v float64) {
	v = r.g.snap(v)
	if i == 0 {
		v = min(v, r.ends[1].Peek())
	} else {
		v = max(v, r.ends[0].Peek())
	}
	r.ends[i].Set(v)
	if v == r.was[i] {
		return
	}
	r.was[i] = v
	slog.Debug("mujica: range slider changed", "label", r.label, "low", r.ends[0].Peek(), "high", r.ends[1].Peek())
	r.root.SetChanged()
}

// pointer drags the ends from the root, and tells whether it is over the root and which thumb it is over, -1 for none.
func (r *rangeSlider) pointer() (hover *ui.Signal[bool], under *ui.Memo[int]) {
	at := ui.NewSignal(ui.Point{})
	hover = ui.NewSignal(false)
	width := func() float32 { return r.root.LayoutBounds().W }
	over := func(p ui.Point) int {
		// The high thumb lies on top.
		for _, i := range []int{1, 0} {
			x := r.g.X(ui.Rect{W: width()}, r.ends[i].Get())
			if core.Abs32(p.X-x) <= SliderThumb/2 && core.Abs32(p.Y-r.g.TrackY) <= SliderThumb/2 {
				return i
			}
		}
		return -1
	}
	under = ui.NewMemo(func() int {
		if !hover.Get() {
			return -1
		}
		return over(at.Get())
	})
	r.root.OnHover(hover.Set).OnPointerMove(func(x, y float32) { at.Set(ui.Point{X: x, Y: y}) }).OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		p := ui.Point{X: ev.X, Y: ev.Y}
		at.Set(p)
		if ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove {
			r.held.Set(-1)
			return
		}
		v := r.g.snap(r.g.lo + float64((ev.X-SliderThumb/2)/max(width()-SliderThumb, 1))*(r.g.hi-r.g.lo))
		if ev.Kind == ui.PointerPress {
			i := over(p)
			if i < 0 {
				i = r.nearer(v)
			}
			r.held.Set(i)
			r.knobs[i].Focus()
		}
		if i := r.held.Peek(); i >= 0 {
			r.edit(i, v)
		}
	})
	return hover, under
}

// nearer is the end nearer to v.
func (r *rangeSlider) nearer(v float64) int {
	low, high := r.ends[0].Peek(), r.ends[1].Peek()
	if math.Abs(v-high) < math.Abs(v-low) || v > high {
		return 1
	}
	return 0
}

// rangeSliderBubble keeps the two tips apart: the low one leans left, the high one right.
func rangeSliderBubble(p *ui.Painter, k theme.Tokens, x, y float32, value string, i int, size float32) {
	shift := (p.ShapeText(value, s.FontSize(size), 0).Width+12)/2 - SliderThumb/2
	if i == 0 {
		shift = -shift
	}
	sliderBubblePaint(p, k, x+shift, y, value, size)
}
