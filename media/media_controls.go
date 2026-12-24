package media

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// LoopMode is how playback repeats. The zero value repeats nothing.
type LoopMode int

const (
	LoopOff LoopMode = iota
	LoopAll
	LoopOne
)

// next cycles off, all, one.
func (m LoopMode) next() LoopMode { return (m + 1) % 3 }

// MediaControlsState is what the caller's playback reports.
type MediaControlsState struct {
	Playing bool
	Loop    LoopMode
	Shuffle bool
	// NoPrevious and NoNext disable those buttons at the ends.
	NoPrevious, NoNext bool
}

// MediaControlsOptions are the callbacks; every one is required.
type MediaControlsOptions struct {
	OnPrevious, OnPlay, OnPause, OnNext func()
	OnLoop                              func(LoopMode)
	OnShuffle                           func(bool)
}

// MediaControls are previous, play, next, loop and shuffle buttons following state.
func MediaControls(state func() MediaControlsState, opts MediaControlsOptions) ui.Element {
	if opts.OnPrevious == nil || opts.OnPlay == nil || opts.OnPause == nil || opts.OnNext == nil || opts.OnLoop == nil || opts.OnShuffle == nil {
		panic("mujica: MediaControls needs every callback")
	}
	need(state, "mujica: MediaControls requires non-nil state")
	st := checked(state, func(v MediaControlsState) {
		if v.Loop < LoopOff || v.Loop > LoopOne {
			panic(fmt.Sprintf("mujica: unknown LoopMode %d", v.Loop))
		}
	})
	row := ui.Row().FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(core.Msg("media_controls.label"))
	row.Style(s.Gap(core.Density().Unit()), s.Align(s.Center))
	loops := []string{core.Msg("media_controls.loopOff"), core.Msg("media_controls.loopAll"), core.Msg("media_controls.loopOne")}
	return row.Children(func() {
		MediaToggleAction(core.MediaShuffle, core.Msg("media_controls.shuffle"), func() bool { return st.Get().Shuffle }, func() {
			on := !st.Get().Shuffle
			slog.Debug("mujica: media_controls shuffle", "on", on)
			opts.OnShuffle(on)
		})
		core.IconAction(core.MediaPrev, core.Msg("media_controls.previous"), func() {
			slog.Debug("mujica: media_controls previous")
			opts.OnPrevious()
		}).Disabled(func() bool { return st.Get().NoPrevious })
		mediaPlayToggle(func() bool { return st.Get().Playing }, opts.OnPlay, opts.OnPause)
		core.IconAction(core.MediaNext, core.Msg("media_controls.next"), func() {
			slog.Debug("mujica: media_controls next")
			opts.OnNext()
		}).Disabled(func() bool { return st.Get().NoNext })
		icon := func() *ui.SVG {
			if st.Get().Loop == LoopOne {
				return core.MediaRepeatOne
			}
			return core.MediaRepeat
		}
		MediaToggleAction(icon, func() string { return loops[st.Get().Loop] }, func() bool { return st.Get().Loop != LoopOff }, func() {
			mode := st.Get().Loop.next()
			slog.Debug("mujica: media_controls loop", "mode", mode)
			opts.OnLoop(mode)
		})
	})
}
