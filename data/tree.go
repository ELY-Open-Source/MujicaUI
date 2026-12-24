package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TreeOptions configure a Tree of items of type K, which are also their keys.
type TreeOptions[K comparable] struct {
	// Roots follows.
	Roots func() []K
	// Children follows and returns an item's children: nil for a leaf, empty while unloaded; required.
	Children func(item K) []K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item K) string
	// ItemStatus follows and returns the load state of an item's children; nil means loaded.
	ItemStatus func(item K) DataStatus
	// Load asks for an item's children when it opens DataUnloaded, and on retry.
	Load func(item K)
	// Open holds the items that show their children; nil keeps them in the tree.
	Open *ui.Set[K]
	// Selection holds the chosen items of a tree choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Empty follows and replaces the built-in "No items" text.
	Empty func() string
	// Status and Error follow, as a List's.
	Status func() DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item K)
	// OnRetry runs on the retry action of a failed first load.
	OnRetry func()
}

// treeLoads asks for the children of open items, for Tree and TreeTable.
type treeLoads[K comparable] struct {
	open   *ui.Set[K]
	status func(K) DataStatus
	load   func(K)
	// asked holds the open items whose children load was asked for.
	asked map[K]bool
}

// watch asks for the unloaded children of item while it is open, once.
func (t *treeLoads[K]) watch(item K) {
	if t.status == nil {
		return
	}
	ui.Watch(func() bool { return t.status(item) == DataUnloaded && t.open.Has(item) }, func(wanted, _ bool) {
		if !wanted {
			delete(t.asked, item)
			return
		}
		if t.asked[item] {
			return
		}
		if t.load == nil {
			panic("mujica: tree item unloaded without Load")
		}
		t.asked[item] = true
		slog.Debug("mujica: tree load", "item", item)
		t.load(item)
	})
}

// show shows the loading or failure of item's children.
func (t *treeLoads[K]) show(item K) {
	if t.status == nil {
		return
	}
	t.watch(item)
	ui.DynamicOn(func() DataStatus { return t.status(item) }, func(st DataStatus) {
		switch st {
		case DataLoading:
			core.Spinner(core.SpinnerOptions{Size: 14, Label: always(core.Msg("list.loading")), ShowLabel: true})
		case DataFailed:
			ui.Row().Style(s.Gap(core.Density().Unit()), s.TextColor(core.Tokens().Danger)).Children(func() {
				ui.Icon(icons.Must("circle-alert")).Style(iconSize(14))
				ui.Text(core.Msg("list.failed")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			})
			input.Button(core.Msg("list.retry"), func() {
				slog.Debug("mujica: tree retry", "item", item)
				t.load(item)
			}, input.ButtonOptions{Variant: always(input.Ghost)}).Style(s.MinHeight(theme.MinHitSize))
		}
	})
}

// emptied drops the choice of several and what was asked for as a tree loses its last item.
func (t *treeLoads[K]) emptied(empty func() bool, chosen *ui.Set[K]) {
	ui.Watch(func() bool {
		// A watch of fixed roots alone would read no signal.
		t.open.Len()
		return empty()
	}, func(on, _ bool) {
		if !on {
			return
		}
		clear(t.asked)
		if chosen != nil {
			chosen.Clear()
		}
	})
}

// treeEntry is an item of a tree that shows, as a row.
type treeEntry[K comparable] struct {
	item  K
	depth int
	// branch says the item has children, or may.
	branch bool
}

// treeRows lists the items that show, and checks that each shows once.
func treeRows[K comparable](roots []K, children func(K) []K, open *ui.Set[K], component string) []treeEntry[K] {
	// A watch of fixed items alone would read no signal.
	open.Len()
	var rows []treeEntry[K]
	seen := map[K]bool{}
	var walk func(items []K, depth int)
	walk = func(items []K, depth int) {
		for _, it := range items {
			kids := children(it)
			on := kids != nil && open.Has(it)
			rows = append(rows, treeEntry[K]{it, depth, kids != nil})
			// A twin that holds itself would never end.
			if on && !seen[it] {
				seen[it] = true
				walk(kids, depth+1)
			}
		}
	}
	walk(roots, 0)
	core.Unique(rows, func(e treeEntry[K]) K { return e.item }, "mujica: "+component)
	return rows
}

// Tree shows items in a hierarchy, building only the rows in view. selected is the chosen item, or the last chosen with Selection.
func Tree[K comparable](selected *ui.Signal[K], opts TreeOptions[K]) ui.Element {
	if opts.Children == nil || opts.Label == nil {
		panic("mujica: Tree needs Children and Label")
	}
	if selected == nil {
		panic("mujica: Tree requires non-nil value signal")
	}
	if opts.Open == nil {
		opts.Open = ui.NewSet[K]()
	}
	k, d, roots := core.Tokens(), core.Density(), followed(opts.Roots)
	loads := &treeLoads[K]{opts.Open, opts.ItemStatus, opts.Load, map[K]bool{}}
	empty := func() bool { return len(roots()) == 0 }
	loads.emptied(empty, opts.Selection)
	// MyGo's tree drops twins in silence, and one inside itself never ends.
	ui.Effect(func() { treeRows(roots(), opts.Children, opts.Open, "Tree") })
	root := ui.Column().Style(s.MinHeight(0))
	return root.Children(func() {
		ui.Show(empty, func() {
			DataPlaceholder(opts.Status, opts.Error, opts.Empty, core.Msg("list.empty"), opts.OnRetry)
		}, func() {
			t := ui.Tree(roots, func(item K) K { return item }, opts.Children, func(item K, r ui.TreeRow) {
				// Tree rows pad by one unit above and below.
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(d.ControlHeight()-2*d.Unit()), s.Gap(d.Unit()*2)).Children(func() {
					ui.Text(func() string { return opts.Label(item) }).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					loads.show(item)
					chosenCheck(r.Selected)
				})
			}).Indent(4*d.Unit()).Expanded(opts.Open).Select(selected).RowLabel(opts.Label).Style(dataFrame(), s.Padding(d.Unit()))
			t.SelectionColor(k.Selection)
			if opts.Selection != nil {
				t.SelectMany(opts.Selection)
			}
			if opts.OnSubmit != nil {
				t.OnActivate(opts.OnSubmit)
			}
			t.Element.OnChange(func() {
				slog.Debug("mujica: tree changed", "selected", selected.Peek())
				root.SetChanged()
			})
			dataFooter(opts.Status, opts.Error, opts.OnRetry)
		})
	})
}
