package diagram

import (
	s "github.com/egoist/mygo/style"

	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tokens maps Pele's tokens to Mujica's.
func tokens(k theme.Tokens) palette {
	series := internal.Palette(k)
	return palette{bg: k.Background, fg: k.Text, muted: k.TextMuted, line: k.Text, surface: k.Surface,
		alt: k.SurfaceHover, border: k.ControlBorder, accent: k.AccentText, critical: k.Danger, radius: theme.CardRadius,
		series: [8]s.Color{series[0], series[1], series[2], series[3], series[4], series[5], k.Danger, series[0].Mix(series[1], 0.5)}}
}
