package display

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IconTone is an icon's semantic color; zero inherits text color.
type IconTone int

const (
	IconInherit IconTone = iota
	IconMuted
	IconAccent
	IconSuccess
	IconWarning
	IconDanger
	IconInfo
)

// IconOptions configure an Icon.
type IconOptions struct {
	// Size is width and height in DIPs; zero means 16.
	Size float32
	Tone IconTone
	// Label names the icon for assistive technology; empty hides it.
	Label string
}

// Icon shows a named icon; missing ones show a fallback.
func Icon(name string, opts IconOptions) ui.Element {
	if name == "" {
		panic("mujica: Icon needs a name")
	}
	size := opts.Size
	if size < 0 {
		panic("mujica: Icon Size must not be negative")
	}
	if size == 0 {
		size = 16
	}
	svg, ok := icons.Get(name)
	if !ok {
		return iconMissing(name, size)
	}
	// This base replaces MyGo's, which centers the icon whatever its parent says.
	e := ui.Icon(svg).BaseStyle(s.NoShrink(true)).Style(s.Size(size))
	if col, set := iconColor(core.Tokens(), opts.Tone); set {
		e.Style(s.TextColor(col))
	}
	if opts.Label != "" {
		e.Label(opts.Label)
	}
	return e
}

func iconMissing(name string, size float32) ui.Element {
	slog.Warn("mujica: icon missing", "name", name)
	text := fmt.Sprintf(core.Msg("icon.missing"), name)
	e := ui.Box().Style(s.Size(size), s.NoShrink(true)).Role(ui.RoleImage).Label(text).Tooltip(text)
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		in := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
		p.StrokeDashed(in, s.Palette.Danger, theme.ControlRadius, 1)
		p.Line(in.X+3, in.Y+3, in.X+in.W-3, in.Y+in.H-3, 1, s.Palette.Danger)
	})
}

func iconColor(k theme.Tokens, t IconTone) (s.Color, bool) {
	switch t {
	case IconInherit:
		return s.Color{}, false
	case IconMuted:
		return k.TextMuted, true
	case IconAccent:
		return k.AccentText, true
	case IconSuccess:
		return k.Success, true
	case IconWarning:
		return k.Warning, true
	case IconDanger:
		return k.Danger, true
	case IconInfo:
		return k.Info, true
	}
	panic(fmt.Sprintf("mujica: unknown IconTone %d", t))
}
