package theme

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
)

// Contrast returns the WCAG contrast ratio of two opaque, resolved colors.
func Contrast(a, b s.Color) float64 {
	if a.Themed() || b.Themed() {
		panic("theme: Contrast of a color the theme decides")
	}
	for _, c := range []s.Color{a, b} {
		if c.A != 255 {
			panic(fmt.Sprintf("theme: Contrast requires opaque colors (got alpha %d, want 255)", c.A))
		}
	}
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(c s.Color) float64 {
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func channel(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}
