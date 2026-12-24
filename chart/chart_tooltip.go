package chart

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartTooltipLine pairs readout text with an optional marker.
type ChartTooltipLine struct {
	Text  string
	Color s.Color
	Shape int
}

// ChartTooltip shows followed readouts beside a followed window point, avoiding edges, for as long as its caller lasts.
func ChartTooltip(at func() (x, y float32), lines func() []ChartTooltipLine) {
	if at == nil || lines == nil {
		panic("mujica: ChartTooltip needs a line")
	}
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	size := core.FontSize(theme.CaptionSize)
	pad, gap := u*2, float32(12)
	shape := func(i int, text string, width float32) *ui.TextLayout {
		return c.ShapeText(text, s.Of(s.FontSize(size), s.FontWeight(chartTipWeight(i))), width)
	}
	box := func() (left, top, w, h float32) {
		x, y := at()
		h = pad * 2
		all := lines()
		for i, l := range all {
			t := shape(i, l.Text, 0)
			tw := t.Width
			if l.Color != (s.Color{}) {
				tw += 14
			}
			w = max(w, tw)
		}
		w += pad * 2
		win := c.Size().Get()
		w = min(w, max(1, win.Width-8))
		for i, l := range all {
			width := max(1, w-2*pad)
			if l.Color != (s.Color{}) {
				width = max(1, width-14)
			}
			h += shape(i, l.Text, width).Height
		}
		h = min(h, max(1, win.Height-8))
		if x+gap+w <= win.Width-4 {
			left = max(4, x+gap)
		} else {
			left = max(4, min(x-gap-w, win.Width-4-w))
		}
		top = y + gap
		if top+h > win.Height-4 {
			top = y - gap - h
		}
		return left, max(4, min(top, win.Height-4-h)), w, h
	}
	// Read through a memo, the effect follows a signal even for fixed lines.
	listed := ui.NewMemoFunc(lines, nil)
	ui.Overlay(func() {
		tip := ui.Column().Role(ui.RoleNone).PassThrough(true)
		tip.Style(core.OverlayStyle(), s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			left, top, w, h := box()
			return s.Of(s.Left(left), s.Top(top), s.Size(s.Length(w), s.Length(h)))
		}))
		tip.Children(func() {
			ui.ScrollView().Style(s.Size(s.Fill, s.Fill), s.Padding(pad)).PassThrough(true).Children(func() {
				body := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					_, _, w, _ := box()
					inner, content := max(1, w-2*pad), float32(0)
					for i, l := range lines() {
						width := inner
						if l.Color != (s.Color{}) {
							width = max(1, width-14)
						}
						content += shape(i, l.Text, width).Height
					}
					return s.Size(s.Length(inner), s.Length(content))
				})).PassThrough(true)
				var now []ChartTooltipLine
				body.Draw(func(p *ui.Painter, r ui.Rect) {
					at := r.Y
					for i, l := range now {
						tx, width, marked := r.X, r.W, l.Color != (s.Color{})
						if marked {
							tx, width = tx+14, max(1, width-14)
						}
						t := p.ShapeText(l.Text, s.Of(s.FontSize(size), s.FontWeight(chartTipWeight(i))), width)
						if marked {
							internal.Marker(p, l.Shape, r.X+5, at+t.Height/2, 9, l.Color)
						}
						p.Text(t, tx, at, k.Text)
						at += t.Height
					}
				})
				ui.Effect(func() {
					now = listed.Get()
					body.Repaint()
				})
			})
		})
	})
}

// chartTipWeight sets the first line, the heading, in semibold.
func chartTipWeight(i int) s.Weight {
	if i == 0 {
		return s.Semibold
	}
	return s.Regular
}

// chartTipLines splits a readout into tooltip lines.
func chartTipLines(readout string) []ChartTooltipLine {
	var out []ChartTooltipLine
	for _, str := range strings.Split(readout, " · ") {
		out = append(out, ChartTooltipLine{Text: str})
	}
	return out
}
