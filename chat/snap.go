package chat

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// chatSnap moves v to a quarter of a device pixel.
func chatSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
