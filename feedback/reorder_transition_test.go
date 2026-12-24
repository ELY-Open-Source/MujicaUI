package feedback

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestReorderTransitionSlides(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"a", "b", "c"}, nil)
	tt := motionFrames(t, func() {
		ReorderTransition(keys, ReorderTransitionOptions{Gap: 4}, func(k string) {
			ui.Text("Item " + k).Style(s.Padding(8))
		})
	}, 300, 200)
	ra, _ := tt.Find("Item a")
	keys.Set([]string{"c", "b", "a"})
	tt.Frame()
	if !motionBusy(tt) {
		t.Fatal("reorder did not animate")
	}
	tt.Advance(theme.StateDuration / 2)
	mid, _ := tt.Find("Item a")
	tt.Advance(260 * time.Millisecond)
	end, _ := tt.Find("Item a")
	if !(mid.Y > ra.Y && mid.Y < end.Y) || motionBusy(tt) {
		t.Fatalf("a moved %v → %v → %v", ra.Y, mid.Y, end.Y)
	}
	mustPanic(t, "duplicate key", func() {
		ReorderTransition([]int{1, 1}, ReorderTransitionOptions{}, func(int) {})
	})
}

func TestReorderTransitionSnapshot(t *testing.T) {
	snapshot(t, "reorder_transition", 300, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ReorderTransition([]string{"Sakiko", "Uika", "Mutsumi"}, ReorderTransitionOptions{Gap: 4}, func(k string) {
				ui.Text(k).Style(s.Padding(4, 8), s.Background(core.Tokens().Surface), s.Radius(4))
			})
		})
	})
}

func TestReorderTransitionInvalidGap(t *testing.T) {
	for _, gap := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		mustPanic(t, "invalid gap", func() {
			ReorderTransition([]int{1}, ReorderTransitionOptions{Gap: gap}, func(int) {})
		})
	}
}

func TestReorderTransitionReducedMotionCancelsExit(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"a", "b"}, nil)
	tt := motionFrames(t, func() {
		ReorderTransition(keys, ReorderTransitionOptions{Duration: 5 * time.Second}, func(k string) { ui.Text(k) })
	}, 300, 150)
	keys.Set([]string{"b"})
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if motionBusy(tt) || tt.HasText("a") {
		t.Fatal("removed item kept animating under reduced motion")
	}
}

// With no exit running, switching Reduce Motion keeps the rows and the shown content.
func TestReducedMotionKeepsIdleContent(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"a", "b"}, nil)
	rows, shown := 0, 0
	tt := motionFrames(t, func() {
		ui.Column().Children(func() {
			ReorderTransition(keys, ReorderTransitionOptions{}, func(k string) { rows++; ui.Text(k) })
			Presence(true, PresenceOptions{}, func() { shown++; ui.Text("Notice") })
		})
	}, 300, 150)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if rows != 2 || shown != 1 {
		t.Fatalf("made %d rows and content %d times", rows, shown)
	}
}
