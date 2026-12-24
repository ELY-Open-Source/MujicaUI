package feedback

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// typed reports that the whole of text is both the name and on screen.
func typed(tt *ui.Tester, text string) bool {
	// A name and an equal text are listed once, so any shorter prefix is the text still typing.
	_, ok := tt.AccessNamed(text)
	return ok && !slices.ContainsFunc(tt.Texts(), func(x string) bool { return x != text && strings.HasPrefix(text, x) })
}

func TestTypewriterRevealsFinishesAndSkips(t *testing.T) {
	first := "The court assembles at dusk."
	text := ui.NewSignal(first)
	finished := 0
	tt := motionFrames(t, func() {
		Typewriter(text, TypewriterOptions{Speed: 100, Skippable: true, OnDone: func() { finished++ }})
	}, 400, 120)
	if typed(tt, first) {
		t.Fatal("whole text shown at once")
	}
	tt.Advance(120 * time.Millisecond)
	shownLen := 0
	for _, x := range tt.Texts() {
		if x != first && x != "Skip" && len(x) > shownLen {
			shownLen = len(x)
		}
	}
	if shownLen < 5 || shownLen >= len(first) {
		t.Fatalf("partial reveal %d of %d: %q", shownLen, len(first), tt.Texts())
	}
	if err := tt.Click("Skip"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !typed(tt, first) || finished != 1 || tt.HasText("Skip") || motionBusy(tt) {
		t.Fatalf("skip: finished %d texts %q", finished, tt.Texts())
	}
	full := first + " The music begins."
	text.Set(full)
	tt.Frame()
	if !slices.ContainsFunc(tt.Texts(), func(x string) bool { return x != full && strings.HasPrefix(x, first) }) {
		t.Fatalf("appended text restarted: %q", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !typed(tt, full) || finished != 2 {
		t.Fatalf("append: finished %d %q", finished, tt.Texts())
	}
}

func TestTypewriterReducedMotionAndInvalid(t *testing.T) {
	finished := false
	tt := ui.NewTesterWith(used(func() {
		Typewriter("Shown now", TypewriterOptions{OnDone: func() { finished = true }})
	}), 300, 80, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	if !typed(tt, "Shown now") || !finished {
		t.Fatalf("reduced motion: %q", tt.Texts())
	}
	mustPanic(t, "negative speed", func() { Typewriter("x", TypewriterOptions{Speed: -1}) })
}

func TestTypewriterSnapshot(t *testing.T) {
	snapshot(t, "typewriter", 420, 100, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			Typewriter("The court assembles at dusk; the music begins.", TypewriterOptions{Skippable: true})
		})
	})
}

func TestTypewriterReplacementRestartsClock(t *testing.T) {
	text := ui.NewSignal("A long opening message")
	tt := motionFrames(t, func() { Typewriter(text, TypewriterOptions{Speed: 10}) }, 300, 100)
	tt.Advance(220 * time.Millisecond)
	text.Set("New letter")
	tt.Frame()
	if motionCount(tt, "Ne") > 0 {
		t.Fatalf("replacement consumed old elapsed time: %q", tt.Texts())
	}
}

func TestTypewriterInvalidSpeedBoundary(t *testing.T) {
	for _, speed := range []float64{math.NaN(), math.Inf(1), 2e9} {
		mustPanic(t, "invalid speed", func() { Typewriter("text", TypewriterOptions{Speed: speed}) })
	}
}

func TestTypewriterMinimumIntervalBoundary(t *testing.T) {
	// One step above 2^63 ns: the slowest interval a Duration holds.
	minimum := math.Nextafter(float64(time.Second)/float64(math.MaxInt64), 1)
	tt := motionFrames(t, func() { Typewriter("letter", TypewriterOptions{Speed: minimum}) }, 200, 100)
	tt.Frame()
	if _, ok := tt.AccessNamed("letter"); !ok || !slices.Contains(tt.Texts(), "") || motionBusy(tt) {
		t.Fatal("slow typing should wait with partial text")
	}
	mustPanic(t, "unrepresentable interval", func() {
		Typewriter("letter", TypewriterOptions{Speed: math.Nextafter(minimum, 0)})
	})
}
