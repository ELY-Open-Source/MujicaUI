package finance

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// WatchItem is a watched symbol with its latest quote.
type WatchItem struct {
	// ID identifies the item in its group; unique.
	ID            string
	Symbol, Name  string
	Price         float64
	Change        float64
	ChangePercent float64
	Volume        float64
}

// WatchGroup is a named list of watched symbols.
type WatchGroup struct {
	// ID identifies the group; unique.
	ID    string
	Name  string
	Items []WatchItem
}

// WatchColumn is an optional Watchlist column.
type WatchColumn int

const (
	WatchPrice WatchColumn = iota
	WatchChange
	WatchVolume
)

var watchColumns = [3]string{"watchlist.price", "watchlist.change", "watchlist.volume"}

// WatchlistOptions configure a Watchlist.
type WatchlistOptions struct {
	// Decimals of prices; zero means 2.
	Decimals int
	// Group is the shown group's ID, empty for the first; nil keeps it inside.
	Group *ui.Signal[string]
	// Hidden names the columns not shown; nil keeps it inside.
	Hidden *ui.Set[WatchColumn]
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item WatchItem)
	// OnMove asks to move the items at rows before index to.
	OnMove func(rows []int, to int)
}

// Watchlist shows groups of symbols; selected holds the chosen item's ID.
func Watchlist[V ui.ListValue[WatchGroup]](selected *ui.Signal[string], groups V, opts WatchlistOptions) ui.Element {
	read := core.List[WatchGroup](groups)
	if selected == nil || read == nil || len(ui.Untrack(read)) == 0 {
		panic("mujica: Watchlist needs a state and a group")
	}
	dec := core.PriceDecimals("Watchlist", opts.Decimals)
	group, hidden := opts.Group, opts.Hidden
	if group == nil {
		group = ui.NewSignal("")
	}
	if hidden == nil {
		hidden = ui.NewSet[WatchColumn]()
	}
	groupID := func(g WatchGroup) string { return g.ID }
	itemID := func(it WatchItem) string { return it.ID }
	all := ui.NewMemoFunc(func() []WatchGroup {
		list := read()
		core.Unique(list, groupID, "mujica: Watchlist")
		return list
	}, nil)
	at := ui.NewMemo(func() int {
		list, id := all.Get(), group.Get()
		if id == "" || len(list) == 0 {
			return 0
		}
		i := slices.IndexFunc(list, func(g WatchGroup) bool { return g.ID == id })
		if i < 0 {
			panic("mujica: Watchlist Group out of range")
		}
		return i
	})
	items := ui.NewMemoFunc(func() []WatchItem {
		list, i := all.Get(), at.Get()
		if len(list) == 0 {
			return nil
		}
		core.Unique(list[i].Items, itemID, "mujica: Watchlist")
		return list[i].Items
	}, nil)
	items.Peek()
	// The tabs choose by ID, the group signal may hold the empty default.
	tab := ui.NewSignal(ui.Untrack(func() string { return all.Get()[at.Get()].ID }))
	ui.Watch(func() string {
		if list := all.Get(); len(list) > 0 {
			return list[at.Get()].ID
		}
		return ""
	}, func(id, _ string) { tab.Set(id) })
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.Grow(1), s.MinHeight(0))
	columnsName, emptyText := core.Msg("watchlist.columns"), core.Msg("watchlist.empty")
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			tabs := ui.NewMemoFunc(func() []navigation.Tab {
				var out []navigation.Tab
				for _, g := range all.Get() {
					out = append(out, navigation.Tab{ID: g.ID, Label: g.Name})
				}
				return out
			}, nil)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				navigation.Tabs(tab, tabs, navigation.TabsOptions{Label: core.Msg("watchlist.groups")}).OnChange(func() { group.Set(tab.Peek()) })
			})
			overlay.DropdownMenu("", overlay.DropdownMenuOptions{Icon: icons.Must("settings"), Label: columnsName}, func(m *overlay.PopupMenu) {
				for col, key := range watchColumns {
					column := WatchColumn(col)
					on := ui.NewSignal(ui.Untrack(func() bool { return !hidden.Has(column) }))
					m.Check(core.Msg(key), on, overlay.PopupMenuItemOptions{KeepOpen: true}).OnChange(func() {
						if on.Peek() {
							hidden.Delete(column)
						} else {
							hidden.Add(column)
						}
					})
				}
			})
		})
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			ui.Text(emptyText).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*3))
		}, func() {
			list := ui.List(items, itemID, func(it WatchItem, r ui.ListRow) { watchlistRow(it, r, hidden, dec) }).
				Select(selected).RowLabel(func(it WatchItem) string { return it.Symbol }).SelectionColor(k.Selection).
				Reorder(func(rows []int, to int) {
					slog.Debug("mujica: watchlist move", "rows", rows, "to", to)
					if opts.OnMove != nil {
						opts.OnMove(slices.Clone(rows), to)
					}
				})
			if opts.OnSubmit != nil {
				list.OnActivate(opts.OnSubmit)
			}
			list.Style(s.Grow(1), s.MinHeight(0), s.Padding(d.Unit()), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
				s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).OnChange(func() {
				slog.Debug("mujica: watchlist select", "symbol", selected.Peek())
				root.SetChanged()
			})
		})
	})
}

func watchlistRow(it WatchItem, r ui.ListRow, hidden *ui.Set[WatchColumn], dec int) {
	k, d := core.Tokens(), core.Density()
	column := func(col WatchColumn, cell func()) {
		ui.Show(func() bool { return !hidden.Has(col) }, cell)
	}
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
		ui.Icon(icons.Must("grip-vertical")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		ui.Column().Style(s.Grow(1), s.MinWidth(80)).Children(func() {
			ui.Text(it.Symbol).Style(s.Font(theme.MonoFont), s.FontWeight(700), s.SingleLine(true))
			if it.Name != "" {
				ui.Text(it.Name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			}
		})
		column(WatchPrice, func() {
			ui.Row().Style(s.Width(96), s.Justify(s.End)).Children(func() {
				PriceText(it.Price, PriceTextOptions{Decimals: dec})
			})
		})
		column(WatchChange, func() {
			ui.Row().Style(s.Width(150), s.Justify(s.End)).Children(func() {
				PriceChangeBadge(it.Change, it.ChangePercent, PriceChangeBadgeOptions{Decimals: dec})
			})
		})
		column(WatchVolume, func() {
			ui.Text(data.StatisticFormat(it.Volume, 0)).Style(s.Width(90), s.TextAlign(s.End), s.FontFeatures("tnum"), s.TextColor(k.TextMuted))
		})
		ui.Show(r.Selected, func() {
			ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText))
		})
	})
}
