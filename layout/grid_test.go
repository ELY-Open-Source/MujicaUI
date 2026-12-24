package layout

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func high(h float32) ui.Element { return ui.Box().Style(s.Height(h)) }

func TestGridFixedAndFrTracks(t *testing.T) {
	var ae, be ui.Element
	open(t, 400, 300, func() {
		Grid(GridOptions{Columns: []s.Track{s.Fixed(100), s.Fr(1)}}, func() { ae, be = high(20), high(20) }).Style(s.Width(400))
	})
	if a, b := ae.Bounds(), be.Bounds(); a.W != 100 || b.X != 112 || b.W != 288 {
		t.Fatalf("tracks %v and %v at %v, want 100, 288 at 112", a.W, b.W, b.X)
	}
}

func TestGridSpans(t *testing.T) {
	var he, te, se ui.Element
	open(t, 400, 300, func() {
		Grid(GridOptions{Columns: []s.Track{s.Fr(1), s.Fr(1), s.Fr(1)}, Gap: SpaceS, RowGap: SpaceL}, func() {
			he = GridCell(GridCellOptions{ColumnSpan: -1}, func() { high(20) })
			te = GridCell(GridCellOptions{RowSpan: 2}, func() { high(10) })
			se = GridCell(GridCellOptions{Column: 3, Row: 3}, func() { high(30) })
			GridCell(GridCellOptions{Column: 2, Row: 2}, func() { high(30) })
		}).Style(s.Width(316))
	})
	head, tall, side := he.Bounds(), te.Bounds(), se.Bounds()
	if head.W != 316 {
		t.Fatalf("header width %v, want 316", head.W)
	}
	// Rows of 30 with a 16 gap: the tall cell spans 30+16+30.
	if tall.H != 76 {
		t.Fatalf("row-spanning cell height %v, want 76", tall.H)
	}
	if side.X != 216 || side.Y != tall.Y+46 {
		t.Fatalf("placed cell at %v,%v, want 216,%v", side.X, side.Y, tall.Y+46)
	}
}

// TestGridCellStretchesItsChild holds what build makes to the whole cell.
func TestGridCellStretchesItsChild(t *testing.T) {
	var e ui.Element
	open(t, 300, 300, func() {
		Grid(GridOptions{Rows: []s.Track{s.Fixed(80)}}, func() { GridCell(GridCellOptions{}, func() { e = ui.Box() }) }).Style(s.Width(200))
	})
	if r := e.Bounds(); r.W != 200 || r.H != 80 {
		t.Fatalf("child %vx%v, want the cell's 200x80", r.W, r.H)
	}
}

func TestGridRowTracksShareHeight(t *testing.T) {
	var ae, be ui.Element
	open(t, 300, 300, func() {
		Grid(GridOptions{Rows: []s.Track{s.Fixed(40), s.Fr(1)}, Gap: SpaceNone}, func() { ae, be = ui.Box(), ui.Box() }).Style(s.Height(200))
	})
	if a, b := ae.Bounds(), be.Bounds(); a.H != 40 || b.H != 160 {
		t.Fatalf("rows %v and %v, want 40 and 160", a.H, b.H)
	}
}

func TestGridRejects(t *testing.T) {
	const place, span = "mujica: GridCell Column and Row count from 1", "mujica: GridCell spans must be positive, or -1 for the rest"
	for o, want := range map[GridCellOptions]string{{Column: -1}: place, {Row: -1}: place, {ColumnSpan: -2}: span, {RowSpan: -2}: span} {
		refuses(t, want, func() { Grid(GridOptions{}, func() { GridCell(o, func() {}) }) })
	}
	refuses(t, "mujica: Grid needs children", func() { Grid(GridOptions{}, nil) })
	refuses(t, "mujica: GridCell needs build", func() { GridCell(GridCellOptions{}, nil) })
}

func TestGridSnapshot(t *testing.T) {
	snapshot(t, "grid", 420, 200, func() {
		k := core.Tokens()
		cell := func(text string) {
			ui.Box().Style(s.Align(s.Center), s.Justify(s.Center), s.Padding(8), s.Background(k.Surface),
				s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4)).
				Children(func() { ui.Text(text).Style(s.TextColor(k.TextMuted)) })
		}
		ui.Column().Style(s.Padding(16)).Children(func() {
			Grid(GridOptions{Columns: []s.Track{s.Fixed(96), s.Fr(1), s.Fr(1)}}, func() {
				GridCell(GridCellOptions{RowSpan: 2}, func() { cell("Fixed 96") })
				GridCell(GridCellOptions{ColumnSpan: 2}, func() { cell("Span 2") })
				cell("Fr 1")
				cell("Fr 1")
				GridCell(GridCellOptions{ColumnSpan: -1}, func() { cell("Across") })
			})
		})
	})
}
