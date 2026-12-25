package data

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// headerX is where the header titled title starts.
func headerX(t *testing.T, tt *ui.Tester, title string) float32 {
	t.Helper()
	r, ok := tt.Find(title)
	if !ok {
		t.Fatalf("no header %q", title)
	}
	return r.X
}

// widen drags the column edge just before header next by dx.
func widen(t *testing.T, tt *ui.Tester, next string, dx float32) {
	t.Helper()
	r, ok := tt.Find(next)
	if !ok {
		t.Fatalf("no header %q", next)
	}
	at := ui.Point{X: r.X - 2, Y: r.Y + r.H/2}
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X + dx, Y: at.Y})
	tt.Release(ui.Point{X: at.X + dx, Y: at.Y})
}

// editedInPlace edits layout's maps and slices as a caller may, then resizes the first column.
func editedInPlace(t *testing.T, tt *ui.Tester, layout *ui.Signal[ui.TableLayout], first, second string) {
	t.Helper()
	tt.Frame()
	x := headerX(t, tt, second)
	for i, want := range []float32{160, 140} {
		layout.Peek().Widths["name"] = want
		layout.Notify()
		tt.Frame()
		if got := headerX(t, tt, second) - x; got != want-120 {
			t.Fatalf("edit %d moved %q by %v, want %v", i, second, got, want-120)
		}
		widen(t, tt, second, 10)
		if got := layout.Peek().Widths["name"]; got != want+10 {
			t.Fatalf("resize %d left width %v, want %v", i, got, want+10)
		}
		layout.Peek().Widths["name"] = 120
		layout.Notify()
		tt.Frame()
		if got := headerX(t, tt, second); got != x {
			t.Fatalf("edit after resize %d left %q at %v, want %v", i, second, got, x)
		}
	}
	order := layout.Peek().Order
	order[len(order)-2], order[len(order)-1] = order[len(order)-1], order[len(order)-2]
	layout.Notify()
	tt.Frame()
	if headerX(t, tt, second) >= headerX(t, tt, first) {
		t.Fatalf("%q did not move before %q", second, first)
	}
}

func TestDataTableLayoutEditedInPlace(t *testing.T) {
	h := newTableHarness(relics())
	h.layout.Set(ui.TableLayout{Order: []string{"name", "age"}, Widths: map[string]float32{"name": 120}})
	h.opts.Columns[1].Align = 0
	tt := h.open(t, 400, 360)
	editedInPlace(t, tt, h.layout, "Name", "Age")
}

func TestTreeTableLayoutEditedInPlace(t *testing.T) {
	h := newTTHarness()
	h.layout.Set(ui.TableLayout{Order: []string{"name", "size"}, Widths: map[string]float32{"name": 120}})
	h.opts.Columns[1].Align = 0
	tt := showLight(t, 400, 360, h.view)
	editedInPlace(t, tt, h.layout, "Name", "Size")
}
