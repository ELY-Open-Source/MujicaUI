package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// TreeColumn is a column of a TreeTable; the first shows the arrows.
type TreeColumn[K comparable] struct {
	// ID identifies the column in sort and layout; required, unique.
	ID    string
	Title string
	// Width is in DIPs; 0 shares the room left. MinWidth bounds resizing.
	Width, MinWidth float32
	Align           s.Alignment
	// Compare orders siblings, as cmp.Compare does; nil makes the column unsortable.
	Compare func(a, b K) int
	// Cell builds the item's cell in this column; required.
	Cell func(item K)
}

// TreeTableOptions configure a TreeTable of items of type K. A nil signal or set is the table's own.
type TreeTableOptions[K comparable] struct {
	Columns []TreeColumn[K]
	// Roots follows.
	Roots func() []K
	// Children follows and returns kids (nil leaf, empty unloaded); required; return a new slice on change.
	Children func(item K) []K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item K) string
	// ItemStatus follows and returns the load state of an item's children; nil means loaded.
	ItemStatus func(item K) DataStatus
	// Load asks for an item's children when it opens DataUnloaded, and on retry.
	Load func(item K)
	// Open holds the items that show their children.
	Open *ui.Set[K]
	// Selection holds the chosen items of a table choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Sort orders siblings by a column; the header shows it.
	Sort *ui.Signal[ui.SortOrder]
	// Layout is the column order and widths the user set; make it with ui.TableLayout.Equal.
	Layout *ui.Signal[ui.TableLayout]
	// Empty, Status and Error follow, as a List's.
	Empty  func() string
	Status func() DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item K)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// OnRetry runs on the retry action of a failed first load.
	OnRetry func()
}

// treeSorted caches one sibling list sorted, until its source or the sort changes.
type treeSorted[K comparable] struct {
	src  *K
	n    int
	sort ui.SortOrder
	out  []K
}

// TreeTable shows a hierarchy in sortable, resizable columns, building only rows in view. selected is the chosen item, or the last chosen with Selection; OnChange hears a new choice.
func TreeTable[K comparable](selected *ui.Signal[K], opts TreeTableOptions[K]) ui.Element {
	treeTableCheck(opts)
	if selected == nil {
		panic("mujica: TreeTable requires non-nil value signal")
	}
	if opts.Open == nil {
		opts.Open = ui.NewSet[K]()
	}
	d := core.Density()
	roots := followed(opts.Roots)
	sort, layout := tableSignals(opts.Sort, opts.Layout)
	loads := &treeLoads[K]{opts.Open, opts.ItemStatus, opts.Load, map[K]bool{}}
	empty := func() bool { return len(roots()) == 0 }
	loads.emptied(empty, opts.Selection)
	rows := ui.NewMemoFunc(treeTableRows(opts, roots, sort), nil)
	root := ui.Column().Style(s.MinHeight(0), s.Gap(d.Unit()*2))
	onSort := func(order ui.SortOrder) {
		slog.Debug("mujica: tree_table sort", "column", order.Column, "descending", order.Descending)
		if opts.OnSort != nil {
			opts.OnSort(order)
		}
	}
	cols, menu := make([]ui.TableColumn, len(opts.Columns)), make([]tableColumn, len(opts.Columns))
	for i, col := range opts.Columns {
		cols[i] = ui.TableColumn{ID: col.ID, Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, Align: col.Align, Sortable: col.Compare != nil}
		menu[i] = tableColumn{ID: col.ID, Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, Sortable: col.Compare != nil}
	}
	return root.Children(func() {
		ui.Show(empty, func() {
			DataPlaceholder(opts.Status, opts.Error, opts.Empty, core.Msg("list.empty"), opts.OnRetry)
		}, func() {
			ui.Row().Style(s.Justify(s.End)).Children((&tableMenu{menu, sort, layout, nil, onSort}).button)
			frame := &tableFrame{sort: sort, layout: layout, onSort: onSort, onChoice: func() {
				slog.Debug("mujica: tree_table select", "selected", selected.Peek())
				root.SetChanged()
			}}
			keys := &treeKeys[K]{ui.Current(), dataRowUnit(), rows, selected, opts.Selection, opts.Open, opts.Children, frame.onChoice}
			frame.around(func(unit float32) (ui.Element, ui.Element) {
				t := ui.Table(rows, treeEntry[K].key, cols, func(e treeEntry[K], col int) {
					if col > 0 {
						opts.Columns[col].Cell(e.item)
						return
					}
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit()*2)).Children(func() {
						ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							keys.arrow(e)
							opts.Columns[0].Cell(e.item)
						})
						loads.show(e.item)
						chosenCheck(func() bool {
							if opts.Selection != nil {
								return opts.Selection.Has(e.item)
							}
							return selected.Get() == e.item
						})
					})
				}).Select(selected).RowLabel(func(e treeEntry[K]) string { return opts.Label(e.item) })
				if opts.Selection != nil {
					t.SelectMany(opts.Selection)
				}
				if opts.OnSubmit != nil {
					t.OnActivate(func(e treeEntry[K]) { opts.OnSubmit(e.item) })
				}
				t.Rows.OnKey(func(e ui.KeyEvent) bool { return t.Rows.Focused() && keys.press(e) })
				return frame.wire(t)
			})
			dataFooter(opts.Status, opts.Error, opts.OnRetry)
		})
	})
}

// treeTableRows lists the items that show, siblings sorted.
func treeTableRows[K comparable](opts TreeTableOptions[K], roots func() []K, sort *ui.Signal[ui.SortOrder]) func() []treeEntry[K] {
	var top treeSorted[K]
	cached := map[K]treeSorted[K]{}
	return func() []treeEntry[K] {
		order := sort.Get()
		var cmp func(a, b K) int
		for _, col := range opts.Columns {
			if col.ID == order.Column {
				cmp = col.Compare
			}
		}
		sorted := func(src []K, cache *treeSorted[K]) []K {
			if cmp == nil || len(src) < 2 {
				return src
			}
			if cache.src == &src[0] && cache.n == len(src) && cache.sort == order {
				return cache.out
			}
			out := slices.Clone(src)
			slices.SortStableFunc(out, func(a, b K) int {
				if order.Descending {
					return cmp(b, a)
				}
				return cmp(a, b)
			})
			*cache = treeSorted[K]{src: &src[0], n: len(src), sort: order, out: out}
			return out
		}
		return treeRows(sorted(roots(), &top), func(item K) []K {
			kids := opts.Children(item)
			// Only the children that show are worth sorting.
			if len(kids) < 2 || cmp == nil || !opts.Open.Has(item) {
				return kids
			}
			cache := cached[item]
			out := sorted(kids, &cache)
			cached[item] = cache
			return out
		}, opts.Open, "TreeTable")
	}
}

func treeTableCheck[K comparable](opts TreeTableOptions[K]) {
	if opts.Children == nil || opts.Label == nil || len(opts.Columns) == 0 {
		panic("mujica: TreeTable needs Columns, Children and Label")
	}
	seen := map[string]bool{}
	for _, col := range opts.Columns {
		if col.ID == "" || seen[col.ID] || col.Cell == nil {
			panic("mujica: TreeTable column needs a unique ID and Cell: " + col.ID)
		}
		seen[col.ID] = true
	}
}
