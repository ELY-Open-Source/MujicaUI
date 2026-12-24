package chat

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ThinkingIndicatorOptions configure a ThinkingIndicator.
type ThinkingIndicatorOptions struct {
	// Phase is the caller's stage text; nil or empty uses "Thinking".
	Phase func() string
}

// ThinkingIndicator shows rising diamonds and a phase, still when reduced.
func ThinkingIndicator(opts ThinkingIndicatorOptions) ui.Element {
	c, k := ui.Current(), core.Tokens()
	d := core.Density()
	phase := func() string {
		if opts.Phase != nil {
			if text := opts.Phase(); text != "" {
				return text
			}
		}
		return core.Msg("thinking_indicator.thinking")
	}
	text := func() string {
		if c.Preferences().ReduceMotion {
			return phase() + "…"
		}
		return phase()
	}
	row := ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(d.ControlHeight())).Role(ui.RoleStatus).Label(phase)
	return row.Children(func() {
		ui.Box().Style(s.Size(30, 14), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			still := p.ReduceMotion()
			t := 0.0
			if !still {
				t = float64(p.Now().UnixMilli()%1200) / 1200
				p.AnimationFrame()
			}
			for i := range 3 {
				lift := float32(0)
				alpha := float32(1)
				if !still {
					at := math.Mod(t-float64(i)*0.18+1, 1)
					wave := float32(math.Max(0, math.Sin(at*2*math.Pi)))
					lift, alpha = wave*3, 0.45+0.55*wave
				}
				x := chatSnap(p, r.X+5+float32(i)*10)
				y := chatSnap(p, r.Y+r.H/2-lift)
				p.FillPath(internal.Diamond(x, y, 7), k.AccentText.Alpha(alpha))
			}
		})
		ui.Text(text).Style(s.FontSize(core.FontSize(theme.BodySize)), s.TextColor(k.TextMuted), s.Italic(true))
	})
}
