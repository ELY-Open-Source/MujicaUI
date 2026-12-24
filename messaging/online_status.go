package messaging

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PresenceStatus is a person's availability. The zero value is offline.
type PresenceStatus int

const (
	PresenceOffline PresenceStatus = iota
	PresenceOnline
	PresenceAway
	PresenceBusy
)

func (p PresenceStatus) key() string {
	switch p {
	case PresenceOffline:
		return "online_status.offline"
	case PresenceOnline:
		return "online_status.online"
	case PresenceAway:
		return "online_status.away"
	case PresenceBusy:
		return "online_status.busy"
	}
	panic(fmt.Sprintf("mujica: unknown PresenceStatus %d", int(p)))
}

// OnlineStatusOptions configure an OnlineStatus.
type OnlineStatusOptions struct {
	// HideText keeps the shape, accessible name and tooltip.
	HideText bool
	// Size is the shape's diameter; zero means 10.
	Size float32
}

// OnlineStatus shows presence as a distinct shape plus its name.
func OnlineStatus(presence func() PresenceStatus, opts OnlineStatusOptions) ui.Element {
	if presence == nil {
		panic("mujica: OnlineStatus requires non-nil presence")
	}
	if opts.Size < 0 {
		panic("mujica: OnlineStatus Size must not be negative")
	}
	size := opts.Size
	if size == 0 {
		size = 10
	}
	names := map[PresenceStatus]string{}
	for p := PresenceOffline; p <= PresenceBusy; p++ {
		names[p] = core.Msg(p.key())
	}
	name := func() string {
		p := presence()
		p.key()
		return names[p]
	}
	k := core.Tokens()
	row := ui.Row().Style(s.Gap(core.Density().Unit()*1.5), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleStatus).Label(name)
	if opts.HideText {
		row.Tooltip(name)
	}
	return row.Children(func() {
		// The shape is remade as the presence changes, which repaints it.
		ui.DynamicOn(presence, func(p PresenceStatus) {
			ui.Box().Style(s.Size(size), s.NoShrink(true)).Draw(func(painter *ui.Painter, r ui.Rect) { presencePaint(painter, k, p, r) })
		})
		if !opts.HideText {
			ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		}
	})
}

func presencePaint(p *ui.Painter, k theme.Tokens, status PresenceStatus, r ui.Rect) {
	cx, cy := presenceSnap(p, r.X+r.W/2), presenceSnap(p, r.Y+r.H/2)
	rad := r.W / 2
	var disc ui.Path
	disc.Circle(cx, cy, rad)
	switch status {
	case PresenceOnline:
		p.FillPath(&disc, k.Success)
	case PresenceAway:
		p.FillPath(&disc, k.Warning)
		var bite ui.Path
		bite.Circle(cx-rad*0.45, cy-rad*0.45, rad*0.62)
		p.FillPath(&bite, k.Surface)
	case PresenceBusy:
		p.FillPath(&disc, k.Danger)
		p.Fill(ui.Rect{X: cx - rad*0.6, Y: cy - max(1, rad*0.18), W: rad * 1.2, H: max(2, rad*0.36)}, k.Surface, 0)
	default:
		p.StrokePath(&disc, max(1.5, rad*0.3), k.TextMuted)
	}
}

// presenceSnap rounds v to a quarter pixel, so small shapes paint alike wherever they sit.
func presenceSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
