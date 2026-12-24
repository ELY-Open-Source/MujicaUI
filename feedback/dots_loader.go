package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LoaderOptions configure the loaders: DotsLoader, BarsLoader, PulseLoader, OrbitLoader and WaveLoader.
type LoaderOptions struct {
	// Size is the mark's height in DIPs; zero means 16.
	Size float32
	// Label is read out; empty means "Loading".
	Label     string
	ShowLabel bool
	// Color paints the mark; zero uses AccentText.
	Color s.Color
}

// loaderDraw paints phase t; still enables reduced motion.
type loaderDraw func(p *ui.Painter, r ui.Rect, t float64, col s.Color, still bool)

// loaderMark builds a loader that repaints only while painted.
func loaderMark(opts LoaderOptions, key string, aspect float32, period int64, draw loaderDraw) ui.Element {
	if !(opts.Size >= 0) || math.IsInf(float64(opts.Size), 1) {
		panic("mujica: loader Size must be finite and not negative")
	}
	k := core.Tokens()
	size := opts.Size
	if size == 0 {
		size = 16
	}
	label := opts.Label
	if label == "" {
		label = core.Msg(key + ".loading")
	}
	c := ui.Current()
	still := ui.NewMemo(func() bool { return c.Preferences().ReduceMotion })
	row := ui.Row().Style(s.Gap(core.Density().Unit()*2), s.Align(s.Center), s.Shrink(0)).Role(ui.RoleProgress).Label(label)
	return row.Children(func() {
		mark := ui.Box().Style(s.Size(s.Length(size*aspect), s.Length(size)), s.Shrink(0)).Role(ui.RoleNone)
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			col := opts.Color
			// The theme decides the alpha of a symbol or a pair.
			if p.Theme().Resolve(col).A == 0 {
				col = k.AccentText
			}
			t, rest := 0.0, p.ReduceMotion()
			if !rest {
				t = float64(p.Now().UnixMilli()%period) / float64(period)
				p.AnimationFrame()
			}
			draw(p, r, t, col, rest)
		})
		ui.Effect(func() {
			still.Get()
			mark.Repaint()
		})
		// Reduced motion shows the words, as the mark stands still.
		ui.Show(func() bool { return opts.ShowLabel || still.Get() }, func() {
			ui.Text(label).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		})
	})
}

// loaderWave rises and falls between 0 and 1.
func loaderWave(t float64) float32 { return float32(0.5 - 0.5*math.Cos(2*math.Pi*t)) }

// DotsLoader shows three dots lighting up in turn.
func DotsLoader(opts LoaderOptions) ui.Element {
	return loaderMark(opts, "dots_loader", 2.5, 1200, func(p *ui.Painter, r ui.Rect, t float64, col s.Color, still bool) {
		d := r.H * 0.36
		for i := range 3 {
			a := float32(1)
			if !still {
				a = 0.3 + 0.7*loaderWave(t-float64(i)/6)
			}
			var dot ui.Path
			cx := r.X + r.W*(float32(i)+0.5)/3
			dot.Circle(cx, r.Y+r.H/2, d/2)
			p.FillPath(&dot, col.Alpha(a))
		}
	})
}

// snap rounds v to MyGo's quarter-device-pixel path cache grid.
func snap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
