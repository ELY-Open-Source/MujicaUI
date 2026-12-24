package diagram

import (
	"context"

	pele "github.com/Broderick-Westrope/pele-go"
	_ "github.com/Broderick-Westrope/pele-go/all"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// measurer measures labels in the fonts that draw them.
type measurer struct{ font string }

func (m measurer) Width(text string, size float64, st pele.Style) float64 {
	family, d, weight := m.font, float32(size), 0
	if st&pele.Mono != 0 {
		family = "monospace"
	}
	if st&(pele.Sub|pele.Sup) != 0 {
		d /= 1.2
	}
	if st&pele.Bold != 0 {
		weight = bold
	}
	look := s.Of(s.Font(family), s.FontSize(d), s.FontWeight(weight), s.Italic(st&pele.Italic != 0))
	return float64(ui.ShapeText(text, look, 0).Width)
}

// render lays Mermaid source out and reads the drawing.
func render(source string, pal palette, size float32, font string) (*scene, error) {
	off := false
	res, err := pele.Render(context.Background(), source, pele.Options{
		Measurer: measurer{font}, FontSize: pele.Ptr(float64(size)), Links: &off, Images: &off})
	if err != nil {
		return nil, err
	}
	return parse(res.SVG, pal, size, font)
}
