package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func scrubTester(t *testing.T, v *ui.Signal[float64], opts ScrubInputOptions, off *ui.Signal[bool], n *int) *ui.Tester {
	t.Helper()
	return open(t, 500, 200, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			root, _ := ScrubInput("Opacity", v, opts)
			root.OnChange(func() { *n++ }).Disabled(off)
		})
	})
}

// scrubAt is the middle of the label.
func scrubAt(t *testing.T, tt *ui.Tester) ui.Point {
	t.Helper()
	r, ok := tt.Find("Opacity")
	if !ok {
		t.Fatalf("no label in %q", tt.Texts())
	}
	return r.Center()
}

// scrubShows is the text in the field, which has the label's name.
func scrubShows(t *testing.T, tt *ui.Tester) string {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, "Opacity")
	if !ok {
		t.Fatalf("no field in %q", tt.Texts())
	}
	return info.Value
}

// scrub drags the label by each of the moves, counted from the press.
func scrub(tt *ui.Tester, at ui.Point, moves ...float32) {
	tt.Press(at, 0)
	for _, dx := range moves {
		tt.MoveTo(ui.Point{X: at.X + dx, Y: at.Y})
	}
	tt.Release(ui.Point{X: at.X + moves[len(moves)-1], Y: at.Y})
}

func TestScrubInputDragAndRange(t *testing.T) {
	v, n := ui.NewSignal(0.5), 0
	tt := scrubTester(t, v, ScrubInputOptions{Min: 0, Max: 1, Step: 0.1}, ui.NewSignal(false), &n)
	at := scrubAt(t, tt)
	scrub(tt, at, 6, 10) // one step, 2 DIPs carried
	if v.Peek() != 0.7 || n != 2 {
		t.Fatalf("10 DIPs right: %v (%d)", v.Peek(), n)
	}
	if got := scrubShows(t, tt); got != "0.7" {
		t.Fatalf("the field shows %q after the drag", got)
	}
	scrub(tt, at, 400)
	if v.Peek() != 1 || n != 3 {
		t.Fatalf("past the max: %v (%d)", v.Peek(), n)
	}
	scrub(tt, at, 40)
	if v.Peek() != 1 || n != 3 {
		t.Fatalf("a drag at the bound: %v (%d)", v.Peek(), n)
	}
	scrub(tt, at, -8)
	if v.Peek() != 0.8 || n != 4 {
		t.Fatalf("8 DIPs left: %v (%d)", v.Peek(), n)
	}
}

func TestScrubInputTypingAndDisabled(t *testing.T) {
	v, n, off := ui.NewSignal(2.0), 0, ui.NewSignal(false)
	tt := scrubTester(t, v, ScrubInputOptions{Step: 1}, off, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 3 || n != 1 {
		t.Fatalf("Up in the field: %v (%d)", v.Peek(), n)
	}
	tt.Command("selectAll")
	tt.Type("12")
	if v.Peek() != 12 || n != 2 {
		t.Fatalf("typed: %v (%d)", v.Peek(), n)
	}
	off.Set(true)
	tt.Frame()
	scrub(tt, scrubAt(t, tt), 40)
	if v.Peek() != 12 || n != 2 {
		t.Fatalf("disabled scrub: %v (%d)", v.Peek(), n)
	}
}

func TestScrubInputFollowsTheValue(t *testing.T) {
	v, n := ui.NewSignal(2.0), 0
	tt := scrubTester(t, v, ScrubInputOptions{Step: 1}, ui.NewSignal(false), &n)
	v.Set(7)
	tt.Frame()
	if got := scrubShows(t, tt); got != "7" || n != 0 {
		t.Fatalf("set from outside: shows %q, %d changes", got, n)
	}
	scrub(tt, scrubAt(t, tt), 4)
	if v.Peek() != 8 || n != 1 {
		t.Fatalf("a drag after it: %v (%d)", v.Peek(), n)
	}
}

func TestScrubInputTurnedOffWhileDragged(t *testing.T) {
	v, n, off := ui.NewSignal(5.0), 0, ui.NewSignal(false)
	tt := scrubTester(t, v, ScrubInputOptions{Step: 1}, off, &n)
	at := scrubAt(t, tt)
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X + 4, Y: at.Y})
	off.Set(true)
	tt.Frame()
	tt.MoveTo(ui.Point{X: at.X + 40, Y: at.Y})
	if v.Peek() != 6 || n != 1 {
		t.Fatalf("dragged on while off: %v (%d)", v.Peek(), n)
	}
	off.Set(false)
	tt.Frame()
	tt.Release(ui.Point{X: at.X + 40, Y: at.Y})
	scrub(tt, at, 4)
	if v.Peek() != 7 || n != 2 {
		t.Fatalf("a new drag after it: %v (%d)", v.Peek(), n)
	}
}

func TestScrubInputLabelLightsWhileDragged(t *testing.T) {
	v, n := ui.NewSignal(5.0), 0
	tt := scrubTester(t, v, ScrubInputOptions{Min: 5, Max: 6}, ui.NewSignal(false), &n)
	at := scrubAt(t, tt)
	below := ui.Point{X: at.X, Y: 180}
	tt.MoveTo(below)
	plain := picture(t, tt)
	tt.MoveTo(at)
	hover := picture(t, tt)
	tt.Press(at, 0)
	tt.MoveTo(below)
	held := picture(t, tt)
	if bytes.Equal(plain, hover) || !bytes.Equal(hover, held) {
		t.Fatalf("label the same: hovered %v, dragged from outside %v", bytes.Equal(plain, hover), bytes.Equal(hover, held))
	}
	tt.Release(below)
	if v.Peek() != 5 || n != 0 {
		t.Fatalf("value %v (%d)", v.Peek(), n)
	}
}

func TestScrubInputPanics(t *testing.T) {
	const want = "mujica: ScrubInput needs a label and a value"
	panics(t, want, func() { ScrubInput("", ui.NewSignal(0.0), ScrubInputOptions{}) })
	panics(t, want, func() { ScrubInput("Opacity", nil, ScrubInputOptions{}) })
}

func TestScrubInputSnapshot(t *testing.T) {
	snapshot(t, "scrub_input", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			ScrubInput("Opacity", ui.NewSignal(0.6), ScrubInputOptions{Max: 1, Step: 0.1})
			root, _ := ScrubInput("Size", ui.NewSignal(24.0), ScrubInputOptions{})
			root.Disabled(true)
		})
	})
}
