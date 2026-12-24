package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// HeadingOptions configure a Heading; zero is level 1.
type HeadingOptions struct {
	// Level is 1, 2 or 3; zero means 1. It is read once.
	Level int
	// Subtitle follows and shows below the title in muted text; nil or empty shows none.
	Subtitle func() string
	// Divider draws an ornament rule with a center diamond below. It is read once.
	Divider bool
}

// Heading shows a serif title scaled with desktop text.
func Heading[T ui.StringValue](title T, opts HeadingOptions) ui.Element {
	if core.IsNil(title) {
		panic("mujica: Heading requires non-nil title")
	}
	size, u, ornament := headingSize(opts.Level), core.Density().Unit(), core.Tokens().Ornament
	return ui.Column().Style(s.Gap(u), s.NoShrink(true)).Children(func() {
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(size)), s.FontWeight(600),
			s.LineHeight(1.25), s.TextColor(s.Palette.Text))
		if sub := opts.Subtitle; sub != nil {
			ui.Text(sub).Hidden(func() bool { return sub() == "" }).
				Style(s.FontSize(core.FontSize(theme.BodySize)), s.LineHeight(theme.LineHeight), s.TextColor(s.Palette.TextMuted))
		}
		if opts.Divider {
			ui.Box().Style(s.Width(s.Fill), s.Height(9), s.MarginTop(u)).Draw(func(p *ui.Painter, r ui.Rect) {
				internal.RuleDiamond(p, r, 6, 7, ornament)
			})
		}
	})
}

func headingSize(level int) float32 {
	switch level {
	case 0, 1:
		return theme.H1Size
	case 2:
		return theme.H2Size
	case 3:
		return theme.H3Size
	}
	panic("mujica: Heading Level must be 1, 2 or 3")
}
