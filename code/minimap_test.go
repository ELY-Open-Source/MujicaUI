package code

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func minimapLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("\tvalue%d := compute(%d) // note", i, i)
	}
	return lines
}

func minimapTester(t *testing.T, lines []string, v *ui.Signal[MinimapView], disabled bool, moves *int) *ui.Tester {
	t.Helper()
	return open(t, 200, 220, func() {
		m := Minimap(lines, v, MinimapOptions{Language: "go"})
		m.Style(s.Height(200)).Disabled(disabled).OnChange(func() { *moves++ })
	})
}

func TestMinimapClickAndDragJump(t *testing.T) {
	v := ui.NewSignal(MinimapView{Visible: 20})
	moves := 0
	tt := minimapTester(t, minimapLines(80), v, false, &moves)
	// y=100 is line 50; centered, top is 40.
	tt.Press(ui.Point{X: 40, Y: 100}, 0)
	if v.Peek().Top != 40 {
		t.Fatalf("press moved top to %d, want 40", v.Peek().Top)
	}
	tt.MoveTo(ui.Point{X: 40, Y: 150})
	tt.Release(ui.Point{X: 40, Y: 150})
	if v.Peek().Top != 60 {
		t.Fatalf("drag clamped top to %d, want 60 (80-20)", v.Peek().Top)
	}
	if moves < 2 {
		t.Fatalf("OnChange ran %d times", moves)
	}
}

func TestMinimapKeys(t *testing.T) {
	v := ui.NewSignal(MinimapView{Visible: 20})
	moves := 0
	tt := minimapTester(t, minimapLines(500), v, false, &moves)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Minimap") {
		t.Fatal("Tab did not focus the minimap")
	}
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyDown)
	if v.Peek().Top != 21 {
		t.Fatalf("PageDown+Down gave %d", v.Peek().Top)
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek().Top != 480 {
		t.Fatalf("End gave %d", v.Peek().Top)
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek().Top != 0 {
		t.Fatalf("Home gave %d", v.Peek().Top)
	}
}

func TestMinimapScrollsWhenTaller(t *testing.T) {
	if off := minimapOffset(1000, MinimapView{Top: 980, Visible: 20}, 200); off != 1800 {
		t.Fatalf("offset at the end %v, want 1800", off)
	}
	if off := minimapOffset(50, MinimapView{Top: 10, Visible: 20}, 200); off != 0 {
		t.Fatalf("short map offset %v", off)
	}
}

func TestMinimapDisabled(t *testing.T) {
	v := ui.NewSignal(MinimapView{Visible: 20})
	moves := 0
	tt := minimapTester(t, minimapLines(80), v, true, &moves)
	tt.Press(ui.Point{X: 40, Y: 100}, 0)
	tt.Release(ui.Point{X: 40, Y: 100})
	if v.Peek().Top != 0 || moves != 0 {
		t.Fatalf("disabled minimap moved to %d", v.Peek().Top)
	}
}

func TestMinimapNegativePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("negative Visible did not panic")
		}
	}()
	minimapTester(t, nil, ui.NewSignal(MinimapView{Visible: -1}), false, new(int))
}

func TestMinimapFollowsTheApp(t *testing.T) {
	v := ui.NewSignal(MinimapView{Visible: 20})
	moves := 0
	tt := minimapTester(t, minimapLines(80), v, false, &moves)
	before := snaptest.Encode(t, tt.Image())
	v.Set(MinimapView{Top: 30, Visible: 20})
	tt.Frame()
	if moves != 0 || bytes.Equal(before, snaptest.Encode(t, tt.Image())) {
		t.Fatalf("the frame did not follow the app, %d changes", moves)
	}
}

func TestMinimapSnapshot(t *testing.T) {
	v := ui.NewSignal(MinimapView{Top: 12, Visible: 24})
	snapshot(t, "minimap", 140, 220, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			Minimap(codeMinimapSnapshotLines(), v, MinimapOptions{Language: "go"}).Style(s.Height(196))
		})
	})
}

func codeMinimapSnapshotLines() []string {
	var lines []string
	for i := range 12 {
		lines = append(lines, codeViewerSample...)
		lines = append(lines, fmt.Sprintf("// section %d", i), "")
	}
	return lines
}
