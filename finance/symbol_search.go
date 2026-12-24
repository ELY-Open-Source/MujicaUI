package finance

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SymbolSearchOptions configure a SymbolSearch.
type SymbolSearchOptions struct {
	// Markets are the filter choices; nil hides the filter.
	Markets []string
	// Market is the chosen filter, empty for all; nil keeps it inside.
	Market *ui.Signal[string]
	// Recent shows while the query is empty.
	Recent func() []MarketSymbol
	// Loading and Error are the caller's search for the query.
	Loading func() bool
	Error   func() string
	OnRetry func()
}

const (
	symbolFailed = iota
	symbolSearching
	symbolRecent
	symbolNone
	symbolFound
)

// SymbolSearch filters the caller's symbols by query and market; onPick takes one.
func SymbolSearch[V ui.ListValue[MarketSymbol]](query *ui.Signal[string], results V, onPick func(MarketSymbol), opts SymbolSearchOptions) ui.Element {
	if query == nil {
		panic("mujica: SymbolSearch needs a state")
	}
	if onPick == nil {
		panic("mujica: SymbolSearch requires non-nil onPick")
	}
	if core.IsNil(results) {
		panic("mujica: SymbolSearch requires non-nil results")
	}
	k, u := core.Tokens(), core.Density().Unit()
	read := core.List[MarketSymbol](results)
	market := opts.Market
	if market == nil {
		market = ui.NewSignal("")
	}
	loading := func() bool { return opts.Loading != nil && opts.Loading() }
	errText := func() string {
		if opts.Error == nil {
			return ""
		}
		return opts.Error()
	}
	state := ui.NewMemo(func() int {
		switch {
		case errText() != "":
			return symbolFailed
		case loading() && len(read()) == 0:
			return symbolSearching
		case query.Get() == "":
			return symbolRecent
		case len(read()) == 0:
			return symbolNone
		}
		return symbolFound
	})
	key := func(m MarketSymbol) string { return m.ID }
	shown := ui.NewMemoFunc(func() []MarketSymbol {
		var list []MarketSymbol
		switch state.Get() {
		case symbolFound:
			list = read()
		case symbolRecent:
			if opts.Recent != nil {
				list = opts.Recent()
			}
		}
		core.Unique(list, key, "mujica: SymbolSearch")
		return list
	}, nil)
	cursor := ui.NewSignal("")
	keep := func(list []MarketSymbol) {
		if len(list) > 0 && !slices.ContainsFunc(list, func(m MarketSymbol) bool { return m.ID == cursor.Peek() }) {
			cursor.Set(list[0].ID)
		}
	}
	ui.WatchFunc(shown.Get, func(list, _ []MarketSymbol) { keep(list) }, nil)
	pick := func(m MarketSymbol) {
		cursor.Set(m.ID)
		slog.Debug("mujica: symbol_search pick", "code", m.Code)
		onPick(m)
	}
	root := ui.Column().Style(s.Gap(u * 2))
	var focusList func()
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			box, in := input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("symbol_search.placeholder")})
			box.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
			in.OnShortcut(0, ui.KeyDown, func() {
				if focusList != nil && len(shown.Get()) > 0 {
					focusList()
				}
			})
			if opts.Markets != nil {
				items := []input.SelectOption[string]{{Value: "", Label: core.Msg("symbol_search.all_markets")}}
				for _, m := range opts.Markets {
					items = append(items, input.SelectOption[string]{Value: m, Label: m})
				}
				sel := input.Select(market, items, input.SelectOptions{Label: core.Msg("symbol_search.market")})
				sel.Style(s.MinWidth(140)).OnChange(func() { root.SetChanged() })
			}
		})
		ui.DynamicOn(state.Get, func(st int) {
			focusList = nil
			switch st {
			case symbolFailed:
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.TextColor(k.Danger)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16))
					ui.Text(errText).Role(ui.RoleStatus).Style(s.Grow(1))
					input.Button(core.Msg("symbol_search.retry"), func() {
						if opts.OnRetry != nil {
							opts.OnRetry()
						}
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
				return
			case symbolSearching:
				searching := core.Msg("symbol_search.searching")
				core.Spinner(core.SpinnerOptions{Label: func() string { return searching }, ShowLabel: true})
				return
			case symbolNone:
				ui.Text(core.Msg("symbol_search.no_results")).Style(s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
				return
			}
			if st == symbolRecent {
				title := core.Msg("symbol_search.recent")
				ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
					ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
				})
			}
			list := ui.List(shown, key, func(m MarketSymbol, r ui.ListRow) { symbolSearchRow(m, r, pick) }).
				Select(cursor).RowLabel(symbolBadgeName).SelectionColor(k.Selection).OnActivate(pick)
			list.Style(s.Height(320), s.MaxHeight(320), s.Radius(theme.ControlRadius))
			focusList = func() {
				if rows := shown.Get(); len(rows) > 0 {
					cursor.Set(rows[0].ID)
					list.ScrollTo(0, s.Start)
					list.Focus()
				}
			}
		})
	})
}

func symbolSearchRow(sym MarketSymbol, r ui.ListRow, pick func(MarketSymbol)) {
	k, d := core.Tokens(), core.Density()
	ui.ButtonBase().Style(s.Width(s.Fill), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*3),
		s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).
		Label(symbolBadgeName(sym)).Role(ui.RoleListItem).OnClick(func() { pick(sym) }).Children(func() {
		ui.Text(sym.Code).Style(s.Font(theme.MonoFont), s.FontWeight(700), s.Width(80), s.SingleLine(true))
		ui.Text(sym.Name).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.TextColor(k.Text))
		ui.Show(r.Selected, func() {
			ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText))
		})
		if sym.Market != "" {
			ui.Text(sym.Market).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		}
	})
}
