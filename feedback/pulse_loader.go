package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PulseLoader shows one dot gently breathing, without a halo.
func PulseLoader(opts LoaderOptions) ui.Element {
	return loaderMark(opts, "pulse_loader", 1, 1600, func(p *ui.Painter, r ui.Rect, t float64, col s.Color, still bool) {
		s, a := float32(1), float32(1)
		if !still {
			w := loaderWave(t)
			s, a = 0.6+0.4*w, 0.55+0.45*w
		}
		var dot ui.Path
		dot.Circle(r.X+r.W/2, r.Y+r.H/2, snap(p, r.H*0.4*s))
		p.FillPath(&dot, col.Alpha(a))
	})
}
