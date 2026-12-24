package messaging

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestIncomingCallDefaultFocusAndEscape(t *testing.T) {
	open := ui.NewSignal(false)
	accepted, declined := 0, 0
	opts := IncomingCallOptions{OnAccept: func(bool) { accepted++ }, OnDecline: func() { declined++ }}
	tt := incomingTester(t, open, opts, IncomingCall{Caller: "Uika"})
	if err := tt.Click("Ring"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Decline") || !tt.HasText("Uika") {
		t.Fatalf("Decline not focused: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if declined != 1 || open.Peek() {
		t.Fatalf("Enter on the default declined %d", declined)
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if declined != 2 || accepted != 0 || open.Peek() {
		t.Fatalf("Escape declined %d", declined)
	}
}

func TestIncomingCallFocusAcceptAndVideo(t *testing.T) {
	open := ui.NewSignal(true)
	var videos []bool
	opts := IncomingCallOptions{FocusAccept: true, OnAccept: func(v bool) { videos = append(videos, v) }, OnDecline: func() {}}
	tt := incomingTester(t, open, opts, IncomingCall{Caller: "Sakiko", Video: true})
	if !tt.Focused("Accept") {
		t.Fatal("Accept not focused")
	}
	if err := tt.Click("With video"); err != nil {
		t.Fatal(err)
	}
	if len(videos) != 1 || !videos[0] || open.Peek() {
		t.Fatalf("accepted %v", videos)
	}
	mediaPanics(t, "mujica: IncomingCallDialog needs Caller", func() { IncomingCallDialog(open, func() IncomingCall { return IncomingCall{} }, opts) })
}

func TestIncomingCallSnapshot(t *testing.T) {
	open := ui.NewSignal(true)
	opts := IncomingCallOptions{OnAccept: func(bool) {}, OnDecline: func() {}}
	snapshot(t, "incoming_call_dialog", 520, 400, func() {
		IncomingCallDialog(open, func() IncomingCall { return IncomingCall{Caller: "Sakiko Togawa", Video: true} }, opts)
	})
}

func TestIncomingCallDisabledAncestorCloses(t *testing.T) {
	open, disabled, events := ui.NewSignal(true), ui.NewSignal(false), 0
	tt := mediaOpen(t, 400, 300, func() {
		ui.Column().Disabled(disabled).Children(func() {
			IncomingCallDialog(open, func() IncomingCall { return IncomingCall{Caller: "Caller"} }, IncomingCallOptions{
				OnAccept: func(bool) { events++ }, OnDecline: func() { events++ },
			})
		})
	})
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || events != 0 || tt.HasText("Decline") {
		t.Fatalf("disabled dialog: open=%v events=%d", open.Peek(), events)
	}
}

func TestIncomingCallSmallWindowKeyboardActions(t *testing.T) {
	open, accepted := ui.NewSignal(true), 0
	tt := mediaOpen(t, 280, 220, func() {
		IncomingCallDialog(open, func() IncomingCall { return IncomingCall{Caller: "Caller", Video: true} }, IncomingCallOptions{
			OnAccept: func(bool) { accepted++ }, OnDecline: func() {},
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Key(0, ui.KeyTab)
	r, ok := tt.Find("Accept")
	if !ok || r.W < 28 || r.H < 28 || r.X < 0 || r.Y < 0 || r.X+r.W > 280 || r.Y+r.H > 220 {
		t.Fatalf("accept bounds %+v", r)
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || accepted != 1 {
		t.Fatalf("accept callbacks=%d open=%v", accepted, open.Peek())
	}
}

func TestIncomingCallClickOutsideKeepsRinging(t *testing.T) {
	open, events := ui.NewSignal(true), 0
	tt := mediaOpen(t, 600, 500, func() {
		IncomingCallDialog(open, func() IncomingCall { return IncomingCall{Caller: "Uika"} },
			IncomingCallOptions{OnAccept: func(bool) { events++ }, OnDecline: func() { events++ }})
	})
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	tt.Advance(time.Second)
	if !open.Peek() || events != 0 || !tt.HasText("Decline") {
		t.Fatalf("click outside: open=%v events=%d texts=%v", open.Peek(), events, tt.Texts())
	}
}
