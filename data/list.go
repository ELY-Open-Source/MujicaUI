package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ListOptions configure a List of items T keyed by K.
type ListOptions[T any, K comparable] struct {
	// Key returns an item's stable identity; required.
	Key func(item T) K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item T) string
	// Selection holds the chosen keys of a list choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Grid lays items out in columns at least ItemWidth wide, ItemHeight high.
	Grid                  bool
	ItemWidth, ItemHeight float32
	// Empty follows and replaces the built-in "No items" text.
	Empty func() string
	// Status follows; nil is DataReady.
	Status func() DataStatus
	// Error follows and describes a DataFailed status; empty uses the built-in text.
	Error func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item T)
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

// List shows items, building only those in view, as rows or a grid. selected is the chosen item's key, or the last chosen with Selection; a key no item has chooses none.
func List[T any, K comparable, V ui.ListValue[T]](selected *ui.Signal[K], items V, opts ListOptions[T, K], item func(item T)) ui.Element {
	if opts.Key == nil || opts.Label == nil {
		panic("mujica: List needs Key and Label")
	}
	if selected == nil {
		panic("mujica: List requires non-nil value signal")
	}
	need(item, "List", "item")
	all := itemsOf[T](items, opts.Key, "List")
	root := ui.Column().Style(s.MinHeight(0))
	return root.Children(func() {
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			DataPlaceholder(opts.Status, opts.Error, opts.Empty, core.Msg("list.empty"), opts.OnRetry)
		}, func() {
			var e ui.Element
			if opts.Grid {
				e = listGrid(selected, all, opts, item)
			} else {
				e = listRows(selected, all, opts, item)
			}
			e.Style(dataFrame()).OnChange(func() {
				slog.Debug("mujica: list changed", "selected", selected.Peek())
				root.SetChanged()
			})
			dataFooter(opts.Status, opts.Error, opts.OnRetry)
		})
	})
}

// dataFrame is the surface of a list, a tree or a table.
func dataFrame() s.Attr {
	k := core.Tokens()
	return s.Of(s.Grow(1), s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius))
}

func listRows[T any, K comparable](selected *ui.Signal[K], all *ui.Memo[[]T], opts ListOptions[T, K], item func(T)) ui.Element {
	k, d := core.Tokens(), core.Density()
	l := ui.List(all, opts.Key, func(it T, r ui.ListRow) {
		ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit()*2)).Children(func() { item(it) })
			chosenCheck(r.Selected)
		})
	}).Select(selected).RowLabel(opts.Label).SelectionColor(k.Selection).Style(s.Padding(d.Unit()))
	if opts.Selection != nil {
		l.SelectMany(opts.Selection)
	}
	if opts.OnSubmit != nil {
		l.OnActivate(opts.OnSubmit)
	}
	return l.Element
}

func listGrid[T any, K comparable](selected *ui.Signal[K], all *ui.Memo[[]T], opts ListOptions[T, K], item func(T)) ui.Element {
	k, d := core.Tokens(), core.Density()
	w, h := opts.ItemWidth, opts.ItemHeight
	if w <= 0 {
		w = 160
	}
	if h <= 0 {
		h = 120
	}
	var grid ui.Element
	g := ui.GridView(all, opts.Key, func(it T, r ui.ListRow) {
		// The face shows the choice in place of MyGo's cell, whose accent would hide the text.
		r.Element().Style(s.Padding(0), s.Align(s.Stretch), s.Justify(s.Start), s.Background(s.Transparent), s.TextColor(k.Text))
		ring := func() s.Color {
			switch {
			case !r.Selected():
				return s.Transparent
			case grid.Focused():
				return k.AccentText
			}
			return k.ControlBorder
		}
		ui.Column().Style(s.Grow(1), s.Padding(d.Unit()*2), s.Gap(d.Unit()), s.Radius(theme.ControlRadius),
			s.BorderWidth(2), s.BorderColor(ring), s.When(r.Selected, s.Background(k.Selection))).Children(func() {
			item(it)
			chosenCheck(r.Selected, s.Position(s.Absolute), s.Top(d.Unit()), s.Right(d.Unit()))
		})
	}).CellSize(w, h).Select(selected).ItemLabel(opts.Label).Style(s.Padding(d.Unit()*3, d.Unit()*2, d.Unit()*2))
	grid = g.Element
	if opts.Selection != nil {
		g.SelectMany(opts.Selection)
	}
	if opts.OnSubmit != nil {
		g.OnActivate(opts.OnSubmit)
	}
	return grid
}
