package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BarsLoader shows four bars rising and falling in turn.
func BarsLoader(opts LoaderOptions) ui.Element {
	return loaderMark(opts, "bars_loader", 1.25, 1000, func(p *ui.Painter, r ui.Rect, t float64, col s.Color, still bool) {
		w := r.W / 7
		for i := range 4 {
			h := float32(0.6)
			if !still {
				h = 0.3 + 0.7*loaderWave(t-float64(i)/8)
			}
			bh := snap(p, r.H*h)
			x := r.X + float32(i)*w*2
			p.Fill(ui.Rect{X: x, Y: snap(p, r.Y+(r.H-bh)/2), W: w, H: bh}, col, 1)
		}
	})
}
