package chat

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func thinkingTester(t *testing.T, w, h float32, reduce bool, opts ThinkingIndicatorOptions) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{ReduceMotion: reduce}, func() { ThinkingIndicator(opts) })
}

func TestThinkingIndicatorPhase(t *testing.T) {
	tt := thinkingTester(t, 400, 100, false, ThinkingIndicatorOptions{})
	if !tt.HasText("Thinking") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt = thinkingTester(t, 400, 100, false, ThinkingIndicatorOptions{Phase: func() string { return "Reading the archives" }})
	if !tt.HasText("Reading the archives") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestThinkingIndicatorReducedMotionIsStill(t *testing.T) {
	frame := func(at time.Duration) []byte {
		tt := thinkingTester(t, 200, 60, true, ThinkingIndicatorOptions{})
		tt.Frame()
		if at > 0 {
			tt.Advance(at)
		}
		return encode(t, tt.Image())
	}
	if !bytes.Equal(frame(0), frame(300*time.Millisecond)) {
		t.Fatal("reduced motion still moves")
	}
	tt := thinkingTester(t, 200, 60, true, ThinkingIndicatorOptions{})
	if !tt.HasText("Thinking…") {
		t.Fatalf("static label missing: %q", tt.Texts())
	}
}

func TestThinkingIndicatorSnapshot(t *testing.T) {
	snapshot(t, "thinking_indicator", 360, 70, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ThinkingIndicator(ThinkingIndicatorOptions{Phase: func() string { return "Searching the archives" }})
		})
	})
}
