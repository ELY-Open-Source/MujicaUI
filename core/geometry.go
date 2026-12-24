package core

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// ProgressArc is the arc from turn a to turn b, clockwise from twelve o'clock.
func ProgressArc(cx, cy, r, a, b float32) *ui.Path {
	if !finite(float64(a)) || !finite(float64(b)) {
		panic(fmt.Sprintf("mujica: ProgressArc invalid turns %v..%v (must be finite)", a, b))
	}
	var p ui.Path
	sweep := float64(b) - float64(a)
	if math.Abs(sweep) > 1 {
		sweep = math.Mod(sweep, 1) + math.Copysign(1, sweep) // more turns draw over the first
	}
	n := max(2, int(math.Ceil(math.Abs(sweep)*64)))
	for i := 0; i <= n; i++ {
		t := float64(a) + sweep*float64(i)/float64(n)
		x := cx + r*float32(math.Sin(2*math.Pi*t))
		y := cy - r*float32(math.Cos(2*math.Pi*t))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func Abs32(v float32) float32 { return float32(math.Abs(float64(v))) }
