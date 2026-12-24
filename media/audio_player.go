package media

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AudioState is what the caller's playback reports.
type AudioState struct {
	Title    string
	Position time.Duration
	Duration time.Duration
	Playing  bool
}

// AudioPlayerOptions are the callbacks a player shell reports to.
type AudioPlayerOptions struct {
	OnPlay, OnPause func()
	OnSeek          func(time.Duration)
}

// AudioPlayer is a play, pause and seek shell following state.
func AudioPlayer(state func() AudioState, opts AudioPlayerOptions) ui.Element {
	if opts.OnPlay == nil || opts.OnPause == nil || opts.OnSeek == nil {
		panic("mujica: AudioPlayer needs OnPlay, OnPause and OnSeek")
	}
	need(state, "mujica: AudioPlayer requires non-nil state")
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	title := func() string { return state().Title }
	playing := func() bool { return state().Playing }
	duration := func() time.Duration { return state().Duration }
	toggle := func() { mediaToggle(ui.Untrack(playing), opts.OnPlay, opts.OnPause) }
	row := ui.Row().Role(ui.RoleGroup).Label(title).OnShortcut(0, ui.KeySpace, toggle)
	row.Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Padding(u*2, u*3), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	return row.Children(func() {
		mediaPlayToggle(playing, opts.OnPlay, opts.OnPause)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Show(func() bool { return title() != "" }, func() { ui.Text(title).Style(s.SingleLine(true)) })
			ui.Show(func() bool { return duration() > 0 }, func() {
				seekBar(func() time.Duration { return state().Position }, duration, nil, title, opts.OnSeek)
			})
		})
		ui.Text(func() string {
			st := state()
			return core.MediaClock(st.Position) + " / " + core.MediaClock(st.Duration)
		}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
	})
}

// seekBar is a scrubber showing the caller's position and reporting seeks.
func seekBar(position, duration func() time.Duration, buffered func() []MediaRange, label func() string, onSeek func(time.Duration)) {
	at := func() time.Duration { return max(0, min(position(), duration())) }
	pos := mirror(at)
	var bar ui.Element
	bar = videoScrubber(pos, VideoScrubberOptions{Duration: duration, Buffered: buffered}, label, func() {
		onSeek(pos.Peek())
		pos.Set(ui.Untrack(at))
	})
	bar.Style(s.NoShrink(true))
}

// mediaPlayToggle is the play/pause button; it calls the matching callback.
func mediaPlayToggle(playing func() bool, onPlay, onPause func()) ui.Element {
	play, pause := core.Msg("media_controls.play"), core.Msg("media_controls.pause")
	icon := func() *ui.SVG {
		if playing() {
			return core.MediaPause
		}
		return core.MediaPlay
	}
	label := func() string {
		if playing() {
			return pause
		}
		return play
	}
	return input.IconButton(icon, label, func() { mediaToggle(ui.Untrack(playing), onPlay, onPause) }, input.IconButtonOptions{})
}

func mediaToggle(playing bool, onPlay, onPause func()) {
	if playing {
		slog.Debug("mujica: media pause")
		onPause()
		return
	}
	slog.Debug("mujica: media play")
	onPlay()
}
