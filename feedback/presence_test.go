package feedback

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mustPanic renders view and fails unless it panics.
func mustPanic(t *testing.T, what string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if recover() == nil {
			t.Errorf("%s: no panic", what)
		}
	}()
	ui.Render(used(view), 300, 200, 1)
}

func TestPresenceEntersExitsAndRemoves(t *testing.T) {
	for _, kind := range []PresenceKind{PresenceFade, PresenceSlide, PresenceCollapse} {
		show := ui.NewSignal(false)
		tt := motionFrames(t, func() {
			ui.Column().Children(func() {
				Presence(show, PresenceOptions{Kind: kind}, func() { ui.Text("Notice") })
				ui.Text("Below")
			})
		}, 300, 120)
		if tt.HasText("Notice") {
			t.Fatal("hidden content built")
		}
		show.Set(true)
		tt.Frame()
		if !tt.HasText("Notice") || !motionBusy(tt) {
			t.Fatalf("kind %d: no entry motion", kind)
		}
		tt.Advance(250 * time.Millisecond)
		show.Set(false)
		tt.Frame()
		if !motionBusy(tt) {
			t.Fatalf("kind %d: no exit motion", kind)
		}
		tt.Advance(250 * time.Millisecond)
		if tt.HasText("Notice") || motionBusy(tt) {
			t.Fatalf("kind %d: not removed after exit", kind)
		}
	}
}

func TestPresenceReducedMotionAndInvalid(t *testing.T) {
	show := ui.NewSignal(false)
	tt := motionFrames(t, func() {
		ui.Column().Children(func() {
			Presence(show, PresenceOptions{Kind: PresenceSlide}, func() { ui.Text("Notice") })
		})
	}, 300, 120)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	show.Set(true)
	tt.Frame()
	if motionBusy(tt) || !tt.HasText("Notice") {
		t.Fatal("reduced motion animated")
	}
	mustPanic(t, "unknown kind", func() { Presence(true, PresenceOptions{Kind: 9}, nil) })
}

func TestPresenceSnapshot(t *testing.T) {
	snapshot(t, "presence", 300, 100, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			Presence(true, PresenceOptions{}, func() { ui.Text("The doors open.") })
		})
	})
}

func TestPresenceReducedMotionCancelsActiveExit(t *testing.T) {
	show := ui.NewSignal(true)
	tt := motionFrames(t, func() {
		Presence(show, PresenceOptions{Duration: 5 * time.Second}, func() { ui.Text("Leaving notice") })
	}, 300, 100)
	show.Set(false)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if motionBusy(tt) || tt.HasText("Leaving notice") {
		t.Fatal("active exit continued under reduced motion")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("exit replayed after restoring motion")
	}
}
