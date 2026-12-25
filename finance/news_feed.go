package finance

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type NewsItem struct {
	ID, Title, Source string
	Time              time.Time
	Symbols           []string
}

// NewsFeedOptions configure a NewsFeed.
type NewsFeedOptions struct {
	// Today decides the time stamps; zero uses the window clock.
	Today core.Date
	// Version follows and must change when items change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnOpen runs with the ID of the item opened.
	OnOpen func(id string)
	// OnSymbol runs with the related code clicked.
	OnSymbol func(code string)
	OnRetry  func()
}

// NewsFeed lists news; read holds the IDs already read.
func NewsFeed[V ui.ListValue[NewsItem]](read *ui.Signal[map[string]bool], items V, opts NewsFeedOptions) ui.Element {
	if read == nil {
		panic("mujica: NewsFeed requires non-nil read")
	}
	list := core.List[NewsItem](items)
	all := ui.NewMemoFunc(func() []NewsItem {
		if opts.Version != nil {
			opts.Version()
		}
		if list == nil {
			return nil
		}
		now := list()
		core.Unique(now, func(it NewsItem) string { return it.ID }, "mujica: NewsFeed")
		return now
	}, nil)
	byID := ui.NewMemoFunc(func() map[string]NewsItem {
		m := map[string]NewsItem{}
		for _, it := range all.Get() {
			m[it.ID] = it
		}
		return m
	}, nil)
	ids := ui.NewMemoFunc(func() []string {
		var out []string
		for _, it := range all.Get() {
			out = append(out, it.ID)
		}
		return out
	}, nil)
	unread := func() int {
		n, seen := 0, read.Get()
		for _, it := range all.Get() {
			if !seen[it.ID] {
				n++
			}
		}
		return n
	}
	today := core.DatetimeToday(opts.Today)
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	chosen := ui.NewSignal("")
	root := ui.Column().Style(s.Gap(u*2), s.Grow(1), s.MinHeight(0))
	mark := func(changed []string) {
		next := maps.Clone(read.Peek())
		if next == nil {
			next = map[string]bool{}
		}
		edited := false
		for _, id := range changed {
			edited = edited || !next[id]
			next[id] = true
		}
		if edited {
			read.Set(next)
			root.SetChanged()
		}
	}
	open := func(id string) {
		chosen.Set(id)
		mark([]string{id})
		slog.Debug("mujica: news_feed open", "item", id)
		if opts.OnOpen != nil {
			opts.OnOpen(id)
		}
	}
	// The keyboard starts on the first item, and returns there when its item goes.
	ui.WatchFunc(ids.Get, func(now, _ []string) {
		if len(now) > 0 && !slices.Contains(now, chosen.Peek()) {
			chosen.Set(now[0])
		}
	}, nil)
	countText, markAll, empty := core.Msg("news_feed.unread"), core.Msg("news_feed.mark_all"), core.Msg("news_feed.empty")
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf(countText, unread()) }).Style(s.TextColor(k.TextMuted), s.Grow(1)).Role(ui.RoleStatus)
			button := input.Button(markAll, func() {
				if unread() == 0 {
					return
				}
				slog.Debug("mujica: news_feed mark_all", "count", unread())
				mark(ids.Peek())
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
			// A focused button only looks off: Disabled drops focus.
			off := func() bool { return unread() == 0 }
			held := func() bool { return off() && button.Focused() }
			button.Disabled(func() bool { return off() && !button.Focused() }).AccessDisabled(off).
				Style(s.When(held, s.Opacity(0.5), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent))))
		})
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			data.DataPlaceholder(opts.Status, opts.Error, func() string { return empty }, empty, opts.OnRetry)
		}, func() {
			l := ui.List(ids.Get, func(id string) string { return id }, func(id string, _ ui.ListRow) {
				item := func() NewsItem { return byID.Get()[id] }
				seen := func() bool { return read.Get()[id] }
				ui.Row().Style(s.Padding(u*2), s.Gap(u*2), s.Align(s.Start), s.MinHeight(d.ControlHeight())).
					OnClick(func() { open(id) }).Children(func() {
					dot := ui.Box().Style(s.Size(s.Length(8), s.Length(18)), s.NoShrink(true))
					ui.Effect(func() {
						seen()
						dot.Repaint()
					})
					dot.Draw(func(p *ui.Painter, r ui.Rect) {
						if !ui.Untrack(seen) {
							p.FillPath(internal.Diamond(r.X+4, r.Y+9, 8), k.AccentText)
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(func() string { return item().Title }).Style(s.MaxLines(2),
							s.FontWeight(func() s.Weight {
								if seen() {
									return 400
								}
								return 700
							}),
							s.TextColor(func() s.Color {
								if seen() {
									return k.TextMuted
								}
								return k.Text
							}))
						ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Wrap(true)).Children(func() {
							ui.Text(func() string { it := item(); return it.Source + " · " + chat.DateSeparatorWhen(it.Time, today()) }).
								Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
							ui.For(func() []string { return item().Symbols }, func(sym string) string { return sym }, func(sym string) {
								SymbolBadge(MarketSymbol{Code: sym}, SymbolBadgeOptions{OnClick: func() {
									slog.Debug("mujica: news_feed open", "symbol", sym)
									if opts.OnSymbol != nil {
										opts.OnSymbol(sym)
									}
								}})
							})
						})
					})
				})
			}).Select(chosen).RowLabel(func(id string) string { return byID.Get()[id].Title }).SelectionColor(k.Selection).
				OnActivate(open)
			l.Style(s.Grow(1), s.MinHeight(0), s.Padding(u), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius))
		})
	})
}
