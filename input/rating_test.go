package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func ratingTester(t *testing.T, v *ui.Signal[float64], opts RatingOptions, off bool, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 300, 100, func() {
		ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() {
			Rating(v, opts).Disabled(off).OnChange(func() { *changes++ })
		})
	})
}

func TestRatingKeyboardSteps(t *testing.T) {
	v, n := ui.NewSignal(2.0), 0
	tt := ratingTester(t, v, RatingOptions{Step: 0.5, Label: "Taste"}, false, &n)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Taste") {
		t.Fatal("rating not focusable")
	}
	tt.Key(0, ui.KeyRight)
	if v.Peek() != 2.5 {
		t.Fatalf("right: %v", v.Peek())
	}
	keys(tt, ui.KeyDown, ui.KeyDown)
	if v.Peek() != 1.5 {
		t.Fatalf("down twice: %v", v.Peek())
	}
	keys(tt, ui.KeyEnd, ui.KeyRight)
	if v.Peek() != 5 {
		t.Fatalf("end then right: %v", v.Peek())
	}
	keys(tt, ui.KeyHome, ui.KeyLeft)
	if v.Peek() != 0 || n != 5 {
		t.Fatalf("home then left: %v, %d changes", v.Peek(), n)
	}
}

// ratingHalf is the left half of the third star.
var ratingHalf = ui.Point{X: 10 + 2.25*theme.MinHitSize, Y: 10 + theme.MinHitSize/2}

func TestRatingPointer(t *testing.T) {
	v, n := ui.NewSignal(0.0), 0
	tt := ratingTester(t, v, RatingOptions{Step: 0.5, Label: "Taste"}, false, &n)
	tt.ClickAt(ratingHalf)
	if v.Peek() != 2.5 || n != 1 {
		t.Fatalf("click: %v, %d changes", v.Peek(), n)
	}
	tt.ClickAt(ratingHalf)
	if n != 1 {
		t.Fatalf("same value reported a change")
	}
	tt.Press(ratingHalf, 0)
	tt.MoveTo(ui.Point{X: ratingHalf.X + theme.MinHitSize, Y: 90})
	if v.Peek() != 3.5 || n != 2 {
		t.Fatalf("drag: %v, %d changes", v.Peek(), n)
	}
	tt.MoveTo(ui.Point{X: 0, Y: 20})
	tt.Release(ui.Point{X: 0, Y: 20})
	if v.Peek() != 0 || n != 3 {
		t.Fatalf("drag past the start: %v, %d changes", v.Peek(), n)
	}
}

func TestRatingReadOnlyAndDisabled(t *testing.T) {
	for _, off := range []bool{false, true} {
		v, n := ui.NewSignal(3.0), 0
		tt := ratingTester(t, v, RatingOptions{ReadOnly: fixed(!off), Label: "Score"}, off, &n)
		plain := picture(t, tt)
		tt.ClickAt(ui.Point{X: 12, Y: 20})
		if !bytes.Equal(plain, picture(t, tt)) {
			t.Fatalf("disabled %v: the pointer shows a preview", off)
		}
		keys(tt, ui.KeyTab, ui.KeyRight)
		if v.Peek() != 3 || n != 0 {
			t.Fatalf("disabled %v: value %v changes %d", off, v.Peek(), n)
		}
		if tt.Focused("Score") == off {
			t.Fatalf("disabled %v: focus %v", off, tt.Focused("Score"))
		}
		if info := access(t, tt, "Score"); info.ReadOnly == off {
			t.Fatalf("disabled %v: reads as read-only %v", off, info.ReadOnly)
		}
	}
}

func TestRatingPreviewComesAndGoes(t *testing.T) {
	v, readOnly := ui.NewSignal(1.0), ui.NewSignal(false)
	tt := open(t, 300, 100, func() {
		ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() { Rating(v, RatingOptions{ReadOnly: readOnly.Get}) })
	})
	plain := picture(t, tt)
	tt.MoveTo(ratingHalf)
	if bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("no preview under the pointer")
	}
	readOnly.Set(true)
	if !bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("the preview stays as the rating turns read-only")
	}
	readOnly.Set(false)
	tt.MoveTo(ui.Point{X: 290, Y: 90})
	if v.Peek() != 1 || !bytes.Equal(plain, picture(t, tt)) {
		t.Fatalf("value %v, or the preview stays", v.Peek())
	}
}

func TestRatingFollowsValue(t *testing.T) {
	v, n := ui.NewSignal(3.5), 0
	tt := ratingTester(t, v, RatingOptions{Step: 0.5, ShowValue: true}, false, &n)
	if !tt.HasText("3.5 / 5") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := picture(t, tt)
	v.Set(4)
	after := picture(t, tt)
	info := access(t, tt, "Rating")
	if !tt.HasText("4 / 5") || info.Description != "4 of 5" || info.Now != 4 || n != 0 || bytes.Equal(before, after) {
		t.Fatalf("texts %q, reads %+v, %d changes", tt.Texts(), info, n)
	}
}

func TestRatingPanics(t *testing.T) {
	v := ui.NewSignal(3.0)
	panics(t, `mujica: Rating "Taste" requires non-nil value signal`, func() { Rating(nil, RatingOptions{Label: "Taste"}) })
	panics(t, "mujica: Rating Max 0, Step 0.3: Max must be positive and Step divide 1", func() { Rating(v, RatingOptions{Step: 0.3}) })
	panics(t, "mujica: Rating Max -1, Step 0: Max must be positive and Step divide 1", func() { Rating(v, RatingOptions{Max: -1}) })
}

func TestRatingSnapshot(t *testing.T) {
	a, b, d := ui.NewSignal(3.5), ui.NewSignal(4.0), ui.NewSignal(2.0)
	snapshot(t, "rating", 360, 170, func() {
		ui.Column().Style(s.Padding(20), s.Gap(14), s.Align(s.Start)).Children(func() {
			Rating(a, RatingOptions{Step: 0.5, ShowValue: true})
			Rating(b, RatingOptions{ReadOnly: fixed(true), Max: 7, ShowValue: true})
			Rating(d, RatingOptions{}).Disabled(true)
		})
	})
}

func TestRatingHitAreaCompact(t *testing.T) {
	v := ui.NewSignal(2.0)
	tt := snaptest.Open(t, 300, 100, core.Settings{Density: theme.Compact}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() { Rating(v, RatingOptions{}) })
	})
	if b := access(t, tt, "Rating").Bounds; b.W < 5*28 || b.H < 28 {
		t.Fatalf("stars %v", b)
	}
}

func TestRatingHoverEditsNothing(t *testing.T) {
	v, n := ui.NewSignal(1.0), 0
	tt := ratingTester(t, v, RatingOptions{Step: 0.5, Label: "Taste"}, false, &n)
	tt.MoveTo(ratingHalf)
	tt.MoveTo(ui.Point{X: ratingHalf.X + theme.MinHitSize, Y: ratingHalf.Y})
	if v.Peek() != 1 || n != 0 {
		t.Fatalf("a hover: %v, %d changes", v.Peek(), n)
	}
}
