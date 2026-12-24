package media

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RecorderStatus is where a recording is; zero is idle.
type RecorderStatus int

const (
	RecorderIdle RecorderStatus = iota
	RecorderRecording
	RecorderPaused
)

// RecorderState is what the caller's recorder reports.
type RecorderState struct {
	Status  RecorderStatus
	Elapsed time.Duration
}

// ScreenRecorderControlsOptions are the callbacks; every one is required.
type ScreenRecorderControlsOptions struct {
	OnStart, OnPause, OnResume, OnStop func()
}

// recorderAct is what a button does in a status.
type recorderAct struct {
	icon    *ui.SVG
	key     string
	variant input.ButtonVariant
	fn      func()
}

// ScreenRecorderControls start, pause, resume and stop a recording.
func ScreenRecorderControls(state func() RecorderState, opts ScreenRecorderControlsOptions) ui.Element {
	if opts.OnStart == nil || opts.OnPause == nil || opts.OnResume == nil || opts.OnStop == nil {
		panic("mujica: ScreenRecorderControls needs every callback")
	}
	need(state, "mujica: ScreenRecorderControls requires non-nil state")
	st := checked(state, func(v RecorderState) {
		if v.Status < RecorderIdle || v.Status > RecorderPaused || v.Elapsed < 0 {
			panic(fmt.Sprintf("mujica: bad RecorderState %+v", v))
		}
	})
	k, u := core.Tokens(), core.Density().Unit()
	row := ui.Row().Role(ui.RoleToolbar).Label(core.Msg("screen_recorder_controls.label"))
	row.Style(s.Gap(u*2), s.Padding(u, u*2), s.Align(s.Center), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	main := []recorderAct{
		{core.MediaRecord, "screen_recorder_controls.start", input.Danger, opts.OnStart},
		{core.MediaPause, "screen_recorder_controls.pause", input.Secondary, opts.OnPause},
		{core.MediaRecord, "screen_recorder_controls.resume", input.Secondary, opts.OnResume},
	}
	stop := recorderAct{core.MediaStop, "screen_recorder_controls.stop", input.Danger, opts.OnStop}
	button := func(act func() recorderAct) {
		text := map[string]string{}
		for _, a := range append(main, stop) {
			text[a.key] = core.Msg(a.key)
		}
		input.Button(func() string { return text[act().key] }, func() {
			a := act()
			slog.Debug("mujica: recorder " + a.key)
			a.fn()
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return act().variant }, Icon: func() *ui.SVG { return act().icon }})
	}
	names := []string{core.Msg("screen_recorder_controls.idle"), core.Msg("screen_recorder_controls.recording"), core.Msg("screen_recorder_controls.paused")}
	status := func() string { return names[st.Get().Status] }
	clock := func() string { return core.MediaClock(st.Get().Elapsed) }
	return row.Children(func() {
		head := ui.Row().Role(ui.RoleStatus).Label(func() string { return status() + " " + clock() })
		head.Style(s.Gap(u*1.5), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Size(10, 10), s.Radius(5), s.Dynamic(func() s.Attr {
				if st.Get().Status == RecorderRecording {
					return s.Background(k.Danger)
				}
				return s.Background(k.TextMuted)
			}))
			ui.Text(status).Style(s.TextColor(k.TextMuted), s.SingleLine(true))
			ui.Text(clock).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(48))
		})
		button(func() recorderAct { return main[st.Get().Status] })
		ui.Show(func() bool { return st.Get().Status != RecorderIdle }, func() { button(func() recorderAct { return stop }) })
	})
}
