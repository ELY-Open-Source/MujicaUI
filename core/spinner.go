package core

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal"
)

// SpinnerOptions configure a Spinner. Size is 16 DIPs when zero.
type SpinnerOptions struct {
	Size float32
	// Label is read out and shown beside the mark, and followed; nil or empty uses "Loading".
	Label     func() string
	ShowLabel bool
	// Color paints the mark; unset or transparent uses AccentText.
	Color s.Color
}

// Spinner turns four diamonds only while painted; hidden or under reduced motion it stops.
func Spinner(opts SpinnerOptions) ui.Element {
	loading := Msg("loading")
	label := func() string {
		if opts.Label != nil {
			if text := opts.Label(); text != "" {
				return text
			}
		}
		return loading
	}
	size := opts.Size
	if !(size >= 0) || math.IsInf(float64(size), 1) {
		panic(fmt.Sprintf("mujica: Spinner %s invalid Size %v (finite >=0; 0 means 16)", label(), size))
	}
	if size == 0 {
		size = 16
	}
	accent := Tokens().AccentText
	return ui.Row().Style(s.Gap(Density().Unit()*2), s.Align(s.Center)).Children(func() {
		// MyGo's spinner carries the progress role.
		ui.Spinner().Label(label).Style(s.Width(size), s.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
			color := opts.Color
			// The theme decides the alpha of a symbol or a pair.
			if p.Theme().Resolve(color).A == 0 {
				color = accent
			}
			spinnerMark(p, r, color)
		})
		if opts.ShowLabel {
			ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
}

func spinnerMark(p *ui.Painter, r ui.Rect, color s.Color) {
	turn := 0.0
	if !p.ReduceMotion() {
		turn = float64(p.Now().UnixMilli()%1200) / 1200
		p.AnimationFrame()
	}
	cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W*0.32
	for i := range 4 {
		a := 2 * math.Pi * (turn + float64(i)/4)
		x := cx + rad*float32(math.Cos(a))
		y := cy + rad*float32(math.Sin(a))
		p.FillPath(internal.Diamond(x, y, r.W*0.3), color.Alpha(1-float32(i)*0.22))
	}
}
