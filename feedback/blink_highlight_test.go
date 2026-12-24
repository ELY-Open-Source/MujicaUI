package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBlinkHighlightFlashesOnceWithDirection(t *testing.T) {
	value := ui.NewSignal(10.0)
	tt := motionFrames(t, func() {
		BlinkHighlight(value, BlinkHighlightOptions{Duration: 200 * time.Millisecond})
	}, 200, 60)
	if motionBusy(tt) {
		t.Fatal("first value flashed")
	}
	if _, ok := tt.Find("10.00"); !ok {
		t.Fatal("value not named")
	}
	value.Set(12)
	tt.Frame()
	a := encode(t, tt.Image())
	if _, ok := tt.Find("12.00, up"); !ok {
		t.Fatalf("direction not named: %q", tt.Texts())
	}
	tt.Advance(250 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) || motionBusy(tt) {
		t.Fatal("flash did not fade and stop")
	}
	value.Set(9)
	tt.Frame()
	if _, ok := tt.Find("9.00, down"); !ok {
		t.Fatalf("down not named: %q", tt.Texts())
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	value.Set(11)
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("flash under reduced motion")
	}
	if _, ok := tt.Find("11.00, up"); !ok {
		t.Fatal("static mark missing under reduced motion")
	}
}

func TestBlinkHighlightInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.Render(used(func() { BlinkHighlight(1, BlinkHighlightOptions{Duration: -1}) }), 100, 50, 1)
}

func TestBlinkHighlightSnapshot(t *testing.T) {
	v, w := ui.NewSignal(101.5), ui.NewSignal(88.25)
	snapshotAfter(t, "blink_highlight", 300, 100, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8), s.Align(s.Start)).Children(func() {
			BlinkHighlight(v, BlinkHighlightOptions{})
			BlinkHighlight(w, BlinkHighlightOptions{})
		})
	}, func(tt *ui.Tester) {
		v.Set(103.75)
		w.Set(86.5)
		tt.Frame()
	})
}

func TestBlinkHighlightRestoredMotionKeepsStaticMark(t *testing.T) {
	value := ui.NewSignal(1.0)
	tt := motionFrames(t, func() { BlinkHighlight(value, BlinkHighlightOptions{Duration: 5 * time.Second}) }, 300, 100)
	value.Set(2)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	if motionBusy(tt) {
		t.Fatal("old highlight replayed after restoring motion")
	}
	if _, ok := tt.Find("2.00, up"); !ok {
		t.Fatal("direction mark lost")
	}
}
