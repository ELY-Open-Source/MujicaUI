package data

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DataColumn is a column of a DataTable showing rows of type R.
type DataColumn[R any] struct {
	// ID identifies the column in sort, layout and visibility; required, unique.
	ID    string
	Title string
	// Width is in DIPs; 0 shares the room left. MinWidth bounds resizing.
	Width, MinWidth float32
	Align           s.Alignment
	// Sortable lets a header click sort by the column; local mode needs Compare.
	Sortable bool
	// Compare orders two rows, as cmp.Compare does.
	Compare func(a, b R) int
	// Text is the cell's plain text, for filtering and the default cell; required.
	Text func(r R) string
	// Cell builds a custom cell; nil shows Text.
	Cell func(r R)
}

// DataTableOptions configure a DataTable. A nil signal or set is the table's own.
type DataTableOptions[R any, K comparable] struct {
	Columns []DataColumn[R]
	// Key returns a row's stable ID; required.
	Key func(r R) K
	// Selection holds the chosen row IDs of a table choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Sort is the order a header click or the column menu sets.
	Sort *ui.Signal[ui.SortOrder]
	// Filter follows and keeps rows whose cells contain it, ignoring case, in local mode.
	Filter func() string
	// Hidden names the columns not shown, by ID.
	Hidden *ui.Set[string]
	// Layout is the column order and widths the user set; make it with ui.TableLayout.Equal.
	Layout *ui.Signal[ui.TableLayout]
	// Controlled shows rows as given: the caller sorts and filters on OnSort.
	Controlled bool
	// Version follows and must change when rows change in place; a new slice is noticed.
	Version func() int
	// Empty follows and replaces the built-in "No items" text.
	Empty func() string
	// Status and Error follow, as a List's.
	Status func() DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r R)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

const dataTableMarkID = "mujica.select"

// DataTable shows rows in columns, building only those in view. selected is the chosen row's ID, or the last chosen with Selection; OnChange hears a new choice.
func DataTable[R any, K comparable, V ui.ListValue[R]](selected *ui.Signal[K], rows V, opts DataTableOptions[R, K]) ui.Element {
	dataTableCheck(opts)
	if selected == nil {
		panic("mujica: DataTable requires non-nil value signal")
	}
	need(rows, "DataTable", "rows")
	if opts.Hidden == nil {
		opts.Hidden = ui.NewSet[string]()
	}
	sort, layout := tableSignals(opts.Sort, opts.Layout)
	read, version, filter := core.List[R](rows), followed(opts.Version), followed(opts.Filter)
	all := ui.NewMemoFunc(func() []R {
		version()
		now := read()
		dataTableKeys(now, opts.Key)
		return now
	}, nil)
	view := ui.NewMemoFunc(func() []R {
		if opts.Controlled {
			return all.Get()
		}
		now := all.Get()
		at := DataTableRows(now, opts.Columns, sort.Get(), filter())
		out := make([]R, len(at))
		for i, j := range at {
			out[i] = now[j]
		}
		slog.Debug("mujica: data_table view", "rows", len(out), "of", len(now))
		return out
	}, nil)
	if opts.Selection != nil {
		ui.WatchFunc(all.Get, func(now, _ []R) { dataTablePrune(opts.Selection, now, opts.Key) }, nil)
	}
	none := func() bool { return len(all.Get()) == 0 }
	root := ui.Column().Style(s.MinHeight(0), s.Gap(core.Density().Unit()*2))
	onSort := func(order ui.SortOrder) {
		slog.Debug("mujica: data_table sort", "column", order.Column, "descending", order.Descending)
		if opts.OnSort != nil {
			opts.OnSort(order)
		}
	}
	return root.Children(func() {
		ui.Show(none, nil, func() {
			menu := &tableMenu{dataTableMenu(opts), sort, layout, opts.Hidden, onSort}
			ui.Row().Style(s.Justify(s.End)).Children(menu.button)
		})
		noMatch := core.Msg("data_table.noMatch")
		ui.Show(func() bool { return len(view.Get()) == 0 }, func() {
			DataPlaceholder(opts.Status, opts.Error, func() string {
				if !none() {
					return noMatch
				}
				return followed(opts.Empty)()
			}, core.Msg("list.empty"), opts.OnRetry)
		}, func() {
			frame := &tableFrame{sort: sort, layout: layout, onSort: onSort, onChoice: func() {
				slog.Debug("mujica: data_table select", "selected", selected.Peek())
				root.SetChanged()
			}}
			visible := ui.NewMemoFunc(func() []int { return dataTableVisible(opts) }, slices.Equal[[]int])
			ui.DynamicOn(func() string { return fmt.Sprint(visible.Get()) }, func(string) {
				vis := visible.Peek()
				frame.around(func(unit float32) (ui.Element, ui.Element) {
					t := ui.Table(view, opts.Key, dataTableColumns(unit, vis, opts.Columns), func(r R, col int) {
						if col == 0 {
							dataTableMark(selected, opts.Selection, opts.Key(r), frame.onChoice)
							return
						}
						if dc := opts.Columns[vis[col-1]]; dc.Cell != nil {
							dc.Cell(r)
						} else {
							ui.Text(func() string { return dc.Text(r) }).Style(s.SingleLine(true))
						}
					}).Select(selected).RowLabel(opts.Columns[vis[0]].Text)
					if opts.Selection != nil {
						t.SelectMany(opts.Selection)
					}
					if opts.OnSubmit != nil {
						t.OnActivate(opts.OnSubmit)
					}
					return frame.wire(t)
				})
			})
			dataFooter(opts.Status, opts.Error, opts.OnRetry)
		})
	})
}

func dataTableCheck[R any, K comparable](opts DataTableOptions[R, K]) {
	if opts.Key == nil || len(opts.Columns) == 0 {
		panic("mujica: DataTable needs Key and Columns")
	}
	seen := map[string]bool{}
	for _, col := range opts.Columns {
		if col.ID == "" || seen[col.ID] || col.ID == dataTableMarkID || col.Text == nil {
			panic("mujica: DataTable column needs a unique ID and Text: " + col.ID)
		}
		if col.Sortable && !opts.Controlled && col.Compare == nil {
			panic("mujica: sortable DataTable column needs Compare: " + col.ID)
		}
		seen[col.ID] = true
	}
}

// dataTableKeys panics on twin rows and on keys no lookup finds.
func dataTableKeys[R any, K comparable](rows []R, key func(R) K) {
	seen := make(map[K]bool, len(rows))
	for _, r := range rows {
		seen[key(r)] = true
	}
	if len(seen) != len(rows) {
		panic("mujica: DataTable rows with duplicate keys")
	}
	core.Unique(rows, key, "mujica: DataTable")
}

// dataTablePrune drops chosen IDs whose rows left the data.
func dataTablePrune[R any, K comparable](chosen *ui.Set[K], rows []R, key func(R) K) {
	gone := map[K]bool{}
	for _, id := range chosen.PeekKeys() {
		gone[id] = true
	}
	if len(gone) == 0 {
		return
	}
	for _, r := range rows {
		delete(gone, key(r))
	}
	for id := range gone {
		chosen.Delete(id)
	}
}

// dataTableMenu lists the columns for the column menu.
func dataTableMenu[R any, K comparable](opts DataTableOptions[R, K]) []tableColumn {
	cols := make([]tableColumn, len(opts.Columns))
	for i, col := range opts.Columns {
		cols[i] = tableColumn{ID: col.ID, Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, Sortable: col.Sortable}
	}
	return cols
}

// dataTableVisible lists the columns shown, by index.
func dataTableVisible[R any, K comparable](opts DataTableOptions[R, K]) []int {
	var vis []int
	for i, col := range opts.Columns {
		if !opts.Hidden.Has(col.ID) {
			vis = append(vis, i)
		}
	}
	if len(vis) == 0 {
		panic("mujica: DataTable with every column hidden")
	}
	return vis
}

func dataTableColumns[R any](unit float32, vis []int, columns []DataColumn[R]) []ui.TableColumn {
	// The check box keeps its full hit width inside MyGo's 2.5-unit cell padding.
	cols := []ui.TableColumn{{ID: dataTableMarkID, Width: theme.MinHitSize + 5*unit, Fixed: true, Align: s.Center}}
	for _, i := range vis {
		col := columns[i]
		cols = append(cols, ui.TableColumn{ID: col.ID, Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, Align: col.Align, Sortable: col.Sortable})
	}
	return cols
}

// dataTableMark draws the selection column: a check box, or a diamond on the chosen row.
func dataTableMark[K comparable](selected *ui.Signal[K], chosen *ui.Set[K], key K, onChoice func()) {
	k := core.Tokens()
	if chosen == nil {
		ui.Show(func() bool { return selected.Get() == key }, func() {
			ui.Box().Style(iconSize(8)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), k.AccentText)
			})
		})
		return
	}
	on := func() bool { return chosen.Has(key) }
	ui.ButtonBase().Role(ui.RoleCheckBox).Checked(on).Label(core.Msg("data_table.selectRow")).
		Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.NoShrink(true), s.Justify(s.Center), s.Radius(theme.ControlRadius)).
		OnClick(func() {
			chosen.Toggle(key)
			slog.Debug("mujica: data_table toggle", "on", chosen.PeekHas(key))
			onChoice()
		}).
		Children(func() { dataTableCheckBox(on) })
}

// DataTableRows sorts and filters rows as a local DataTable does; it returns indices.
func DataTableRows[R any](rows []R, cols []DataColumn[R], sort ui.SortOrder, filter string) []int {
	view := make([]int, 0, len(rows))
	q := strings.ToLower(filter)
	for i, r := range rows {
		if q == "" || dataTableMatch(r, cols, q) {
			view = append(view, i)
		}
	}
	for _, col := range cols {
		if col.ID == sort.Column && col.Compare != nil {
			cmp := col.Compare
			slices.SortStableFunc(view, func(a, b int) int {
				if sort.Descending {
					return cmp(rows[b], rows[a])
				}
				return cmp(rows[a], rows[b])
			})
		}
	}
	return view
}

func dataTableMatch[R any](r R, cols []DataColumn[R], q string) bool {
	for _, col := range cols {
		if strings.Contains(strings.ToLower(col.Text(r)), q) {
			return true
		}
	}
	return false
}
