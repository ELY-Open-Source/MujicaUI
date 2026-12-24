package data

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tableColumn is what the column menu knows of a column.
type tableColumn struct {
	ID, Title       string
	Width, MinWidth float32
	Sortable        bool
}

// tableWidthStep is how far one Narrower or Wider press resizes a column.
const tableWidthStep float32 = 16

// tableMenu is the keyboard path to sort, move, resize and, with hidden, show columns.
type tableMenu struct {
	cols   []tableColumn
	sort   *ui.Signal[ui.SortOrder]
	layout *ui.Signal[ui.TableLayout]
	// hidden names the columns not shown; nil shows them all for good.
	hidden *ui.Set[string]
	onSort func(ui.SortOrder)
}

// button opens the menu.
func (m *tableMenu) button() {
	k, u := core.Tokens(), core.Density().Unit()
	open := ui.NewSignal(false)
	b := input.Button(core.Msg("data_table.columns"), func() { open.Set(!open.Peek()) },
		input.ButtonOptions{Variant: always(input.Secondary), Icon: always(icons.Must("settings"))})
	core.CloseBlocked(b, open, nil, func() {
		ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Label(core.Msg("data_table.columns")).Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
				s.Radius(theme.PopupRadius), s.LineHeight(theme.LineHeight), s.Padding(u*2), s.Gap(u), s.MinWidth(240))
			ui.For(func() []string { return tableOrder(m.cols, m.layout.Get()) }, func(id string) string { return id }, func(id string) {
				col := m.cols[slices.IndexFunc(m.cols, func(col tableColumn) bool { return col.ID == id })]
				ui.Row().Style(s.Gap(u)).Children(func() {
					if m.hidden != nil {
						m.visibility(col)
					} else {
						ui.Text(col.Title).Style(s.SingleLine(true), s.Grow(1), s.Padding(0, u*2))
					}
					m.actions(col)
				})
			})
		}, ui.Placement{Offset: u})
	})
}

// actions are one column's sort, move and width buttons.
func (m *tableMenu) actions(col tableColumn) {
	act := func(icon, key string, off func() bool, onClick func()) {
		iconButton(icon, fmt.Sprintf(core.Msg(key), col.Title), onClick).Disabled(followed(off))
	}
	sortBy := func(icon, key string, desc bool) {
		order := ui.SortOrder{Column: col.ID, Descending: desc}
		act(icon, key, func() bool { return m.sort.Get() == order }, func() {
			m.sort.Set(order)
			slog.Debug("mujica: table sort", "column", col.ID, "descending", desc)
			m.onSort(order)
		})
	}
	if col.Sortable {
		sortBy("arrow-up", "data_table.sortAsc", false)
		sortBy("arrow-down", "data_table.sortDesc", true)
	}
	move := func(icon, key string, step int) {
		to := func(order []string) int { return slices.Index(order, col.ID) + step }
		act(icon, key, func() bool {
			i := to(tableOrder(m.cols, m.layout.Get()))
			return i < 0 || i >= len(m.cols)
		}, func() {
			l := m.layout.Peek()
			ids := tableOrder(m.cols, l)
			i := to(ids)
			ids[i-step], ids[i] = ids[i], ids[i-step]
			l.Order = ids
			m.layout.Set(l)
			slog.Debug("mujica: table move", "column", col.ID, "to", i)
		})
	}
	move("chevron-left", "data_table.moveLeft", -1)
	move("chevron-right", "data_table.moveRight", 1)
	least := max(col.MinWidth, tableWidthStep)
	act("minus", "data_table.narrower", func() bool { return tableWidth(col, m.layout.Get()) <= least }, func() {
		m.setWidth(col.ID, max(least, tableWidth(col, m.layout.Peek())-tableWidthStep))
	})
	act("plus", "data_table.wider", nil, func() { m.setWidth(col.ID, tableWidth(col, m.layout.Peek())+tableWidthStep) })
}

// visibility is a column's show/hide check box; the last visible one cannot hide.
func (m *tableMenu) visibility(col tableColumn) {
	d := core.Density()
	u := d.Unit()
	on := func() bool { return !m.hidden.Has(col.ID) }
	last := func() bool {
		return on() && !slices.ContainsFunc(m.cols, func(o tableColumn) bool { return o.ID != col.ID && !m.hidden.Has(o.ID) })
	}
	ui.ButtonBase().Role(ui.RoleCheckBox).Checked(on).Label(col.Title).Disabled(last).
		Style(s.MinHeight(d.ControlHeight()), s.Grow(1), s.Padding(0, u*2), s.Gap(u*2), s.Justify(s.Start), s.Radius(theme.ControlRadius),
			s.Hover(s.Background(core.Tokens().SurfaceHover))).
		OnClick(func() {
			m.hidden.Toggle(col.ID)
			slog.Debug("mujica: table column", "id", col.ID, "visible", !m.hidden.PeekHas(col.ID))
		}).
		Children(func() {
			dataTableCheckBox(on)
			ui.Text(col.Title).Style(s.SingleLine(true))
		})
}

// tableOrder lists column IDs as the layout orders them, the rest after.
func tableOrder(cols []tableColumn, l ui.TableLayout) []string {
	var ids []string
	for _, id := range l.Order {
		if slices.ContainsFunc(cols, func(col tableColumn) bool { return col.ID == id }) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, col := range cols {
		if !slices.Contains(ids, col.ID) {
			ids = append(ids, col.ID)
		}
	}
	return ids
}

// tableWidth is a column's set width; a sharing column starts from its least, at least 120.
func tableWidth(col tableColumn, l ui.TableLayout) float32 {
	if w, ok := l.Widths[col.ID]; ok {
		return w
	}
	if col.Width > 0 {
		return col.Width
	}
	return max(col.MinWidth, 120)
}

func (m *tableMenu) setWidth(id string, w float32) {
	l := m.layout.Peek()
	widths := maps.Clone(l.Widths)
	if widths == nil {
		widths = map[string]float32{}
	}
	widths[id] = w
	l.Widths = widths
	m.layout.Set(l)
	slog.Debug("mujica: table width", "column", id, "width", w)
}

// dataTableCheckBox draws a 16 DIP check box: OnAccent check on Accent when on.
func dataTableCheckBox(on func() bool) {
	k := core.Tokens()
	ui.Box().Role(ui.RoleNone).Style(iconSize(16), s.Radius(theme.ControlRadius), s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Background(k.Surface),
		s.When(on, s.BorderWidth(0), s.Background(k.Accent), s.TextColor(k.OnAccent))).Children(func() {
		ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(iconSize(14)) })
	})
}
