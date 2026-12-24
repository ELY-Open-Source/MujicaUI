package chat

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChatMode is how the assistant answers.
type ChatMode int

const (
	ModeChat ChatMode = iota
	ModeSearch
	ModeResearch
	ModeAgent
)

// chatModes names each mode's copy key and icon, in order.
var chatModes = [...][2]string{
	{"mode_selector.chat", "message-square"},
	{"mode_selector.search", "globe"},
	{"mode_selector.research", "telescope"},
	{"mode_selector.agent", "bot"},
}

// ModeSelectorOptions configure a ModeSelector.
type ModeSelectorOptions struct {
	// IconsOnly hides the labels, which then name the icons.
	IconsOnly bool
}

// ModeSelector switches conversation modes through clicks or arrow keys.
func ModeSelector(mode *ui.Signal[ChatMode], opts ModeSelectorOptions) ui.Element {
	if mode == nil {
		panic("mujica: unknown ChatMode")
	}
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	checked := func() int {
		m := mode.Get()
		if m < ModeChat || m > ModeAgent {
			panic("mujica: unknown ChatMode")
		}
		return int(m)
	}
	pick := ui.NewSignal(ui.Untrack(checked))
	ui.Watch(checked, func(v, _ int) { pick.Set(v) })
	root := ui.Row().Style(s.NoShrink(true))
	return root.Children(func() {
		parts := ui.SegmentedBase(pick)
		parts.Group.Style(s.Padding(2), s.Gap(2), s.Radius(theme.ControlRadius+2), s.Background(k.Background),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.MinHeight(d.ControlHeight())).Label(core.Msg("mode_selector.label"))
		parts.Group.OnChange(func() {
			mode.Set(ChatMode(pick.Peek()))
			slog.Debug("mujica: mode_selector changed", "mode", pick.Peek())
			root.SetChanged()
		})
		parts.Group.Children(func() {
			for i, m := range chatModes {
				label := core.Msg(m[0])
				on := func() bool { return pick.Get() == i }
				seg := parts.Segment().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.MinWidth(theme.MinHitSize),
					s.Padding(0, u*3), s.Gap(u*1.5), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted), core.Ease(),
					s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text)),
					s.When(on, s.Background(k.Selection), s.TextColor(k.AccentText), s.FontWeight(600),
						s.Hover(s.Background(k.Selection), s.TextColor(k.AccentText)))).Label(label)
				seg.Draw(func(p *ui.Painter, r ui.Rect) {
					if ui.Untrack(on) {
						p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + r.H - 3, W: r.W - 8, H: 2}, k.AccentText, 0)
					}
				})
				ui.Effect(func() {
					on()
					seg.Repaint()
				})
				if opts.IconsOnly {
					seg.Tooltip(label)
				}
				seg.Children(func() {
					ui.Icon(icons.Must(m[1])).Style(s.Size(16, 16))
					if !opts.IconsOnly {
						ui.Text(label).Style(s.SingleLine(true))
					}
				})
			}
		})
	})
}
