package messaging

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IncomingCall is who calls; Caller is required.
type IncomingCall struct {
	Caller string
	Image  *ui.Bitmap
	// Video offers answering with the camera on.
	Video bool
}

// IncomingCallOptions configure an IncomingCallDialog.
type IncomingCallOptions struct {
	// FocusAccept focuses Accept instead of the default Decline.
	FocusAccept bool
	// Disabled follows and closes the dialog.
	Disabled func() bool
	// OnAccept answers; OnDecline refuses or handles Escape.
	OnAccept  func(video bool)
	OnDecline func()
}

// IncomingCallDialog presents call actions with configurable initial focus.
func IncomingCallDialog(open *ui.Signal[bool], call func() IncomingCall, opts IncomingCallOptions) {
	if open == nil {
		panic("mujica: IncomingCallDialog requires non-nil open")
	}
	if call == nil {
		panic("mujica: IncomingCallDialog requires non-nil call")
	}
	if opts.OnAccept == nil || opts.OnDecline == nil {
		panic("mujica: IncomingCallDialog needs Caller, OnAccept and OnDecline")
	}
	// The probe's width binding checks each caller that comes.
	anchor := ui.Box().Style(s.Position(s.Absolute), s.Height(0), s.Width(func() float32 {
		if call().Caller == "" {
			panic("mujica: IncomingCallDialog needs Caller, OnAccept and OnDecline")
		}
		return 0
	}))
	core.CloseBlocked(anchor, open, opts.Disabled, func() { incomingLayer(open, call, opts) })
}

// incomingLayer keeps the dialog open on a click outside, which neither answers nor refuses.
func incomingLayer(open *ui.Signal[bool], call func() IncomingCall, opts IncomingCallOptions) {
	shown := ui.NewSignal(open.Peek())
	pressed := false
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		if pressed {
			shown.Set(true)
			return
		}
		open.Set(false)
		slog.Debug("mujica: incoming_call decline")
		opts.OnDecline()
	})
	core.OverlaySite(shown)
	ui.DialogBase(shown, func(back, panel ui.Element) {
		pressed = false
		back.ObserveInput(func(ev ui.InputEvent) { pressed = ev.Kind == ui.InputPointerDown })
		// The repeats of a key held since before the dialog opened stay out.
		held := true
		panel.OnKey(func(k ui.KeyEvent) bool {
			held = held && k.Repeat
			return held
		})
		incomingPanel(back, panel, open, call, opts)
	})
}

func incomingPanel(back, panel ui.Element, open *ui.Signal[bool], call func() IncomingCall, opts IncomingCallOptions) {
	k := core.Tokens()
	u := core.Density().Unit()
	format := core.Msg("incoming_call_dialog.title")
	title := func() string { return fmt.Sprintf(format, call().Caller) }
	voice, video := core.Msg("incoming_call_dialog.voice"), core.Msg("incoming_call_dialog.video")
	back.Style(s.Background(overlay.OverlayScrim), s.Padding(16))
	overlay.DialogPanel(panel, 420, false)
	panel.Style(s.Align(s.Center)).Role(ui.RoleAlertDialog).Label(title)
	ui.ScrollView().Style(s.Shrink(1), s.Width(s.Fill), s.Gap(u*3), s.Align(s.Center)).Focusable().FocusRingOffset(-2).Label(title).Children(func() {
		display.Avatar(func() string { return call().Caller },
			display.AvatarOptions{Image: func() *ui.Bitmap { return call().Image }, Size: 72})
		ui.Text(func() string { return call().Caller }).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)),
			s.FontWeight(600), s.TextAlign(s.Center))
		ui.Text(func() string {
			if call().Video {
				return video
			}
			return voice
		}).Style(s.TextColor(k.TextMuted))
	})
	accept := func(withVideo bool) {
		open.Set(false)
		slog.Debug("mujica: incoming_call accept", "video", withVideo)
		opts.OnAccept(withVideo)
	}
	decline := func() {
		open.Set(false)
		slog.Debug("mujica: incoming_call decline")
		opts.OnDecline()
	}
	ui.Row().Style(s.NoShrink(true), s.Gap(u*3), s.Wrap(true), s.Justify(s.Center), s.Margin(u*2, 0, 0, 0)).Children(func() {
		button := func(key string, icon *ui.SVG, variant input.ButtonVariant, act func()) ui.Element {
			text := core.Msg(key)
			return input.Button(text, act, input.ButtonOptions{Variant: func() input.ButtonVariant { return variant },
				Icon: func() *ui.SVG { return icon }, Label: text})
		}
		no := button("incoming_call_dialog.decline", msgHangUp, input.Danger, decline)
		yes := button("incoming_call_dialog.accept", msgPhone, input.Primary, func() { accept(false) })
		if opts.FocusAccept {
			yes.AutoFocus()
		} else {
			no.AutoFocus()
		}
		ui.Show(func() bool { return call().Video }, func() {
			button("incoming_call_dialog.acceptVideo", core.MediaCamera, input.Secondary, func() { accept(true) })
		})
	})
}
