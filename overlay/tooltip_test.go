package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

const tooltipTestDelay = 150 * time.Millisecond

func tooltipTester(t *testing.T, x, y float32) (*ui.Tester, *int) {
	t.Helper()
	clicks := 0
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Padding(y, 0, 0, x), s.Align(s.Start)).Children(func() {
			Tooltip(input.Button("Share", func() { clicks++ }, input.ButtonOptions{}), "Share with the court", TooltipOptions{Delay: tooltipTestDelay})
		})
	})
	return tt, &clicks
}

// waitTooltip waits until the tip shows.
func waitTooltip(tt *ui.Tester) bool {
	return overlayUntil(tt, func() bool { return tt.HasText("Share with the court") })
}

func TestTooltipHoverDelay(t *testing.T) {
	tt, clicks := tooltipTester(t, 40, 40)
	r, _ := tt.Find("Share")
	near(t, tt, "Share")
	tt.Advance(tooltipTestDelay / 2)
	if tt.HasText("Share with the court") {
		t.Fatal("tip showed before the delay")
	}
	waitTooltip(tt)
	tip, ok := tt.Find("Share with the court")
	if !ok || tip.Y < r.Y+r.H {
		t.Fatalf("tip %+v ok %v below %+v", tip, ok, r)
	}
	tt.MoveTo(ui.Point{X: 399, Y: 299})
	tt.Frame()
	if tt.HasText("Share with the court") {
		t.Fatal("tip stayed after leave")
	}
	must(t, tt.Click("Share"))
	if *clicks != 1 {
		t.Fatalf("clicks %d", *clicks)
	}
}

func TestTooltipFocusAndEscape(t *testing.T) {
	tt, _ := tooltipTester(t, 40, 40)
	tt.Key(0, ui.KeyTab)
	if !waitTooltip(tt) {
		t.Fatal("no tip on keyboard focus")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Share with the court") {
		t.Fatal("Escape did not hide the tip")
	}
	tt.Advance(tooltipTestDelay + 30*time.Millisecond)
	if tt.HasText("Share with the court") {
		t.Fatal("tip came back while still focused")
	}
}

func TestTooltipEdgeFlips(t *testing.T) {
	tt, _ := tooltipTester(t, 330, 262)
	r, _ := tt.Find("Share")
	near(t, tt, "Share")
	waitTooltip(tt)
	tip, ok := tt.Find("Share with the court")
	if !ok || tip.Y > r.Y || tip.X+tip.W > 400 {
		t.Fatalf("tip %+v not above and inside for anchor %+v", tip, r)
	}
}

func TestTooltipScalesWithText(t *testing.T) {
	widths := map[float32]float32{}
	for _, scale := range []float32{1, 1.5} {
		tt, _ := tooltipTester(t, 20, 20)
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Key(0, ui.KeyTab)
		if !waitTooltip(tt) {
			t.Fatalf("scale %v: no tip", scale)
		}
		r, _ := tt.Find("Share with the court")
		widths[scale] = r.W
	}
	if widths[1.5] < widths[1]*1.3 {
		t.Fatalf("tip text width %v at 1.5x, %v at 1x: not scaled", widths[1.5], widths[1])
	}
}

func TestTooltipFollowsItsText(t *testing.T) {
	text := ui.NewSignal("")
	tt := open(t, 400, 300, func() { Tooltip(button("Share", input.Primary), text, TooltipOptions{Delay: time.Millisecond}) })
	near(t, tt, "Share")
	tt.Advance(20 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("an empty tip shows")
	}
	text.Set("Now told")
	tt.Frame()
	if !tt.HasText("Now told") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestTooltipChecksItsInput(t *testing.T) {
	viewPanics(t, "mujica: Tooltip needs an anchor", func() { Tooltip(ui.Element{}, "x", TooltipOptions{}) })
	viewPanics(t, "mujica: Tooltip Delay is negative", func() { Tooltip(ui.Box(), "x", TooltipOptions{Delay: -1}) })
}

func TestTooltipSnapshot(t *testing.T) {
	snapshotAfterZero(t, "tooltip", 360, 140, func() {
		padded(24, 0, func() {
			Tooltip(button("Seal", input.Secondary), "Seal the letter with wax", TooltipOptions{Delay: time.Millisecond})
		})
	}, func(tt *ui.Tester) {
		tt.Key(0, ui.KeyTab)
		if !overlayUntil(tt, func() bool { return tt.HasText("Seal the letter with wax") }) {
			t.Fatal("tip did not show")
		}
	})
}
