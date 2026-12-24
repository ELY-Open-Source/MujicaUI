package internal

import (
	"bytes"
	"image"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/reports"
)

// TestPathsDrawAlikeInAnyOrder holds what snapshots rely on: a path's pixels do not depend on what drew before it.
func TestPathsDrawAlikeInAnyOrder(t *testing.T) {
	const cell, n = 24, 60
	at := func(i int) float32 { return cell/2 + float32(i)*0.037 }
	draw := func(order []int) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(cell*n, cell*2)).Draw(func(p *ui.Painter, _ ui.Rect) {
				for _, i := range order {
					x := float32(i * cell)
					Marker(p, i%5, x+at(i), at(n-i), 10.8, s.RGB(0, 0, 0))
					var arc ui.Path
					Arc(&arc, x+at(i), cell+at(i), 7.3, 0.3, 4.1, true)
					p.StrokePath(&arc, 1.5, s.RGB(0, 0, 0))
				}
			})
		}, cell*n, cell*2)
		defer tt.Close()
		if err := reports.Of(tt); err != nil {
			t.Error(err)
		}
		return tt.Image()
	}
	crop := func(img *image.RGBA, i int) []byte {
		var b []byte
		for y := range cell * 2 {
			o := img.PixOffset(i*cell, y)
			b = append(b, img.Pix[o:o+4*cell]...)
		}
		return b
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	forward := draw(order)
	slices.Reverse(order)
	backward := draw(order)
	pictures := map[string]bool{}
	for i := range n {
		alone := crop(draw([]int{i}), i)
		if !bytes.Equal(alone, crop(forward, i)) || !bytes.Equal(alone, crop(backward, i)) {
			t.Errorf("cell %d depends on what drew before it", i)
		}
		pictures[string(alone)] = true
	}
	if len(pictures) < n/2 {
		t.Fatalf("only %d different pictures: the cells tell nothing apart", len(pictures))
	}
}
