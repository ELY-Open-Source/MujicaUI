package chart

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// intervalGroups sorts Intervals under their headings.
var intervalGroups = []struct {
	key   string
	items []Interval
}{
	{"interval_selector.minutes", []Interval{"1m", "3m", "5m", "15m", "30m"}},
	{"interval_selector.hours", []Interval{"1h", "2h", "4h", "6h", "12h"}},
	{"interval_selector.days", []Interval{"1D", "3D", "1W", "1M"}},
}

// IntervalSelector groups candle periods and preserves caller-owned favorites.
func IntervalSelector(value *ui.Signal[Interval], favorites *ui.Signal[[]Interval]) ui.Element {
	if value == nil || favorites == nil {
		panic("mujica: IntervalSelector needs a value and favorites")
	}
	ui.Effect(func() {
		for _, iv := range append([]Interval{value.Get()}, favorites.Get()...) {
			if !slices.Contains(Intervals, iv) {
				panic(fmt.Sprintf("mujica: unknown Interval %q", string(iv)))
			}
		}
	})
	u := core.Density().Unit()
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center))
	choose := func(iv Interval) {
		if value.Peek() == iv {
			return
		}
		value.Set(iv)
		slog.Debug("mujica: interval_selector changed", "interval", iv)
		row.SetChanged()
	}
	return row.Children(func() {
		sel := ui.NewSignalFunc([]Interval{value.Peek()}, slices.Equal[[]Interval])
		ui.Watch(value.Get, func(iv, _ Interval) { sel.Set([]Interval{iv}) })
		quick := func() []input.ToggleItem[Interval] {
			list := slices.Clone(favorites.Get())
			if !slices.Contains(list, value.Get()) {
				list = append(list, value.Get())
			}
			slices.SortFunc(list, func(a, b Interval) int { return slices.Index(Intervals, a) - slices.Index(Intervals, b) })
			items := make([]input.ToggleItem[Interval], len(list))
			for i, iv := range list {
				items[i] = input.ToggleItem[Interval]{Value: iv, Label: string(iv)}
			}
			return items
		}
		group := input.ToggleGroup(sel, quick, input.ToggleGroupOptions{Label: core.Msg("interval_selector.label")})
		group.OnChange(func() { choose(sel.Peek()[0]) })
		open := ui.NewSignal(false)
		trigger := input.Button("", func() { open.Set(!open.Peek()) }, input.ButtonOptions{
			Variant: func() input.ButtonVariant { return input.Ghost },
			Icon:    func() *ui.SVG { return icons.Must("chevron-down") },
			Label:   core.Msg("interval_selector.all"),
		})
		core.CloseBlocked(trigger, open, nil, func() {
			overlay.Popover(trigger, open, overlay.PopoverOptions{Label: core.Msg("interval_selector.all"), Width: 220}, func() {
				k := core.Tokens()
				for _, g := range intervalGroups {
					ui.Text(core.Msg(g.key)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Margin(u, 0, 0, u))
					for _, iv := range g.items {
						intervalSelectorRow(iv, value, favorites, func() {
							choose(iv)
							open.Set(false)
						})
					}
				}
			})
		})
	})
}

// intervalSelectorRow shows a selectable period and its favorite toggle.
func intervalSelectorRow(iv Interval, value *ui.Signal[Interval], favorites *ui.Signal[[]Interval], choose func()) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	on := func() bool { return value.Get() == iv }
	fav := func() bool { return slices.Contains(favorites.Get(), iv) }
	ui.Row().Style(s.Align(s.Center), s.Gap(u)).Children(func() {
		b := ui.ButtonBase().OnClick(choose)
		b.Style(s.Grow(1), s.MinHeight(d.ControlHeight()), s.Padding(0, u*2), s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Gap(u*2),
			s.Dynamic(func() s.Attr {
				if on() {
					return s.Of(s.Background(k.Selection), s.TextColor(k.AccentText))
				}
				return s.Of(s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)))
			}))
		b.Children(func() {
			mark := ui.Box().Style(s.Size(14, 14))
			mark.Draw(func(p *ui.Painter, r ui.Rect) {
				if value.Peek() == iv {
					internal.Mark(p, r, "check", k.AccentText)
				}
			})
			ui.Effect(func() {
				value.Get()
				mark.Repaint()
			})
			ui.Text(string(iv)).Style(s.SingleLine(true))
		})
		name := func() string {
			if fav() {
				return fmt.Sprintf(core.Msg("interval_selector.unfavorite"), iv)
			}
			return fmt.Sprintf(core.Msg("interval_selector.favorite"), iv)
		}
		star := core.IconAction(icons.Must("star"), name, func() {
			had := slices.Contains(favorites.Peek(), iv)
			if had {
				favorites.Set(slices.DeleteFunc(slices.Clone(favorites.Peek()), func(x Interval) bool { return x == iv }))
			} else {
				favorites.Set(append(slices.Clone(favorites.Peek()), iv))
			}
			slog.Debug("mujica: interval_selector favorite", "interval", iv, "on", !had)
		})
		star.Style(s.Dynamic(func() s.Attr {
			if fav() {
				return s.TextColor(k.Warning)
			}
			return s.Of()
		}))
	})
}
