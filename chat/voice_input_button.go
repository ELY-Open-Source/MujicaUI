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

// VoiceInputOptions describe the caller's recording.
type VoiceInputOptions struct {
	// Recording shows the stop state and the time since Started.
	Recording func() bool
	Started   func() time.Time
	// Denied shows that microphone access failed; the button then retries.
	Denied func() bool
}

// voiceState is what a VoiceInputButton shows.
type voiceState struct {
	recording, denied bool
	started           time.Time
}

// VoiceInputButton requests recording changes and displays elapsed time; onPress asks to start or stop for the current state.
func VoiceInputButton(onPress func(), opts VoiceInputOptions) ui.Element {
	if onPress == nil {
		panic("mujica: VoiceInputButton requires non-nil onPress")
	}
	state := ui.NewMemo(func() voiceState {
		st := voiceState{recording: opts.Recording != nil && opts.Recording(), denied: opts.Denied != nil && opts.Denied()}
		if opts.Started != nil {
			st.started = opts.Started()
		}
		if st.recording && (st.started.IsZero() || st.denied) {
			panic("mujica: VoiceInputButton recording needs Started and no Denied")
		}
		return st
	})
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	now := ui.NewSignal(c.Now())
	var stop func()
	var tick func()
	halt := func() {
		if stop != nil {
			stop()
			stop = nil
		}
	}
	tick = func() {
		halt()
		st := ui.Untrack(state.Get)
		if !st.recording {
			return
		}
		d := max(c.Now().Sub(st.started), 0)
		stop = c.After(time.Second-d%time.Second, func() {
			now.Set(c.Now())
			tick()
		})
	}
	tick()
	ui.OnCleanup(halt)
	elapsed := func() string {
		now.Get()
		return audioClock(max(c.Now().Sub(state.Get().started), 0).Truncate(time.Second))
	}
	recording := func() bool { return state.Get().recording }
	label := func() string {
		if recording() {
			return fmt.Sprintf(core.Msg("voice_input_button.stop"), elapsed())
		}
		return core.Msg("voice_input_button.start")
	}
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.NoShrink(true))
	return row.Children(func() {
		if opts.Recording != nil {
			ui.Watch(state.Get, func(voiceState, voiceState) { tick() })
		}
		h := core.Density().ControlHeight()
		b := ui.ButtonBase().Style(s.Width(h), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Radius(h/2), s.TextColor(k.TextMuted),
			s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text)),
			s.When(recording, s.Background(k.DangerFill), s.TextColor(k.OnDanger), s.Hover(s.Background(k.DangerFill), s.TextColor(k.OnDanger)),
				s.Pressed(s.Background(k.DangerFill), s.TextColor(k.OnDanger))), core.ColorFade).Label(label).Tooltip(label)
		b.OnClick(func() {
			slog.Debug("mujica: voice_input_button press", "recording", ui.Untrack(recording))
			onPress()
		})
		b.Children(func() {
			ui.Icon(func() *ui.SVG {
				if recording() {
					return icons.Must("square")
				}
				return icons.Must("mic")
			}).Style(s.Size(16, 16))
		})
		ui.Show(recording, func() {
			ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Size(8, 8), s.Radius(4), s.Background(k.Danger))
				ui.Text(elapsed).Style(s.FontFeatures("tnum"), s.TextColor(k.Danger), s.SingleLine(true))
			})
		})
		ui.Show(func() bool { v := state.Get(); return v.denied && !v.recording }, func() {
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(k.Danger)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("mic-off")).Style(s.Size(14, 14))
				ui.Text(core.Msg("voice_input_button.denied")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			})
		})
	})
}
