package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ShimmerOptions configure a Shimmer placeholder.
type ShimmerOptions struct {
	// Width fills the parent when zero.
	Width float32
	// Height is ControlHeight when zero.
	Height float32
	// Label is read out while loading; empty means "Loading".
	Label string
}

// Shimmer sweeps a placeholder while loading, then builds content.
func Shimmer[V ui.BoolValue](loading V, opts ShimmerOptions, content func()) ui.Element {
	if !(opts.Width >= 0) || !(opts.Height >= 0) || math.IsInf(float64(opts.Width+opts.Height), 1) {
		panic("mujica: Shimmer size must be finite and not negative")
	}
	if core.IsNil(loading) {
		panic("mujica: Shimmer requires non-nil loading")
	}
	busy := boolOf(loading)
	k := core.Tokens()
	h := opts.Height
	if h == 0 {
		h = core.Density().ControlHeight()
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("shimmer.loading")
	}
	width := s.Width(s.Fill)
	if opts.Width > 0 {
		width = s.Width(s.Length(opts.Width))
	}
	return ui.Column().Style(s.Align(s.Stretch)).Children(func() {
		ui.Show(busy, func() {
			e := ui.Column().Style(s.Height(s.Length(h)), s.Align(s.Stretch), width).Role(ui.RoleProgress).Label(label)
			e.Children(func() {
				ui.Box().Style(s.Grow(1)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, placeholderFill(p, k), theme.CardRadius)
					if p.ReduceMotion() {
						return
					}
					p.AnimationFrame()
					t := float32(p.Now().UnixMilli()%1600) / 1600
					band := max(r.W*0.25, 24)
					x := snap(p, r.X-band+(r.W+band)*t)
					p.Clip(r, theme.CardRadius, func() {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: band, H: r.H}, k.Surface.Alpha(0.55), 0)
					})
				})
			})
		}, func() {
			if content != nil {
				content()
			}
		})
	})
}
