package feedback

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ProgressShape is how a progress indicator draws. The zero value is ProgressLinear.
type ProgressShape int

const (
	ProgressLinear ProgressShape = iota
	ProgressRing
)

// ProgressOptions configure a Progress.
type ProgressOptions struct {
	Shape ProgressShape
	// Indeterminate follows and shows work of unknown length; the value is ignored.
	Indeterminate func() bool
	// Label names the indicator and shows beside it; empty reads "Loading".
	Label     string
	ShowValue bool
	// Size is the ring diameter (48 DIP when zero) or the bar width (fills when zero).
	Size float32
}

// progressState is what a Progress binds: the value (-1 of unknown length), its caption and the eased fill.
type progressState struct {
	acc     func() float64
	caption func() string
	shown   *ui.Animated
}

// Progress shows work done, value 0 to 1; indeterminate ones hold still under reduced motion.
func Progress[V ui.FloatValue](value V, opts ProgressOptions) ui.Element {
	if opts.Shape != ProgressLinear && opts.Shape != ProgressRing {
		panic(fmt.Sprintf("mujica: unknown ProgressShape %d", int(opts.Shape)))
	}
	if core.IsNil(value) {
		panic("mujica: Progress requires non-nil value")
	}
	if !(opts.Size >= 0) || math.IsInf(float64(opts.Size), 1) {
		panic(fmt.Sprintf("mujica: Progress Size %v invalid", opts.Size))
	}
	read, unknown := core.Num(value), option(opts.Indeterminate)
	acc := ui.NewMemo(func() float64 {
		if unknown() {
			return -1
		}
		v := read()
		if math.IsNaN(v) || v < 0 || v > 1 {
			panic(fmt.Sprintf("mujica: Progress value %v outside 0..1", v))
		}
		return v
	})
	c := ui.Current()
	wait := core.Msg("progress.indeterminate")
	st := progressState{
		acc: acc.Get,
		caption: func() string {
			switch v := acc.Get(); {
			case v < 0 && c.Preferences().ReduceMotion:
				return wait
			case v >= 0 && opts.ShowValue:
				return strconv.Itoa(int(math.Round(v*100))) + "%"
			}
			return ""
		},
		// Reduced motion lands on the target at once.
		shown: ui.AnimateTo(func() float32 { return float32(max(0, acc.Get())) }, ui.Animation{Duration: theme.StateDuration}),
	}
	name := opts.Label
	if name == "" {
		name = core.Msg("loading")
	}
	if opts.Shape == ProgressRing {
		return progressRing(st, name, opts)
	}
	k := core.Tokens()
	u := core.Density().Unit()
	width := s.Width(s.Fill)
	if opts.Size > 0 {
		width = s.Width(s.Length(opts.Size))
	}
	return ui.Column().Style(s.Gap(u*1.5), width).Children(func() {
		ui.Show(func() bool { return opts.Label != "" || st.caption() != "" }, func() {
			ui.Row().Style(s.Gap(u * 2)).Children(func() {
				ui.Text(opts.Label).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1))
				ui.Text(st.caption).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
			})
		})
		bar := ui.ProgressBar(st.acc).Label(name).Style(s.Width(s.Fill), s.Height(s.Length(u*1.5)), s.Radius(theme.ControlRadius), s.Background(k.Border))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			switch {
			case acc.Peek() >= 0:
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * st.shown.Peek(), H: r.H}, k.AccentText, theme.ControlRadius)
			case p.ReduceMotion():
				p.Fill(r, k.AccentText, theme.ControlRadius)
			default:
				p.AnimationFrame()
				phase := float32(p.Now().UnixMilli()%1400) / 1400
				w := r.W * 0.3
				x := r.X - w + (r.W+w)*phase
				p.Clip(r, theme.ControlRadius, func() {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, k.AccentText, theme.ControlRadius)
				})
			}
		})
		ui.Effect(func() {
			acc.Get()
			st.shown.Get()
			bar.Repaint()
		})
	})
}

func progressRing(st progressState, name string, opts ProgressOptions) ui.Element {
	k := core.Tokens()
	u := core.Density().Unit()
	d := opts.Size
	if d == 0 {
		d = 48
	}
	c := ui.Current()
	stroke := max(3, d/10)
	size := core.FontSize(theme.CaptionSize)
	inside := ui.NewMemo(func() bool {
		text := st.caption()
		if text == "" || st.acc() < 0 {
			return false
		}
		l := c.ShapeText(text, s.FontSize(size), 0)
		return l.Width+4 <= d-2*stroke && l.Height <= d-2*stroke
	})
	outside := func() string {
		if inside.Get() {
			return ""
		}
		return st.caption()
	}
	return ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
		ring := ui.ProgressBar(st.acc).Label(name).Style(s.Size(s.Length(d), s.Length(d)), s.MinWidth(0), s.Radius(0),
			s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Center))
		ring.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := snap(p, r.X+r.W/2), snap(p, r.Y+r.H/2), snap(p, (r.W-stroke)/2)
			var track ui.Path
			track.Circle(cx, cy, rad)
			p.StrokePath(&track, stroke, k.Border)
			switch {
			case st.acc() >= 0:
				if shown := st.shown.Peek(); shown > 0 {
					p.StrokePath(core.ProgressArc(cx, cy, rad, 0, shown), stroke, k.AccentText)
				}
			case p.ReduceMotion():
				p.StrokePath(&track, stroke, k.AccentText)
			default:
				p.AnimationFrame()
				start := float32(p.Now().UnixMilli()%1200) / 1200
				p.StrokePath(core.ProgressArc(cx, cy, rad, start, start+0.25), stroke, k.AccentText)
			}
		})
		ui.Effect(func() {
			st.acc()
			st.shown.Get()
			ring.Repaint()
		})
		ring.Children(func() {
			ui.Show(inside, func() {
				ui.Text(st.caption).Style(s.FontSize(size), s.FontFeatures("tnum"), s.TextColor(k.Text))
			})
		})
		ui.Show(func() bool { return opts.Label != "" || outside() != "" }, func() {
			ui.Column().Children(func() {
				if opts.Label != "" {
					ui.Text(opts.Label).Style(s.TextColor(k.Text))
				}
				ui.Show(func() bool { return outside() != "" }, func() {
					ui.Text(outside).Style(s.TextColor(k.TextMuted), s.FontSize(size), s.FontFeatures("tnum"))
				})
			})
		})
	})
}
