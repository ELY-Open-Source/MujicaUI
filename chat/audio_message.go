package chat

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AudioMessageOptions describe a voice message the caller plays.
type AudioMessageOptions struct {
	// Duration is the length; required.
	Duration time.Duration
	// Playing follows; nil is paused.
	Playing func() bool
	// Waveform holds loudness samples from 0 to 1; empty draws a flat line.
	Waveform []float32
	// OnToggle runs on a press of play or pause.
	OnToggle func()
}

// audioBarWidth and audioBarGap space the waveform's bars.
const audioBarWidth, audioBarGap float32 = 2, 2

// AudioMessage shows a voice bar: play button, waveform with progress, and times; position is how far playback has gone.
func AudioMessage(position *ui.Signal[time.Duration], opts AudioMessageOptions) ui.Element {
	if position == nil {
		panic("mujica: AudioMessage requires non-nil position")
	}
	const bounds = "mujica: AudioMessage needs 0 <= Position <= Duration and Duration > 0"
	if opts.Duration <= 0 {
		panic(bounds)
	}
	for _, v := range opts.Waveform {
		if !(v >= 0 && v <= 1) {
			panic("mujica: AudioMessage Waveform samples must be from 0 to 1")
		}
	}
	at := ui.NewMemo(func() time.Duration {
		p := position.Get()
		if p < 0 || p > opts.Duration {
			panic(bounds)
		}
		return p
	})
	k := core.Tokens()
	u := core.Density().Unit()
	playing := func() bool { return opts.Playing != nil && opts.Playing() }
	clock := func() string { return audioClock(at.Get()) + " / " + audioClock(opts.Duration) }
	root := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Padding(u, u*3, u, u), s.Width(300),
		s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	return root.Children(func() {
		core.IconAction(func() *ui.SVG {
			if playing() {
				return icons.Must("pause")
			}
			return icons.Must("play")
		}, func() string {
			if playing() {
				return core.Msg("audio_message.pause")
			}
			return core.Msg("audio_message.play")
		}, func() {
			slog.Debug("mujica: audio_message toggle", "playing", !ui.Untrack(playing))
			if opts.OnToggle != nil {
				opts.OnToggle()
			}
		})
		secs := ui.NewSignal(ui.Untrack(at.Get).Seconds())
		ui.Watch(at.Get, func(p, _ time.Duration) { secs.Set(p.Seconds()) })
		bar := ui.SliderBase(secs, 0, opts.Duration.Seconds()).Style(s.Grow(1), s.Height(theme.MinHitSize), s.Radius(theme.ControlRadius)).
			Label(core.Msg("audio_message.seek")).Description(clock)
		bar.OnChange(func() {
			to := time.Duration(secs.Peek() * float64(time.Second))
			if to == position.Peek() {
				return
			}
			position.Set(to)
			root.SetChanged()
			slog.Debug("mujica: audio_message seek", "at", to)
		})
		bar.Draw(func(p *ui.Painter, b ui.Rect) {
			frac := float32(ui.Untrack(at.Get).Seconds() / opts.Duration.Seconds())
			audioWave(p, b, opts.Waveform, frac, k)
		})
		ui.Effect(func() {
			at.Get()
			bar.Repaint()
		})
		ui.Text(clock).Style(s.FontFeatures("tnum"), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true), s.NoShrink(true))
	})
}

// audioWave draws bars, played ones in AccentText, with a position line so progress is not color alone.
func audioWave(p *ui.Painter, b ui.Rect, wave []float32, frac float32, k theme.Tokens) {
	n := int((b.W + audioBarGap) / (audioBarWidth + audioBarGap))
	if n <= 0 {
		return
	}
	cy := b.Y + b.H/2
	for i := range n {
		v := float32(0.12)
		if len(wave) > 0 {
			v = max(v, wave[i*len(wave)/n])
		}
		h := max(2, v*(b.H-8))
		x := b.X + float32(i)*(audioBarWidth+audioBarGap)
		col := k.TextMuted.Alpha(0.55)
		if (x-b.X)/b.W < frac {
			col = k.AccentText
		}
		p.Fill(ui.Rect{X: x, Y: cy - h/2, W: audioBarWidth, H: h}, col, 1)
	}
	at := chatSnap(p, b.X+b.W*frac)
	p.Fill(ui.Rect{X: at - 1, Y: b.Y + 2, W: 2, H: b.H - 4}, k.Text, 1)
}

// audioClock formats d as m:ss.
func audioClock(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
