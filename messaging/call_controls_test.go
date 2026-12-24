package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestCallControlsClicksAndShortcuts(t *testing.T) {
	st := CallState{Muted: true}
	var k callCalls
	tt := mediaOpen(t, 500, 200, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			CallControls(func() CallState { return st }, k.opts())
			input.Button("Elsewhere", func() {}, input.ButtonOptions{})
		})
	})
	for _, name := range []string{"Unmute", "Turn camera off", "Share screen", "Leave"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	if len(k.mute) != 1 || k.mute[0] || len(k.camera) != 1 || !k.camera[0] || len(k.share) != 1 || !k.share[0] || k.hang != 1 {
		t.Fatalf("clicks %+v", k)
	}
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyS)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyH)
	if len(k.mute) != 2 || len(k.camera) != 2 || len(k.share) != 2 || k.hang != 2 {
		t.Fatalf("shortcuts %+v", k)
	}
}

func TestCallControlsFollowsState(t *testing.T) {
	st := ui.NewSignal(CallState{})
	var k callCalls
	tt := mediaOpen(t, 500, 200, func() { CallControls(st.Get, k.opts()) })
	st.Set(CallState{Muted: true, CameraOff: true, Sharing: true})
	tt.Frame()
	for _, name := range []string{"Unmute", "Turn camera on", "Stop sharing"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	if len(k.mute) != 1 || k.mute[0] || len(k.camera) != 1 || k.camera[0] || len(k.share) != 1 || k.share[0] {
		t.Fatalf("clicks %+v", k)
	}
}

func TestCallControlsDisabled(t *testing.T) {
	var k callCalls
	tt := mediaOpen(t, 500, 200, func() {
		CallControls(func() CallState { return CallState{} }, k.opts()).Disabled(true)
	})
	_ = tt.Click("Mute")
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyH)
	if len(k.mute) != 0 || k.hang != 0 {
		t.Fatalf("disabled controls reported %+v", k)
	}
	mediaPanics(t, "mujica: CallControls needs every callback", func() {
		CallControls(func() CallState { return CallState{} }, CallControlsOptions{})
	})
}

func TestCallControlsSnapshot(t *testing.T) {
	var k callCalls
	snapshot(t, "call_controls", 420, 120, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			CallControls(func() CallState { return CallState{Muted: true, Sharing: true} }, k.opts())
		})
	})
}
