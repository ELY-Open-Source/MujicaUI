package input

import (
	"log/slog"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SliderMark is a tick on a slider's track, with an optional caption.
type SliderMark struct {
	Value float64
	Label string
}

// SliderOptions configure a Slider; all are read once. Min and Max both zero mean 0 to 100.
type SliderOptions struct {
	Min, Max float64
	// Step snaps the value to Min plus multiples of it; zero is continuous.
	Step  float64
	Marks []SliderMark
	// ShowValue shows the value above the thumb while hovered, dragged or focused.
	ShowValue bool
	// Format writes the value; nil prints as many decimals as Min and Step need.
	Format func(float64) string
	// Label names the slider for assistive technology.
	Label string
}

const (
	SliderThumb  float32 = 16
	SliderTrack  float32 = 4
	sliderBubble float32 = 26
	sliderMarkH  float32 = 18
)

// SliderGeom maps values to x positions across a slider's box; grid holds the step points.
type SliderGeom struct {
	lo, hi, step float64
	grid         NumberInputSpec
	TrackY       float32
}

func (g SliderGeom) X(r ui.Rect, v float64) float32 {
	f := float32((v - g.lo) / (g.hi - g.lo))
	return r.X + SliderThumb/2 + (r.W-SliderThumb)*max(0, min(1, f))
}

// snap moves v to the nearest step point inside the range.
func (g SliderGeom) snap(v float64) float64 {
	v = max(g.lo, min(g.hi, v))
	if g.step <= 0 {
		return v
	}
	return g.grid.StepBy(v, 0)
}

// SliderControl is MyGo's slider on value, which it keeps on g's grid: an app's value off it moves there, unheard by OnChange.
func SliderControl(value *ui.Signal[float64], g SliderGeom, o ui.Orientation) ui.Element {
	ui.Watch(func() bool { return !numberInputSame(g.snap(value.Get()), value.Get()) }, func(off, _ bool) {
		if off {
			value.Set(g.snap(value.Peek()))
		}
	})
	return ui.SliderBase(value, g.lo, g.hi, ui.SliderOptions{Orientation: o, Step: g.step}).FocusRing(false)
}

func SliderSetup(min, max, step float64, marks []SliderMark, showValue bool) (SliderGeom, float32) {
	if min == 0 && max == 0 {
		max = 100
	}
	if max <= min || step < 0 {
		panic("mujica: slider needs Min < Max and Step >= 0")
	}
	g := SliderGeom{lo: min, hi: max, step: step}
	if step > 0 {
		// NumberInput's grid: exact bounds and integer step indexes at the decimals Min and Step need.
		g.grid = NumberInputResolve(NumberInputOptions{Min: min, Max: max, Step: step, Precision: SliderDecimals(min, step)})
	}
	h := core.Density().ControlHeight()
	g.TrackY = h / 2
	if showValue {
		g.TrackY += sliderBubble
		h += sliderBubble
	}
	for _, m := range marks {
		if m.Label != "" {
			return g, h + sliderMarkH
		}
	}
	return g, h
}

// SliderDecimals counts the decimals the shortest form of each value needs.
func SliderDecimals(vs ...float64) int {
	n := 0
	for _, v := range vs {
		s := strconv.FormatFloat(v, 'f', -1, 64)
		if i := strings.IndexByte(s, '.'); i >= 0 {
			n = max(n, len(s)-i-1)
		}
	}
	return n
}

func sliderFormat(format func(float64) string, g SliderGeom) func(float64) string {
	if format != nil {
		return format
	}
	prec := SliderDecimals(g.lo, g.step)
	if g.step == 0 {
		prec = max(prec, 1)
	}
	return func(v float64) string { return strconv.FormatFloat(v, 'f', prec, 64) }
}

// Slider sets value by dragging anywhere on its box, the arrows (one Step), Home and End.
func Slider(value *ui.Signal[float64], opts SliderOptions) ui.Element {
	if value == nil {
		panic(titled("Slider", opts.Label) + " requires non-nil value signal")
	}
	g, h := SliderSetup(opts.Min, opts.Max, opts.Step, opts.Marks, opts.ShowValue)
	format, size, k := sliderFormat(opts.Format, g), core.FontSize(theme.CaptionSize), core.Tokens()
	root := SliderControl(value, g, ui.Horizontal)
	root.Style(s.Height(h), s.MinWidth(120), s.Padding(0, SliderThumb/2), s.Cursor(s.CursorPointer))
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	root.OnChange(func() { slog.Debug("mujica: slider changed", "label", opts.Label, "value", value.Peek()) })
	hover, held := sliderHeat(root)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		v, hot := value.Peek(), hover.Peek() || held.Peek()
		x := g.X(r, v)
		SliderTrackPaint(p, r, g, k, opts.Marks, size, g.X(r, g.lo), x)
		SliderThumbPaint(p, k, x, r.Y+g.TrackY, hot, root.FocusVisible())
		if opts.ShowValue && (hot || root.Focused()) {
			sliderBubblePaint(p, k, x, r.Y+g.TrackY, format(v), size)
		}
	})
	ui.Effect(func() {
		value.Get()
		root.Repaint()
	})
	return root
}

// sliderHeat follows the pointer over e and a press held on it, repainting e, whose focus counts too.
func sliderHeat(e ui.Element) (hover, held *ui.Signal[bool]) {
	hover, held = ui.NewSignal(false), ui.NewSignal(false)
	e.OnHover(hover.Set).OnPress(held.Set)
	ui.Effect(func() {
		hover.Get()
		held.Get()
		e.Focused()
		e.FocusVisible()
		e.Repaint()
	})
	return hover, held
}

// SliderTrackPaint draws the rail, the filled part from x0 to x1, and the marks.
func SliderTrackPaint(p *ui.Painter, r ui.Rect, g SliderGeom, k theme.Tokens, marks []SliderMark, size, x0, x1 float32) {
	y := r.Y + g.TrackY
	left, right := g.X(r, g.lo), g.X(r, g.hi)
	rail := ui.Rect{X: left, Y: y - SliderTrack/2, W: right - left, H: SliderTrack}
	p.Fill(rail, k.Border, 0)
	p.Border(rail, k.ControlBorder, 1, 0)
	p.Fill(ui.Rect{X: x0, Y: y - SliderTrack/2, W: x1 - x0, H: SliderTrack}, k.AccentText, 0)
	for _, m := range marks {
		x := g.X(r, m.Value)
		p.Fill(ui.Rect{X: x - 0.5, Y: y + SliderTrack/2 + 2, W: 1, H: 5}, k.TextMuted, 0)
		if m.Label != "" {
			text := p.ShapeText(m.Label, s.FontSize(size), 0)
			p.Text(text, x-text.Width/2, y+SliderTrack/2+8, k.TextMuted)
		}
	}
}

// SliderThumbPaint draws the diamond thumb at (x, y), with its focus ring.
func SliderThumbPaint(p *ui.Painter, k theme.Tokens, x, y float32, hot, focus bool) {
	size := SliderThumb
	if hot {
		size += 2
	}
	p.FillPath(internal.Diamond(x, y, size+3), k.Surface)
	p.FillPath(internal.Diamond(x, y, size), k.AccentText)
	if focus {
		p.StrokePath(internal.Diamond(x, y, size+3+2*(theme.FocusGap+theme.FocusWidth)), theme.FocusWidth, k.Focus)
	}
}

// sliderBubblePaint draws the value tip above the thumb at (x, y).
func sliderBubblePaint(p *ui.Painter, k theme.Tokens, x, y float32, value string, size float32) {
	text := p.ShapeText(value, s.Of(s.FontSize(size), s.LineHeight(theme.LineHeight)), 0)
	w, h := text.Width, text.Height
	b := ui.Rect{X: x - w/2 - 6, Y: y - SliderThumb/2 - h - 10, W: w + 12, H: h + 4}
	p.Fill(b, k.Surface, theme.ControlRadius)
	p.Border(b, k.ControlBorder, theme.BorderWidth, theme.ControlRadius)
	p.Text(text, b.X+6, b.Y+2, k.Text)
}
