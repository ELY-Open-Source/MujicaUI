package media

import (
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ImageCompareOptions configure an ImageCompare.
type ImageCompareOptions struct {
	// BeforeLabel and AfterLabel caption the sides; empty uses defaults.
	BeforeLabel, AfterLabel string
}

// ImageCompare shows before left of split, after right.
func ImageCompare(before, after ui.ImageSource, split *ui.Signal[float64], opts ImageCompareOptions) ui.Element {
	need(split, "mujica: ImageCompare requires non-nil value signal")
	ui.Effect(func() {
		if v := split.Get(); v < 0 || v > 1 || math.IsNaN(v) {
			panic("mujica: ImageCompare split outside 0..1")
		}
	})
	bw, bh := data.ViewerSize(before)
	data.ViewerSize(after)
	k := core.Tokens()
	bl, al := opts.BeforeLabel, opts.AfterLabel
	if bl == "" {
		bl = core.Msg("image_compare.before")
	}
	if al == "" {
		al = core.Msg("image_compare.after")
	}
	g, _ := input.SliderSetup(0, 1, 0.01, nil, false)
	root := input.SliderControl(split, g, ui.Horizontal).Label(bl + " / " + al)
	root.Style(s.Width(s.Fill), s.AspectRatio(bw/bh), s.Cursor(s.CursorResizeEW), s.Overflow(s.Clip), s.Radius(theme.ControlRadius))
	root.OnChange(func() { slog.Debug("mujica: image_compare split", "split", split.Peek()) })
	size := core.FontSize(theme.CaptionSize)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		x := r.X + r.W*float32(split.Peek())
		p.Image(after, r, ui.Cover)
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: x - r.X, H: r.H}, 0, func() { p.Image(before, r, ui.Cover) })
		compareTag(p, k, r.X+8, r.Y+8, bl, size)
		w := p.ShapeText(al, compareType(size), 0).Width
		compareTag(p, k, r.X+r.W-w-20, r.Y+8, al, size)
		p.Fill(ui.Rect{X: x - 1, Y: r.Y, W: 2, H: r.H}, k.Surface, 0)
		cy := r.Y + r.H/2
		p.FillPath(internal.Diamond(x, cy, 22), k.Surface)
		p.FillPath(internal.Diamond(x, cy, 16), k.AccentText)
		if root.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		split.Get()
		root.Repaint()
	})
	return root
}

func compareType(size float32) s.Attr {
	return s.Of(s.FontSize(size), s.LineHeight(theme.LineHeight))
}

// compareTag draws a caption chip at (x, y).
func compareTag(p *ui.Painter, k theme.Tokens, x, y float32, text string, size float32) {
	t := p.ShapeText(text, compareType(size), 0)
	b := ui.Rect{X: x, Y: y, W: t.Width + 12, H: t.Height + 4}
	p.Fill(b, k.Surface.Alpha(0.88), theme.ControlRadius)
	p.Text(t, b.X+6, b.Y+2, k.Text)
}
