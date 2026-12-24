package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// VoiceWaveformOptions configure a VoiceWaveform.
type VoiceWaveformOptions struct {
	// Silence sets the quiet threshold; zero means 0.05.
	Silence float32
	// SilentFor sets consecutive quiet samples; zero means 20.
	SilentFor int
	// Width sets waveform width; zero means 200 DIPs.
	Width float32
}

// VoiceWaveform draws recent input levels and a silence hint.
func VoiceWaveform[V ui.ListValue[float32]](levels V, opts VoiceWaveformOptions) ui.Element {
	if opts.Silence < 0 || opts.Silence >= 1 || opts.SilentFor < 0 || opts.Width < 0 {
		panic("mujica: VoiceWaveform needs 0 <= Silence < 1 and non-negative SilentFor and Width")
	}
	if core.IsNil(levels) {
		panic("mujica: VoiceWaveform requires non-nil levels")
	}
	read := core.List[float32](levels)
	all := ui.NewMemoFunc(func() []float32 {
		list := read()
		for _, v := range list {
			if !(v >= 0 && v <= 1) {
				panic("mujica: VoiceWaveform levels must be from 0 to 1")
			}
		}
		return list
	}, func(_, _ []float32) bool { return false })
	silence, need, w := opts.Silence, opts.SilentFor, opts.Width
	if silence == 0 {
		silence = 0.05
	}
	if need == 0 {
		need = 20
	}
	if w == 0 {
		w = 200
	}
	k := core.Tokens()
	u := core.Density().Unit()
	silent := func() bool {
		list := all.Get()
		if len(list) < need {
			return false
		}
		for _, v := range list[len(list)-need:] {
			if v >= silence {
				return false
			}
		}
		return true
	}
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleMeter).Label(core.Msg("voice_waveform.label"))
	return row.Children(func() {
		box := ui.Box().Style(s.Size(w, 28), s.NoShrink(true))
		box.Draw(func(p *ui.Painter, b ui.Rect) {
			list := ui.Untrack(all.Get)
			n := int((b.W + audioBarGap) / (audioBarWidth + audioBarGap))
			cy := b.Y + b.H/2
			for i := range n {
				// The newest sample sits at the right edge.
				j := len(list) - n + i
				v := float32(0)
				if j >= 0 {
					v = list[j]
				}
				h := max(2, v*(b.H-4))
				col := k.AccentText
				if v < silence {
					col = k.TextMuted.Alpha(0.55)
				}
				x := b.X + float32(i)*(audioBarWidth+audioBarGap)
				p.Fill(ui.Rect{X: x, Y: cy - h/2, W: audioBarWidth, H: h}, col, 1)
			}
		})
		ui.Effect(func() {
			all.Get()
			box.Repaint()
		})
		ui.Show(silent, func() {
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(k.Warning)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("mic-off")).Style(s.Size(14, 14))
				ui.Text(core.Msg("voice_waveform.silent")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			})
		})
	})
}
