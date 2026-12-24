package feedback

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func guests(n int) []int {
	list := make([]int, n)
	for i := range list {
		list[i] = i
	}
	return list
}

func guestID(i int) int { return i }

func staggerRow(i int) { ui.Text(fmt.Sprintf("Row %d", i)) }

func TestStaggerRevealsInTurnOnce(t *testing.T) {
	items := ui.NewSignalFunc(guests(5), nil)
	tt := motionFrames(t, func() {
		ui.Column().Children(func() {
			Stagger(items, guestID, StaggerOptions{Interval: 50 * time.Millisecond}, staggerRow)
		})
	}, 300, 240)
	if !tt.HasText("Row 0") || tt.HasText("Row 4") {
		t.Fatalf("first frame: %q", tt.Texts())
	}
	tt.Advance(120 * time.Millisecond)
	if !tt.HasText("Row 2") || tt.HasText("Row 4") {
		t.Fatalf("after 120 ms: %q", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Row 4") || motionBusy(tt) {
		t.Fatalf("did not finish and settle: %q", tt.Texts())
	}
	items.Set(guests(6))
	tt.Frame()
	if !tt.HasText("Row 5") {
		t.Fatal("item added after the sequence waited")
	}
}

func TestStaggerReducedMotionAndInvalid(t *testing.T) {
	tt := ui.NewTesterWith(used(func() {
		Stagger(guests(3), guestID, StaggerOptions{}, staggerRow)
	}), 300, 200, ui.TesterOptions{ReduceMotion: true})
	if !tt.HasText("Row 2") {
		t.Fatalf("reduced motion staggered: %q", tt.Texts())
	}
	mustPanic(t, "negative interval", func() { Stagger(guests(1), guestID, StaggerOptions{Interval: -1}, staggerRow) })
	mustPanic(t, "nil key", func() { Stagger[int, int](guests(1), nil, StaggerOptions{}, staggerRow) })
}

func TestStaggerSnapshot(t *testing.T) {
	snapshot(t, "stagger", 300, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			Stagger(guests(3), guestID, StaggerOptions{}, func(i int) { ui.Text(fmt.Sprintf("Guest %d arrives", i+1)) })
		})
	})
}

func TestStaggerEmptySettles(t *testing.T) {
	tt := motionFrames(t, func() {
		Stagger(guests(0), guestID, StaggerOptions{}, func(int) { t.Fatal("empty item built") })
	}, 200, 80)
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("empty stagger animated")
	}
}
