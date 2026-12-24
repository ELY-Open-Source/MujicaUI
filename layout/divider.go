package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// dividerDiamond is the ornament's size in DIPs.
const dividerDiamond float32 = 7

// DividerOptions configure a Divider.
type DividerOptions struct {
	// Vertical draws a line down a row instead of across a column.
	Vertical bool
	// Label sits in the middle of a horizontal divider.
	Label string
	// Ornament draws the line in the ornament color with a single diamond in the middle; a Label replaces the diamond.
	Ornament bool
}

// Divider is a thin separating line. It never takes focus and its ornament is not read out.
func Divider(opts DividerOptions) ui.Element {
	if opts.Vertical && opts.Label != "" {
		panic("mujica: a vertical Divider cannot have a Label")
	}
	k := core.Tokens()
	line := k.Border
	if opts.Ornament {
		line = k.Ornament
	}
	across := s.Of(s.NoShrink(true), s.AlignSelf(s.Stretch))
	thin := s.Height(theme.BorderWidth)
	if opts.Vertical {
		thin = s.Width(theme.BorderWidth)
	}
	if opts.Label == "" && !opts.Ornament {
		return ui.Box().Style(across, thin, s.Background(line))
	}
	gap := core.Density().Unit() * 2
	if opts.Label == "" && !opts.Vertical {
		return ui.Box().Style(across, s.Height(dividerDiamond)).Draw(func(p *ui.Painter, r ui.Rect) {
			internal.RuleDiamond(p, r, gap+dividerDiamond/2, dividerDiamond, line)
		})
	}
	box := ui.Row
	if opts.Vertical {
		box = ui.Column
	}
	segment := func() { ui.Box().Style(s.Grow(1), s.Background(line), thin) }
	return box().Style(across, s.Gap(gap), s.Align(s.Center)).Children(func() {
		segment()
		if opts.Label != "" {
			ui.Text(opts.Label).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)),
				s.TextColor(k.TextMuted), s.SingleLine(true), s.NoShrink(true))
		} else {
			ui.Box().Style(s.Size(s.Length(dividerDiamond)), s.NoShrink(true)).Role(ui.RoleNone).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), k.Ornament)
				})
		}
		segment()
	})
}
