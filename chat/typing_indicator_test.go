package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestTypingIndicatorMotionAndStatic(t *testing.T) {
	ran := 0
	for _, reduce := range []bool{false, true} {
		ran++
		tt := snaptest.Open(t, 300, 100, core.Settings{}, ui.TesterOptions{ReduceMotion: reduce}, func() { TypingIndicator("Herald") })
		tt.Frame()
		row, ok := tt.Find("Herald is typing…")
		if !ok {
			t.Fatalf("reduce %v: not named", reduce)
		}
		// The dots are narrow; under reduced motion the text stands in their place.
		if wide := row.W > 100; wide != reduce {
			t.Errorf("reduce %v: indicator %v wide", reduce, row.W)
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestTypingIndicatorNeedsName(t *testing.T) {
	mustPanic(t, "mujica: TypingIndicator needs a name", func() {
		render(func() { TypingIndicator("") })
	})
}

func TestTypingIndicatorSnapshot(t *testing.T) {
	snapshot(t, "typing_indicator", 240, 60, func() {
		ui.Column().Style(s.Padding(12)).Children(func() { TypingIndicator("Herald") })
	})
}
