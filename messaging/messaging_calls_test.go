package messaging

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type callCalls struct {
	mute, camera, share []bool
	hang                int
}

func (k *callCalls) opts() CallControlsOptions {
	return CallControlsOptions{OnMute: func(on bool) { k.mute = append(k.mute, on) }, OnCamera: func(on bool) { k.camera = append(k.camera, on) },
		OnShare: func(on bool) { k.share = append(k.share, on) }, OnHangUp: func() { k.hang++ }}
}

func incomingTester(t *testing.T, open *ui.Signal[bool], opts IncomingCallOptions, call IncomingCall) *ui.Tester {
	t.Helper()
	return mediaOpen(t, 600, 500, func() {
		input.Button("Ring", func() { open.Set(true) }, input.ButtonOptions{})
		IncomingCallDialog(open, func() IncomingCall { return call }, opts)
	})
}
