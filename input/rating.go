package input

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RatingOptions configure a Rating. Max is 5 and Step 1 when zero; both are read once.
type RatingOptions struct {
	Max int
	// Step is the smallest change, such as 0.5 for half stars; it must divide 1.
	Step float64
	// ReadOnly follows.
	ReadOnly func() bool
	// Label names the rating; empty uses the built-in "Rating".
	Label string
	// ShowValue prints "3.5 / 5" beside the stars.
	ShowValue bool
}

// Rating shows value as stars and lets the pointer and arrows set it in steps.
func Rating(value *ui.Signal[float64], opts RatingOptions) ui.Element {
	if value == nil {
		panic(titled("Rating", opts.Label) + " requires non-nil value signal")
	}
	n, step := opts.Max, opts.Step
	if n == 0 {
		n = 5
	}
	if step == 0 {
		step = 1
	}
	if n < 0 || step < 0 || step > 1 || math.Abs(1/step-math.Round(1/step)) > 1e-9 {
		panic(fmt.Sprintf("mujica: Rating Max %d, Step %v: Max must be positive and Step divide 1", opts.Max, opts.Step))
	}
	k, d, readOnly := core.Tokens(), core.Density(), optional(opts.ReadOnly)
	label, words := opts.Label, core.Msg("rating.value")
	if label == "" {
		label = core.Msg("rating.label")
	}
	plain := func() string { return strconv.FormatFloat(value.Get(), 'f', -1, 64) }
	root := ui.Row().Style(s.Align(s.Center), s.Gap(d.Unit()*2), s.NoShrink(true), s.Radius(theme.ControlRadius),
		s.When(func() bool { return !readOnly() }, s.Cursor(s.CursorPointer)))
	set := func(v float64) {
		from := value.Peek()
		v = math.Max(0, math.Min(float64(n), math.Round(v/step)*step))
		if v != from {
			slog.Debug("mujica: rating changed", "from", from, "to", v)
			value.Set(v)
			root.SetChanged()
		}
	}
	root.Role(ui.RoleSlider).Focusable().Label(label).ReadOnly(readOnly).Range(0, float64(n), value).Step(step).
		Description(func() string { return fmt.Sprintf(words, plain(), n) })
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || readOnly() {
			return false
		}
		switch ev.Key {
		case ui.KeyRight, ui.KeyUp:
			set(value.Peek() + step)
		case ui.KeyLeft, ui.KeyDown:
			set(value.Peek() - step)
		case ui.KeyHome:
			set(0)
		case ui.KeyEnd:
			set(float64(n))
		default:
			return false
		}
		return true
	})
	return root.Children(func() {
		ratingStars(value, n, step, readOnly, set, k)
		if opts.ShowValue {
			ui.Text(func() string { return fmt.Sprintf("%s / %d", plain(), n) }).
				Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
		}
	})
}

// ratingStars draws the stars, a preview under the pointer, and hands set what a press or drag points at.
func ratingStars(value *ui.Signal[float64], n int, step float64, readOnly func() bool, set func(float64), k theme.Tokens) {
	size := core.Density().ControlHeight() * 0.6
	// Each star sits centered in a hit area of at least the minimum size.
	hit := max(size, theme.MinHitSize)
	at := func(x float32) float64 { return math.Ceil(float64(x/hit)/step-1e-9) * step }
	over, held := ui.NewSignal(math.NaN()), ui.NewSignal(false)
	stars := ui.Box().Style(s.Size(s.Length(hit*float32(n)), s.Length(hit)), s.NoShrink(true))
	stars.OnPointerMove(func(x, _ float32) { over.Set(at(x)) }).OnHover(func(in bool) {
		if !in {
			over.Set(math.NaN())
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		down := ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove
		held.Set(down)
		over.Set(at(ev.X))
		if down && !readOnly() {
			set(at(ev.X))
		}
	}).Draw(func(p *ui.Painter, r ui.Rect) {
		shown, fill := value.Peek(), k.AccentText
		if v := over.Peek(); !math.IsNaN(v) && !held.Peek() && !p.Disabled() && !ui.Untrack(readOnly) {
			shown, fill = math.Max(step, math.Min(float64(n), v)), k.AccentText.Alpha(0.6)
		}
		for i := range n {
			cell := ui.Rect{X: r.X + float32(i)*hit + (hit-size)/2, Y: r.Y + (hit-size)/2, W: size, H: size}
			path := ratingStar(cell)
			p.StrokePath(path, 1.25, k.ControlBorder)
			part := float32(math.Max(0, math.Min(1, shown-float64(i))))
			if part > 0 {
				p.Clip(ui.Rect{X: cell.X, Y: cell.Y, W: cell.W * part, H: cell.H}, 0, func() {
					p.FillPath(path, fill)
					p.StrokePath(path, 1.25, fill)
				})
			}
		}
	})
	ui.Effect(func() {
		value.Get()
		over.Get()
		held.Get()
		readOnly()
		stars.Repaint()
	})
}

// ratingStar returns a five-pointed star inset in r.
func ratingStar(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer := r.W * 0.42
	inner := outer * 0.45
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	return &p
}
