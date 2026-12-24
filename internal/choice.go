package internal

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CheckState is what a drawn check box shows.
type CheckState int

const (
	Unchecked CheckState = iota
	Checked
	Mixed
)

// CheckBox paints a square check box filling r: a tick, a dash for mixed.
func CheckBox(p *ui.Painter, r ui.Rect, state CheckState, k theme.Tokens, hover bool) {
	if state < Unchecked || state > Mixed {
		panic(fmt.Sprintf("internal: CheckBox invalid state %d (0 to 2)", state))
	}
	if state == Unchecked {
		bg := k.Surface
		if hover {
			bg = k.SurfaceHover
		}
		p.Fill(r, bg, theme.ControlRadius)
		p.Border(r, k.ControlBorder, theme.BorderWidth, theme.ControlRadius)
		return
	}
	bg := k.Accent
	if hover {
		bg = k.AccentHover
	}
	p.Fill(r, bg, theme.ControlRadius)
	mark := "check"
	if state == Mixed {
		mark = "minus"
	}
	in := r.W * 0.12
	Mark(p, ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, mark, k.OnAccent)
}

// Mark paints the Lucide icon name in r.
func Mark(p *ui.Painter, r ui.Rect, name string, c s.Color) {
	p.Icon(icons.Must(name), r, c)
}
