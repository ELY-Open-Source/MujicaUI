package media

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// VideoState is what the caller's playback reports.
type VideoState struct {
	// Frame is the current picture; nil shows "No video".
	Frame              ui.ImageSource
	Position, Duration time.Duration
	Buffered           []MediaRange
	Playing            bool
	// Rate is the speed; zero means 1.
	Rate float64
	// Subtitle is the cue to show now; empty shows none.
	Subtitle                     string
	SubtitlesOn, Fullscreen, PiP bool
}

// VideoPlayerOptions are callbacks; nil optional ones hide their buttons.
type VideoPlayerOptions struct {
	OnPlay, OnPause func()
	OnSeek          func(time.Duration)
	OnRate          func(float64)
	OnSubtitles     func(on bool)
	OnFullscreen    func(on bool)
	OnPiP           func(on bool)
	// Label names the video for assistive technology.
	Label string
}

// VideoBlack is the stage behind letterboxed frames in both themes.
var VideoBlack = s.Hex("#0E0C0D")

// VideoPlayer draws the caller's frame and reports controls through callbacks.
func VideoPlayer(state func() VideoState, opts VideoPlayerOptions) ui.Element {
	if opts.OnPlay == nil || opts.OnPause == nil || opts.OnSeek == nil {
		panic("mujica: VideoPlayer needs OnPlay, OnPause and OnSeek")
	}
	need(state, "mujica: VideoPlayer requires non-nil state")
	st := checked(state, func(v VideoState) {
		if v.Duration < 0 || v.Rate < 0 {
			panic("mujica: VideoPlayer needs Duration and Rate >= 0")
		}
	})
	k := core.Tokens()
	u := core.Density().Unit()
	label := opts.Label
	if label == "" {
		label = core.Msg("video_player.label")
	}
	col := ui.Column().Role(ui.RoleGroup).Label(label)
	col.Style(s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Background(k.Surface), s.Overflow(s.Clip))
	duration := func() time.Duration { return st.Get().Duration }
	playing := func() bool { return st.Get().Playing }
	return col.Children(func() {
		videoStage(k, st, label, opts)
		ui.Column().Style(s.Padding(u, u*2, u*2, u*2)).Children(func() {
			ui.Show(func() bool { return duration() > 0 }, func() {
				seekBar(func() time.Duration { return st.Get().Position }, duration, func() []MediaRange { return st.Get().Buffered },
					func() string { return "" }, opts.OnSeek)
			})
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				mediaPlayToggle(playing, opts.OnPlay, opts.OnPause)
				ui.Text(func() string {
					v := st.Get()
					return core.MediaClock(v.Position) + " / " + core.MediaClock(v.Duration)
				}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.Grow(1))
				videoButtons(st, opts)
			})
		})
	})
}

// videoStage is the focusable picture with playback keys.
func videoStage(k theme.Tokens, st *ui.Memo[VideoState], label string, opts VideoPlayerOptions) {
	stage := ui.Box().Focusable().Role(ui.RoleImage).Label(label)
	stage.Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Background(VideoBlack), s.Align(s.Center), s.Justify(s.Center))
	toggle := func() { mediaToggle(st.Peek().Playing, opts.OnPlay, opts.OnPause) }
	stage.OnClick(toggle).OnKey(videoKeys(st, toggle, opts))
	// The player clips, so the ring goes inside.
	stage.FocusRingOffset(-2)
	stage.Children(func() {
		ui.Show(func() bool { return st.Get().Frame == nil }, func() {
			ui.Text(core.Msg("video_player.empty")).Style(s.TextColor(s.Hex("#BCAEAA")))
		}, func() {
			ui.Image(func() ui.ImageSource { return st.Get().Frame }).Style(s.Size(s.Fill, s.Fill))
		})
		ui.Show(func() bool { return st.Get().SubtitlesOn && st.Get().Subtitle != "" }, func() {
			cue := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(16), s.Align(s.Center), s.Justify(s.Center))
			cue.Children(func() {
				ui.Text(func() string { return st.Get().Subtitle }).Style(s.TextColor(s.Hex("#F2EBDD")), s.Background(s.RGBA(0, 0, 0, 0.72)),
					s.TextAlign(s.Center), s.MaxLines(3))
			})
		})
	})
}

func videoKeys(st *ui.Memo[VideoState], toggle func(), opts VideoPlayerOptions) func(ui.KeyEvent) bool {
	seek := func(d time.Duration) {
		v := st.Peek()
		to := min(max(0, v.Position+d), v.Duration)
		slog.Debug("mujica: video_player seek", "pos", to)
		opts.OnSeek(to)
	}
	return func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch {
		case ev.Key == ui.KeySpace, ev.Key == ui.KeyK:
			toggle()
		case ev.Key == ui.KeyLeft:
			seek(-5 * time.Second)
		case ev.Key == ui.KeyRight:
			seek(5 * time.Second)
		case opts.OnFullscreen != nil && ev.Key == ui.KeyF:
			opts.OnFullscreen(!st.Peek().Fullscreen)
		case opts.OnSubtitles != nil && ev.Key == ui.KeyC:
			opts.OnSubtitles(!st.Peek().SubtitlesOn)
		default:
			return false
		}
		return true
	}
}

// videoButtons are rate, subtitles, picture-in-picture and full screen.
func videoButtons(st *ui.Memo[VideoState], opts VideoPlayerOptions) {
	if opts.OnRate != nil {
		current := func() float64 {
			if r := st.Get().Rate; r != 0 {
				return r
			}
			return 1
		}
		rate := mirror(current)
		PlaybackSpeedControl(rate, PlaybackSpeedControlOptions{}).OnChange(func() {
			opts.OnRate(rate.Peek())
			rate.Set(ui.Untrack(current))
		})
	}
	toggle := func(icon *ui.SVG, key string, on func(VideoState) bool, fn func(bool)) {
		if fn == nil {
			return
		}
		MediaToggleAction(icon, core.Msg(key), func() bool { return on(st.Get()) }, func() {
			next := !on(st.Peek())
			slog.Debug("mujica: video_player toggle", "control", key, "on", next)
			fn(next)
		})
	}
	toggle(core.MediaCaptions, "video_player.subtitles", func(v VideoState) bool { return v.SubtitlesOn }, opts.OnSubtitles)
	toggle(core.MediaPiP, "video_player.pip", func(v VideoState) bool { return v.PiP }, opts.OnPiP)
	toggle(core.MediaFullscreen, "video_player.fullscreen", func(v VideoState) bool { return v.Fullscreen }, opts.OnFullscreen)
}

// MediaToggleAction is an iconAction that shows when it is on.
func MediaToggleAction[I ui.SVGValue, L ui.StringValue](icon I, label L, on func() bool, onClick func()) ui.Element {
	need(on, "mujica: MediaToggleAction requires non-nil on")
	k := core.Tokens()
	b := core.IconAction(icon, label, onClick).Role(ui.RoleToggleButton).Checked(on)
	b.Style(s.When(on, s.Background(k.Selection), s.TextColor(k.AccentText), s.BorderWidth(0, 0, 2, 0), s.BorderColor(k.AccentText)))
	return b
}
