package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func messagingSecondary() input.ButtonOptions {
	return input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}
}

func callControlsDemo(log func(string)) {
	call := ui.NewSignal(messaging.CallState{})
	disabled, ended := ui.NewSignal(false), ui.NewSignal(false)
	set := func(change func(*messaging.CallState)) {
		v := call.Peek()
		change(&v)
		call.Set(v)
	}
	mediaCheck(log, disabled, "Disabled")
	input.Button("Reconnect", func() {
		ended.Set(false)
		log("call joined")
	}, messagingSecondary())
	messaging.CallControls(call.Get, messaging.CallControlsOptions{
		OnMute: func(on bool) { set(func(v *messaging.CallState) { v.Muted = on }); log(fmt.Sprintf("mute %v", on)) },
		OnCamera: func(off bool) {
			set(func(v *messaging.CallState) { v.CameraOff = off })
			log(fmt.Sprintf("camera off %v", off))
		},
		OnShare: func(on bool) {
			set(func(v *messaging.CallState) { v.Sharing = on })
			log(fmt.Sprintf("sharing %v", on))
		},
		OnHangUp: func() { ended.Set(true); log("call left") },
	}).Disabled(func() bool { return disabled.Get() || ended.Get() })
	ui.Text(func() string {
		v := call.Get()
		return fmt.Sprintf("Muted: %v; camera off: %v; sharing: %v; ended: %v", v.Muted, v.CameraOff, v.Sharing, ended.Get())
	})
}

func videoCallGridDemo(log func(string)) {
	speaking, muted := ui.NewSignal(true), ui.NewSignal(false)
	cameraOff, frame := ui.NewSignal(false), ui.NewSignal(true)
	columns := ui.NewSignal(2.0)
	mediaCheck(log, speaking, "Speaking")
	mediaCheck(log, muted, "Muted")
	mediaCheck(log, cameraOff, "Camera off")
	mediaCheck(log, frame, "Caller-provided frame")
	root, _ := input.NumberInput(columns, input.NumberInputOptions{Min: 0, Max: 3, Step: 1, Label: "Columns (0 = auto)"})
	root.OnChange(func() { log(fmt.Sprintf("columns %.0f", columns.Peek())) })
	messaging.VideoCallGrid(func() []messaging.CallParticipant {
		people := []messaging.CallParticipant{
			{ID: "1", Name: "Sakiko", Speaking: speaking.Get(), Muted: muted.Get(), CameraOff: cameraOff.Get()},
			{ID: "2", Name: "Uika", Muted: true}, {ID: "3", Name: "Mutsumi", CameraOff: true}, {ID: "4", Name: "Umiri"},
		}
		if frame.Get() {
			people[0].Frame = mediaBitmaps[0]
			people[3].Frame = mediaBitmaps[1]
		}
		return people
	}, messaging.VideoCallGridOptions{Columns: func() int { return int(columns.Get()) }})
}

func incomingCallDialogDemo(log func(string)) {
	open, video := ui.NewSignal(false), ui.NewSignal(true)
	focusAccept, disabled := ui.NewSignal(false), ui.NewSignal(false)
	result := ui.NewSignal("")
	mediaCheck(log, video, "Video call")
	mediaCheck(log, focusAccept, "Focus Accept")
	mediaCheck(log, disabled, "Disabled")
	input.Button("Incoming call", func() {
		open.Set(true)
		log("incoming call")
	}, input.ButtonOptions{}).Disabled(disabled)
	answer := func(text string) {
		result.Set(text)
		log(text)
	}
	ui.DynamicOn(focusAccept.Get, func(accept bool) {
		messaging.IncomingCallDialog(open, func() messaging.IncomingCall {
			return messaging.IncomingCall{Caller: "Sakiko Togawa", Video: video.Get()}
		}, messaging.IncomingCallOptions{Disabled: disabled.Get, FocusAccept: accept,
			OnAccept:  func(video bool) { answer(fmt.Sprintf("Accepted, video: %v", video)) },
			OnDecline: func() { answer("Declined") },
		})
	})
	ui.Text(result)
}
