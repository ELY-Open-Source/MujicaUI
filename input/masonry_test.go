package input

import (
	"math"
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func self[T any](v T) T { return v }

// upTo counts from zero to n.
func upTo(n int) []int {
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	return all
}

func TestMasonryPlaceShortestColumn(t *testing.T) {
	hs := map[string]float32{"0": 100, "1": 40, "2": 40, "3": 50}
	l := masonryPlace([]string{"0", "1", "2", "3"}, 2, 100, 10, 160, hs)
	// 0 left; 1 right; 2 right again (50 < 110); 3 right (100 < 110).
	want := [][2]float32{{0, 0}, {110, 0}, {110, 50}, {110, 100}}
	for i, w := range want {
		if l.x[i] != w[0] || l.y[i] != w[1] {
			t.Errorf("item %d at %v,%v, want %v", i, l.x[i], l.y[i], w)
		}
	}
	if l.total != 150 {
		t.Errorf("total %v", l.total)
	}
}

func TestMasonryChecks(t *testing.T) {
	tile := func(int) { ui.Box() }
	size := ui.NewSignal(float32(100))
	items := ui.NewSignalFunc([]int{1, 2}, slices.Equal)
	panics(t, "mujica: Masonry needs Key and item", func() { Masonry([]int{1}, (func(int) int)(nil), MasonryOptions{}, tile) })
	panics(t, "mujica: Masonry needs Key and item", func() { Masonry([]int{1}, self[int], MasonryOptions{}, nil) })
	panics(t, "mujica: Masonry requires non-nil items", func() { Masonry((func() []int)(nil), self, MasonryOptions{}, tile) })
	panics(t, "mujica: Masonry key repeated: same", func() {
		Masonry([]int{1, 2}, func(int) string { return "same" }, MasonryOptions{}, tile)
	})
	panics(t, "mujica: Masonry invalid key NaN (key must equal itself)", func() {
		Masonry([]float64{math.NaN()}, self, MasonryOptions{}, func(float64) {})
	})
	for _, o := range []MasonryOptions{{Gap: -1}, {Estimate: -1}, {ColumnWidth: fixed(float32(-1))}} {
		panics(t, "mujica: Masonry count and sizes must not be negative", func() { Masonry([]int{1}, self, o, tile) })
	}
	panics(t, "mujica: Masonry invalid size NaN (must be finite)", func() {
		Masonry([]int{1}, self, MasonryOptions{Gap: float32(math.NaN())}, tile)
	})
	show := func() *ui.Tester {
		return open(t, 300, 200, func() {
			Masonry(items, self, MasonryOptions{ColumnWidth: size.Get}, tile).Style(s.Size(300, 200))
		})
	}
	panicsLater(t, show(), "mujica: Masonry key repeated: 3", func() { items.Set([]int{3, 3}) })
	items.Set([]int{1, 2})
	panicsLater(t, show(), "mujica: Masonry count and sizes must not be negative", func() { size.Set(-1) })
}

// masonryRun shows n tiles in 700 by 500 and keeps which are there.
type masonryRun struct {
	items *ui.Signal[[]int]
	width *ui.Signal[float32]
	built map[int]bool
	made  int
}

func masonryTester(t *testing.T, n int) (*ui.Tester, *masonryRun) {
	t.Helper()
	r := &masonryRun{items: ui.NewSignalFunc(upTo(n), nil), width: ui.NewSignal(float32(200)), built: map[int]bool{}}
	tt := open(t, 800, 600, func() {
		Masonry(r.items, self, MasonryOptions{ColumnWidth: r.width.Get, Gap: 10}, func(i int) {
			r.made++
			r.built[i] = true
			ui.OnCleanup(func() { delete(r.built, i) })
			ui.Box().Style(s.Height(float32(40 + i%3*30))).Label("tile " + strconv.Itoa(i))
		}).Style(s.Size(700, 500))
	})
	settleMasonry(tt)
	return tt, r
}

// settleMasonry lets the measured heights come in.
func settleMasonry(tt *ui.Tester) {
	for range 6 {
		tt.Frame()
	}
}

func masonryTile(t *testing.T, tt *ui.Tester, i int) ui.Rect {
	t.Helper()
	r, ok := tt.Find("tile " + strconv.Itoa(i))
	if !ok {
		t.Fatalf("no tile %d", i)
	}
	return r
}

func TestMasonryVirtualizesAndMeasures(t *testing.T) {
	const n = 100000
	tt, r := masonryTester(t, n)
	if len(r.built) == 0 || len(r.built) > 120 {
		t.Fatalf("built %d of %d", len(r.built), n)
	}
	if !r.built[0] || !r.built[2] || r.built[5000] {
		t.Fatalf("wrong items built: %v", r.built[5000])
	}
	a, b, d := masonryTile(t, tt, 0), masonryTile(t, tt, 1), masonryTile(t, tt, 3)
	if a.W < 226 || a.W > 227 || b.X < 236 || b.X > 237 {
		t.Fatalf("three columns in 700: tile 0 %v, tile 1 %v", a, b)
	}
	// Measured: tile 0 is 40 high, so tile 3 goes under it at 40 + 10.
	if d.X != 0 || d.Y != 50 {
		t.Fatalf("tile 3 at %v; texts %q", d, tt.Texts())
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, 600000)
	settleMasonry(tt)
	if len(r.built) == 0 || len(r.built) > 120 || r.built[0] {
		t.Fatalf("after scrolling built %d, includes first %v", len(r.built), r.built[0])
	}
}

func TestMasonryFollowsItemsAndWidth(t *testing.T) {
	tt, r := masonryTester(t, 6)
	r.items.Set([]int{3, 0, 1})
	settleMasonry(tt)
	if len(r.built) != 3 || r.made != 6 {
		t.Fatalf("built %v after %d rows, want the kept 3 of 6", r.built, r.made)
	}
	if at := masonryTile(t, tt, 3); at.X != 0 || at.Y != 0 {
		t.Fatalf("tile 3 did not move to the front: %v", at)
	}
	r.width.Set(400)
	settleMasonry(tt)
	if a, b := masonryTile(t, tt, 3), masonryTile(t, tt, 0); a.W != 700 || b.X != 0 || b.Y != 50 {
		t.Fatalf("one column of 400 at least: %v, %v", a, b)
	}
	r.items.Set(nil)
	if settleMasonry(tt); len(r.built) != 0 {
		t.Fatalf("no items show %v", r.built)
	}
}

func TestMasonrySnapshot(t *testing.T) {
	snapshot(t, "masonry", 520, 300, func() {
		k := core.Tokens()
		Masonry(upTo(9), self, MasonryOptions{ColumnWidth: fixed(float32(150))}, func(i int) {
			ui.Column().Style(s.Height(float32(50+i%4*25)), s.Padding(8), s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4)).
				Children(func() { ui.Text("Card " + strconv.Itoa(i+1)) })
		}).Style(s.Size(500, 280), s.Margin(10))
	})
}
