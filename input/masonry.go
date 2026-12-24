package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// MasonryOptions configure a Masonry.
type MasonryOptions struct {
	// ColumnWidth follows and is the narrowest column; nil or zero is 220. Columns fill the width.
	ColumnWidth func() float32
	// Gap is between items; zero is 3 spacing units.
	Gap float32
	// Estimate is the height assumed until an item is measured; zero is 160.
	Estimate float32
}

// masonryItems are the items with their keys and the place of each key.
type masonryItems[T any, K comparable] struct {
	all  []T
	keys []K
	at   map[K]int
}

// masonryLayout places the items in columns; byCol lists each column's items top to bottom.
type masonryLayout struct {
	colW    float32
	x, y, h []float32
	byCol   [][]int
	total   float32
}

// Masonry lays items in as many columns as fit, each into the shortest column, building only those in view; key is stable and unique per item.
func Masonry[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opts MasonryOptions, item func(T)) ui.Element {
	if key == nil || item == nil {
		panic("mujica: Masonry needs Key and item")
	}
	list := core.List[T](items)
	if list == nil {
		panic("mujica: Masonry requires non-nil items")
	}
	masonrySize(opts.Gap)
	masonrySize(opts.Estimate)
	gap, est, colMin := cmp.Or(opts.Gap, 3*core.Density().Unit()), cmp.Or(opts.Estimate, 160), optional(opts.ColumnWidth)
	// heights are the measured ones, and version counts their changes.
	heights, version, rows := map[K]float32{}, ui.NewSignal(0), map[K]ui.Element{}
	scroll := ui.NewScrollState()
	sc := ui.ScrollView().TrackScroll(scroll)
	size := sc.Size()
	width := ui.NewMemo(func() float32 { return size.Get().Width })
	data := ui.NewMemoFunc(func() masonryItems[T, K] { return masonryRead(list(), key) }, nil)
	place := ui.NewMemoFunc(func() masonryLayout {
		version.Get()
		w, least, keys := width.Get(), cmp.Or(masonrySize(colMin()), 220), data.Get().keys
		if w == 0 {
			return masonryLayout{} // not laid out yet
		}
		cols := max(1, int((w+gap)/(least+gap)))
		return masonryPlace(keys, cols, (w-gap*float32(cols-1))/float32(cols), gap, est, heights)
	}, nil)
	ui.WatchFunc(place.Get, func(l, _ masonryLayout) {
		slog.Debug("mujica: masonry layout", "items", len(l.y), "columns", len(l.byCol))
	}, nil)
	// spot is where the item of k goes, empty as it leaves.
	spot := func(k K) (at ui.Rect) {
		l := place.Get()
		if i, ok := data.Get().at[k]; ok && i < len(l.y) {
			at = ui.Rect{X: l.x[i], Y: l.y[i], W: l.colW, H: l.h[i]}
		}
		return at
	}
	ui.AfterFrame(func() {
		changed := false
		for k, row := range rows {
			if h := row.LayoutBounds().H; h > 0 && math.Abs(float64(h-spot(k).H)) > 0.5 {
				heights[k], changed = h, true
			}
		}
		if changed {
			version.Set(version.Peek() + 1)
		}
	})
	return sc.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(func() float32 { return place.Get().total })).Children(func() {
			ui.For(func() []T {
				all, l, top, view := data.Get().all, place.Get(), scroll.Y(), size.Get().Height
				var seen []T
				for _, i := range l.between(top-view/2, top+view*1.5) {
					seen = append(seen, all[i])
				}
				return seen
			}, key, func(it T) {
				k := key(it)
				row := ui.Column().Style(s.Position(s.Absolute), s.Left(func() float32 { return spot(k).X }),
					s.Top(func() float32 { return spot(k).Y }), s.Width(func() float32 { return spot(k).W }))
				rows[k] = row
				ui.OnCleanup(func() {
					// A changed item's new row may have the key by now.
					if rows[k] == row {
						delete(rows, k)
					}
				})
				row.Children(func() { item(it) })
			})
		})
	})
}

// masonrySize checks a size and hands it on.
func masonrySize(v float32) float32 {
	if v < 0 {
		panic("mujica: Masonry count and sizes must not be negative")
	}
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 1) {
		panic(fmt.Sprintf("mujica: Masonry invalid size %v (must be finite)", v))
	}
	return v
}

// masonryRead keys the items and checks that no two share a key.
func masonryRead[T any, K comparable](all []T, key func(T) K) masonryItems[T, K] {
	d := masonryItems[T, K]{all: all, keys: make([]K, len(all)), at: make(map[K]int, len(all))}
	for i, it := range all {
		// Alone, for the message of a key that no lookup finds.
		core.Unique(all[i:i+1], key, "mujica: Masonry")
		k := key(it)
		if _, twin := d.at[k]; twin {
			panic(fmt.Sprintf("mujica: Masonry key repeated: %v", k))
		}
		d.keys[i], d.at[k] = k, i
	}
	return d
}

// masonryPlace puts each item into the shortest column, using measured heights or est.
func masonryPlace[K comparable](keys []K, cols int, colW, gap, est float32, heights map[K]float32) masonryLayout {
	n := len(keys)
	l := masonryLayout{colW: colW, x: make([]float32, n), y: make([]float32, n), h: make([]float32, n), byCol: make([][]int, cols)}
	colH := make([]float32, cols)
	for i, k := range keys {
		col := 0
		for j := range cols {
			if colH[j] < colH[col] {
				col = j
			}
		}
		h, ok := heights[k]
		if !ok {
			h = est
		}
		l.x[i], l.y[i], l.h[i] = float32(col)*(colW+gap), colH[col], h
		l.byCol[col] = append(l.byCol[col], i)
		colH[col] += h + gap
	}
	for _, h := range colH {
		l.total = max(l.total, h-gap)
	}
	return l
}

// between returns the items that show between top and bottom, column by column.
func (l masonryLayout) between(top, bottom float32) []int {
	var seen []int
	for _, list := range l.byCol {
		from := sort.Search(len(list), func(j int) bool { i := list[j]; return l.y[i]+l.h[i] >= top })
		for _, i := range list[from:] {
			if l.y[i] > bottom {
				break
			}
			seen = append(seen, i)
		}
	}
	return seen
}
