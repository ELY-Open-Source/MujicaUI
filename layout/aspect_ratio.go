package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AspectRatioOptions configure an AspectRatio.
type AspectRatioOptions struct {
	// Ratio is width over height; zero is 1.
	Ratio float32
}

// aspectRatioRoom places frame in the middle of the room, as large as fits.
type aspectRatioRoom struct {
	frame *ui.Element
	ratio float32
}

// ContentSize is zero: the room's size never comes from the frame.
func (a aspectRatioRoom) ContentSize() (w, h float32) { return 0, 0 }

func (a aspectRatioRoom) Place(w, h float32) {
	fw := min(w, h*a.ratio)
	fh := fw / a.ratio
	a.frame.Place((w-fw)/2, (h-fh)/2, fw, fh)
}

// AspectRatio centers the largest Ratio frame that fits; the child is centered, not stretched.
func AspectRatio(opts AspectRatioOptions, child func()) ui.Element {
	if !(opts.Ratio >= 0) {
		panic("mujica: AspectRatio Ratio must be positive")
	}
	if child == nil {
		panic("mujica: AspectRatio needs a child")
	}
	r := opts.Ratio
	if r == 0 {
		r = 1
	}
	return ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center)).Children(func() {
		var frame ui.Element
		// As high as its width asks, less where the parent's height ends.
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(r), s.MinHeight(0)).Placer(aspectRatioRoom{&frame, r}).Children(func() {
			frame = ui.Box().Style(s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip)).Children(child)
		})
	})
}
