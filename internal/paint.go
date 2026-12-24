// Package internal holds drawing shared by MujicaUI components.
package internal

import "github.com/egoist/mygo/ui"

// Diamond returns a rhombus of size s centered at (cx, cy).
func Diamond(cx, cy, s float32) *ui.Path {
	var p ui.Path
	h := s / 2
	p.MoveTo(cx, cy-h)
	p.LineTo(cx+h, cy)
	p.LineTo(cx, cy+h)
	p.LineTo(cx-h, cy)
	p.Close()
	return &p
}
