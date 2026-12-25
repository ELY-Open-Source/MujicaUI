package data

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tableFrame puts a ui.Table in the look of the library and tells its sorts from its choices, for DataTable and TreeTable.
type tableFrame struct {
	sort     *ui.Signal[ui.SortOrder]
	layout   *ui.Signal[ui.TableLayout]
	onSort   func(ui.SortOrder)
	onChoice func()
}

// tableSignals makes the signals the caller left out.
func tableSignals(sort *ui.Signal[ui.SortOrder], layout *ui.Signal[ui.TableLayout]) (*ui.Signal[ui.SortOrder], *ui.Signal[ui.TableLayout]) {
	if sort == nil {
		sort = ui.NewSignal(ui.SortOrder{})
	}
	if layout == nil {
		layout = ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	}
	return sort, layout
}

// dataRowUnit is the table spacing unit: rows reach the density's height and fit scaled text.
func dataRowUnit() float32 {
	// MyGo rows and the header are 8 units high with 1.5 units of padding above and below.
	return max(core.Density().ControlHeight()/8, core.FontSize(theme.BodySize)*theme.LineHeight/5)
}

// tableLayoutCopy shares nothing with l, so in-place edits show as changes.
func tableLayoutCopy(l ui.TableLayout) ui.TableLayout {
	return ui.TableLayout{Order: slices.Clone(l.Order), Widths: maps.Clone(l.Widths)}
}

// around shows what make returns, a table and its rows, in the theme's colors at the table's own spacing.
func (f *tableFrame) around(make func(unit float32) (table, rows ui.Element)) {
	c, unit := ui.Current(), dataRowUnit()
	spaced := ui.NewMemo(func() *ui.Theme {
		t := *c.Theme()
		t.Spacing = unit
		return &t
	})
	var rows ui.Element
	box := ui.Themed(spaced).Style(s.Background(s.Transparent), s.Grow(1), s.MinHeight(0))
	box.Children(func() {
		var table ui.Element
		table, rows = make(unit)
		table.Style(dataFrame())
	})
	// The table clips its rows, whose ring would be cut away.
	rows.FocusRing(false)
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(rows.FocusVisible) {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		rows.FocusVisible()
		box.Repaint()
	})
}

// wire gives t the sort, the layout and the row look, and reports what the user changes.
func (f *tableFrame) wire[T any, K comparable](t *ui.TableElement[T, K]) (table, rows ui.Element) {
	// The table writes these, so that a difference tells a header click from a new choice.
	order, layout := ui.NewSignal(f.sort.Peek()), ui.NewSignalFunc(tableLayoutCopy(f.layout.Peek()), ui.TableLayout.Equal)
	ui.Watch(f.sort.Get, func(now, _ ui.SortOrder) { order.Set(now) })
	ui.WatchFunc(f.layout.Get, func(now, _ ui.TableLayout) { layout.Set(tableLayoutCopy(now)) }, nil)
	t.Rows.SelectionColor(core.Tokens().Selection)
	t.Sort(order).Columns(layout).RowHeight(0)
	t.Element.OnChange(func() {
		if now := order.Peek(); now != f.sort.Peek() {
			f.sort.Set(now)
			f.onSort(now)
			return
		}
		if now := layout.Peek(); !now.Equal(f.layout.Peek()) {
			f.layout.Set(tableLayoutCopy(now))
			return
		}
		f.onChoice()
	})
	return t.Element, t.Rows.Element
}
