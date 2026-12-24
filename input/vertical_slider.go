package input

import (
	"cmp"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// VerticalSliderOptions configure a VerticalSlider; all are read once. Min and Max both zero mean 0 to 100.
type VerticalSliderOptions struct {
	Min, Max float64
	// Step snaps the value; zero is continuous.
	Step  float64
	Marks []SliderMark
	// Height is the track length; zero is 160.
	Height float32
	// ShowValue shows the value beside the thumb while hovered, dragged or focused.
	ShowValue bool
	Format    func(float64) string
	Label     string
}

// VerticalSlider is a Slider standing up: max at the top, Up and Right raise it.
func VerticalSlider(value *ui.Signal[float64], opts VerticalSliderOptions) ui.Element {
	if value == nil {
		panic("mujica: VerticalSlider needs a value")
	}
	if !(opts.Height >= 0) || math.IsInf(float64(opts.Height), 1) {
		panic("mujica: VerticalSlider Height must be finite and >= 0")
	}
	g, _ := SliderSetup(opts.Min, opts.Max, opts.Step, opts.Marks, false)
	format, size, k := sliderFormat(opts.Format, g), core.FontSize(theme.CaptionSize), core.Tokens()
	track := core.Density().ControlHeight()
	w := track
	for _, m := range opts.Marks {
		if m.Label != "" {
			w += 40
			break
		}
	}
	root := SliderControl(value, g, ui.Vertical)
	root.Style(s.Width(w), s.Height(cmp.Or(opts.Height, 160)), s.Padding(SliderThumb/2, 0), s.Cursor(s.CursorPointer))
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	root.OnChange(func() { slog.Debug("mujica: vertical_slider changed", "label", opts.Label, "value", value.Peek()) })
	hover, held := sliderHeat(root)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		y := func(v float64) float32 {
			return r.Y + r.H - SliderThumb/2 - (r.H-SliderThumb)*float32((v-g.lo)/(g.hi-g.lo))
		}
		x, at, hot := r.X+track/2, y(value.Peek()), hover.Peek() || held.Peek()
		top, bot := y(g.hi), y(g.lo)
		rail := ui.Rect{X: x - SliderTrack/2, Y: top, W: SliderTrack, H: bot - top}
		p.Fill(rail, k.Border, 0)
		p.Border(rail, k.ControlBorder, 1, 0)
		p.Fill(ui.Rect{X: rail.X, Y: at, W: SliderTrack, H: bot - at}, k.AccentText, 0)
		for _, m := range opts.Marks {
			my := y(m.Value)
			p.Fill(ui.Rect{X: x + SliderTrack/2 + 2, Y: my - 0.5, W: 5, H: 1}, k.TextMuted, 0)
			if m.Label != "" {
				text := p.ShapeText(m.Label, s.FontSize(size), 0)
				p.Text(text, x+SliderTrack/2+10, my-text.Height/2, k.TextMuted)
			}
		}
		SliderThumbPaint(p, k, x, at, hot, root.FocusVisible())
		if opts.ShowValue && (hot || root.Focused()) {
			sliderBubblePaint(p, k, x, at, format(value.Peek()), size)
		}
	})
	ui.Effect(func() {
		value.Get()
		root.Repaint()
	})
	return root
}
