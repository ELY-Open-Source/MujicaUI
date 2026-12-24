package messaging

import (
	"log/slog"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/media"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CallState is what the caller's call reports.
type CallState struct {
	Muted, CameraOff, Sharing bool
}

// CallControlsOptions are the callbacks; every one is required.
type CallControlsOptions struct {
	OnMute, OnCamera, OnShare func(on bool)
	OnHangUp                  func()
}

type callKey struct {
	key    ui.Key
	letter string
	shift  bool
}

var (
	callMute   = callKey{ui.KeyD, "D", false}
	callCamera = callKey{ui.KeyE, "E", false}
	callShare  = callKey{ui.KeyS, "S", true}
	callHangUp = callKey{ui.KeyH, "H", true}
)

func (k callKey) mods() ui.Modifiers {
	if k.shift {
		return ui.Cmd | ui.Shift
	}
	return ui.Cmd
}

// String formats the platform’s shortcut label.
func (k callKey) String() string {
	mac := runtime.GOOS == "darwin"
	keys := []string{"Mod"}
	if k.shift {
		keys = append(keys, "Shift")
	}
	out := ""
	for i, name := range append(keys, k.letter) {
		face, _ := display.KbdKey(name, mac)
		if i > 0 && !mac {
			out += "+"
		}
		out += face
	}
	return out
}

// CallControls provides call actions and window shortcuts.
func CallControls(state func() CallState, opts CallControlsOptions) ui.Element {
	if state == nil {
		panic("mujica: CallControls requires non-nil state")
	}
	if opts.OnMute == nil || opts.OnCamera == nil || opts.OnShare == nil || opts.OnHangUp == nil {
		panic("mujica: CallControls needs every callback")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	row := ui.Row().Style(s.Gap(u*2), s.Padding(u*2, u*3), s.Align(s.Center), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).
		FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(core.Msg("call_controls.label"))
	off := core.Disabled(row)
	report := func(name string, on bool, fn func(bool)) {
		slog.Debug("mujica: call_controls "+name, "on", on)
		fn(on)
	}
	hangUp := func() {
		slog.Debug("mujica: call_controls hang up")
		opts.OnHangUp()
	}
	shortcut := func(key callKey, act func()) {
		ui.Shortcut(key.mods(), key.key, func() {
			if !off() {
				act()
			}
		})
	}
	row.Children(func() {
		toggle := func(offIcon, onIcon *ui.SVG, offKey, onKey string, on func() bool, key callKey, name string, fn func(bool)) {
			offText, onText := core.Msg(offKey), core.Msg(onKey)
			label := func() string {
				if on() {
					return onText
				}
				return offText
			}
			act := func() { report(name, !ui.Untrack(on), fn) }
			media.MediaToggleAction(func() *ui.SVG {
				if on() {
					return onIcon
				}
				return offIcon
			}, label, on, act).Style(s.Size(40, 40)).Tooltip(func() string { return label() + " (" + key.String() + ")" })
			shortcut(key, act)
		}
		toggle(core.MediaMic, msgMicOff, "call_controls.mute", "call_controls.unmute",
			func() bool { return state().Muted }, callMute, "mute", opts.OnMute)
		toggle(core.MediaCamera, msgVideoOff, "call_controls.cameraOff", "call_controls.cameraOn",
			func() bool { return state().CameraOff }, callCamera, "camera", opts.OnCamera)
		toggle(msgShare, msgShare, "call_controls.share", "call_controls.stopShare",
			func() bool { return state().Sharing }, callShare, "share", opts.OnShare)
		text := core.Msg("call_controls.hangUp")
		input.Button(text, hangUp, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger },
			Icon: func() *ui.SVG { return msgHangUp }}).Tooltip(text + " (" + callHangUp.String() + ")")
		shortcut(callHangUp, hangUp)
	})
	return row
}
