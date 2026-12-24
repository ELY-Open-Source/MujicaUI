package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// KnobOptions configure a Knob; all are read once. Min and Max both zero mean 0 to 100.
type KnobOptions struct {
	Min, Max float64
	// Step snaps the value; zero is continuous, moving 1% per arrow press.
	Step float64
	// Ticks draws that many evenly spaced marks around the dial; zero draws none.
	Ticks int
	// Size is the dial diameter; zero is 56.
	Size float32
	// Format writes the value under the dial; nil prints as many decimals as Min and Step need.
	Format func(float64) string
	// Label names the knob and shows above it.
	Label string
}

// knobSweep is the dial's travel, centered on twelve o'clock, in turns.
const knobSweep = 0.75

// knobDragPixels is how far a vertical drag travels the whole range.
const knobDragPixels float32 = 160

// Knob sets value by dragging up and down, the arrows, Home and End; the dial shows the value and ticks.
func Knob(value *ui.Signal[float64], opts KnobOptions) ui.Element {
	if value == nil {
		panic("mujica: Knob needs a value")
	}
	if opts.Ticks < 0 || !(opts.Size >= 0) || math.IsInf(float64(opts.Size), 1) {
		panic(fmt.Sprintf("mujica: Knob Ticks %d or Size %v invalid", opts.Ticks, opts.Size))
	}
	g, _ := SliderSetup(opts.Min, opts.Max, opts.Step, nil, false)
	format, size, k := sliderFormat(opts.Format, g), cmp.Or(opts.Size, 56), core.Tokens()
	caption := s.FontSize(core.FontSize(theme.CaptionSize))
	root := ui.Column().Style(s.Align(s.Center), s.Gap(core.Density().Unit()))
	report := func() {
		slog.Debug("mujica: knob changed", "label", opts.Label, "value", value.Peek())
		root.SetChanged()
	}
	return root.Children(func() {
		if opts.Label != "" {
			ui.Text(opts.Label).Style(s.TextColor(k.Text), caption)
		}
		dial := SliderControl(value, g, ui.Vertical).OnChange(report).Label(cmp.Or(opts.Label, core.Msg("knob.label"))).
			Style(s.Size(s.Length(size), s.Length(size)), s.Cursor(s.CursorResizeNS))
		hover, held := sliderHeat(dial)
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			knobPaint(p, r, k, g, value.Peek(), opts.Ticks, hover.Peek() || held.Peek(), dial.FocusVisible())
		})
		ui.Effect(func() {
			value.Get()
			dial.Repaint()
		})
		dial.Children(func() {
			// Takes the pointer from the slider, which would jump to it.
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).OnPointer(knobDrag(value, g, held, report))
		})
		ui.Text(func() string { return format(value.Get()) }).Style(s.TextColor(k.TextMuted), caption, s.FontFeatures("tnum"))
	})
}

// knobDrag moves value by how far the pointer goes up or down, held meanwhile.
func knobDrag(value *ui.Signal[float64], g SliderGeom, held *ui.Signal[bool], report func()) func(ui.PointerEvent) {
	var y float32
	var want float64
	return func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			held.Set(true)
			y, want = ev.Y, value.Peek()
		case ui.PointerMove:
			want = max(g.lo, min(g.hi, want-float64(ev.Y-y)*(g.hi-g.lo)/float64(knobDragPixels)))
			y = ev.Y
			if v := g.snap(want); v != value.Peek() {
				value.Set(v)
				report()
			}
		default:
			held.Set(false)
		}
	}
}

// knobPaint draws the track arc, the value arc, ticks and the diamond pointer.
func knobPaint(p *ui.Painter, r ui.Rect, k theme.Tokens, g SliderGeom, v float64, ticks int, hot, focus bool) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := r.W/2 - 6
	start := float32(-knobSweep / 2)
	frac := float32((v - g.lo) / (g.hi - g.lo))
	p.StrokePath(core.ProgressArc(cx, cy, rad, start, start+knobSweep), 3, k.Border)
	if frac > 0 {
		p.StrokePath(core.ProgressArc(cx, cy, rad, start, start+knobSweep*frac), 3, k.AccentText)
	}
	for i := range ticks {
		t := float64(start) + knobSweep*float64(i)/float64(max(ticks-1, 1))
		sin, cos := float32(math.Sin(2*math.Pi*t)), float32(math.Cos(2*math.Pi*t))
		p.Line(cx+sin*(rad+3), cy-cos*(rad+3), cx+sin*(rad+6), cy-cos*(rad+6), 1, k.TextMuted)
	}
	face := k.Surface
	if hot {
		face = k.SurfaceHover
	}
	var dial ui.Path
	dial.Circle(cx, cy, rad-6)
	p.FillPath(&dial, face)
	p.StrokePath(&dial, 1, k.ControlBorder)
	t := float64(start + knobSweep*frac)
	px, py := cx+float32(math.Sin(2*math.Pi*t))*(rad-12), cy-float32(math.Cos(2*math.Pi*t))*(rad-12)
	p.FillPath(internal.Diamond(px, py, 7), k.AccentText)
	if focus {
		p.FocusRing(r, r.W/2)
	}
}
