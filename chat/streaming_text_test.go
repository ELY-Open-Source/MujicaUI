package chat

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func streamingTester(t *testing.T, text *ui.Signal[string], opts StreamingTextOptions, reduce bool) *ui.Tester {
	t.Helper()
	tt := snaptest.Open(t, 400, 200, core.Settings{}, ui.TesterOptions{ReduceMotion: reduce}, func() { StreamingText(text, opts) })
	tt.Frame()
	return tt
}

// streamingShown returns the visible text of the stream.
func streamingShown(tt *ui.Tester) string {
	texts := tt.Texts()
	return texts[len(texts)-1]
}

func TestStreamingTextSmoothReveal(t *testing.T) {
	text := ui.NewSignal("Hello")
	on := func() bool { return true }
	tt := streamingTester(t, text, StreamingTextOptions{Smooth: true, Streaming: on, Rate: 1}, false)
	if !strings.HasPrefix(streamingShown(tt), "Hello") || !strings.HasSuffix(streamingShown(tt), "▍") {
		t.Fatalf("first text %q", streamingShown(tt))
	}
	text.Set("Hello, court")
	tt.Frame()
	if s := streamingShown(tt); strings.Contains(s, "court") {
		t.Fatalf("1 char/s revealed %q at once", s)
	}
}

func TestStreamingTextInstantAndReducedMotion(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		opts   StreamingTextOptions
		reduce bool
	}{{StreamingTextOptions{}, false}, {StreamingTextOptions{Smooth: true, Rate: 1}, true}} {
		ran++
		text := ui.NewSignal("Hello")
		tt := streamingTester(t, text, tc.opts, tc.reduce)
		text.Set("Hello, court")
		tt.Frame()
		if s := streamingShown(tt); s != "Hello, court" {
			t.Errorf("%+v reduce %v: shows %q", tc.opts, tc.reduce, s)
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestStreamingTextReplacedRestarts(t *testing.T) {
	text := ui.NewSignal("abcdef")
	tt := streamingTester(t, text, StreamingTextOptions{Smooth: true, Rate: 1}, false)
	text.Set("abXYZ")
	tt.Frame()
	if s := streamingShown(tt); s != "ab" {
		t.Fatalf("replaced text shows %q, want the shared prefix", s)
	}
}

func TestStreamingTextNegativeRate(t *testing.T) {
	mustPanic(t, "mujica: StreamingText Rate must not be negative", func() {
		render(func() { StreamingText("", StreamingTextOptions{Rate: -1}) })
	})
}

func TestStreamingTextSnapshot(t *testing.T) {
	snapshot(t, "streaming_text", 360, 90, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			StreamingText("The herald reads the decree, word by word", StreamingTextOptions{Streaming: func() bool { return true }, Smooth: true})
		})
	})
}
