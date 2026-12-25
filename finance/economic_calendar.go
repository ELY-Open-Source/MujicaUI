package finance

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EconomicEvent is a scheduled release; Actual stays empty until published.
type EconomicEvent struct {
	ID, Country, Title string
	Time               time.Time
	// Importance is 1 (low) to 3 (high).
	Importance                 int
	Forecast, Previous, Actual string
}

// EconomicCalendarOptions configure an EconomicCalendar.
type EconomicCalendarOptions struct {
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EconomicEvent)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}

// EconomicCalendar lists releases filtered by countries and importance; minImportance zero shows all.
func EconomicCalendar[V ui.ListValue[EconomicEvent]](countries *ui.Signal[[]string], minImportance *ui.Signal[int], selected *ui.Signal[string], events V, opts EconomicCalendarOptions) ui.Element {
	switch {
	case countries == nil:
		panic("mujica: EconomicCalendar requires non-nil countries")
	case minImportance == nil:
		panic("mujica: EconomicCalendar requires non-nil minImportance")
	case selected == nil:
		panic("mujica: EconomicCalendar requires non-nil selected")
	case core.IsNil(events):
		panic("mujica: EconomicCalendar requires non-nil events")
	}
	ui.Effect(func() {
		if m := minImportance.Get(); m < 0 || m > 3 {
			panic("mujica: EconomicCalendar MinImportance must be 0..3")
		}
	})
	read := core.List[EconomicEvent](events)
	all := ui.NewMemoFunc(func() []EconomicEvent {
		if opts.Version != nil {
			opts.Version()
		}
		now := read()
		seen := map[string]bool{}
		for _, e := range now {
			if e.ID == "" || seen[e.ID] || e.Importance < 1 || e.Importance > 3 {
				panic("mujica: EconomicEvent needs an ID and Importance 1..3")
			}
			seen[e.ID] = true
		}
		return now
	}, nil)
	options := ui.NewMemoFunc(func() []input.SelectOption[string] {
		var out []input.SelectOption[string]
		for _, e := range all.Get() {
			if !slices.ContainsFunc(out, func(o input.SelectOption[string]) bool { return o.Value == e.Country }) {
				out = append(out, input.SelectOption[string]{Value: e.Country, Label: e.Country})
			}
		}
		slices.SortFunc(out, func(a, b input.SelectOption[string]) int { return cmp.Compare(a.Value, b.Value) })
		return out
	}, nil)
	rows := ui.NewMemoFunc(func() []EconomicEvent {
		least, chosen := minImportance.Get(), countries.Get()
		var out []EconomicEvent
		for _, e := range all.Get() {
			if e.Importance >= least && (len(chosen) == 0 || slices.Contains(chosen, e.Country)) {
				out = append(out, e)
			}
		}
		slog.Debug("mujica: economic_calendar filter", "shown", len(out))
		return out
	}, nil)
	u := core.Density().Unit()
	cols := []data.DataColumn[EconomicEvent]{
		{ID: "time", Title: core.Msg("economic_calendar.time"), Width: 130, Sortable: true,
			Compare: func(a, b EconomicEvent) int { return a.Time.Compare(b.Time) },
			Text:    func(e EconomicEvent) string { return e.Time.Format("01-02 15:04") }},
		{ID: "country", Title: core.Msg("economic_calendar.country"), Width: 80, Sortable: true,
			Compare: func(a, b EconomicEvent) int { return cmp.Compare(a.Country, b.Country) },
			Text:    func(e EconomicEvent) string { return e.Country }},
		{ID: "importance", Title: core.Msg("economic_calendar.importance"), Width: 110, Sortable: true,
			Compare: func(a, b EconomicEvent) int { return cmp.Compare(a.Importance, b.Importance) },
			Text: func(e EconomicEvent) string {
				return core.Msg(fmt.Sprintf("economic_calendar.level_%d", e.Importance))
			},
			Cell: func(e EconomicEvent) { economicImportance(e.Importance) }},
		{ID: "event", Title: core.Msg("economic_calendar.event"), Text: func(e EconomicEvent) string { return e.Title }},
		{ID: "actual", Title: core.Msg("economic_calendar.actual"), Width: 90, Align: s.End,
			Text: func(e EconomicEvent) string { return cmp.Or(e.Actual, "—") },
			Cell: func(e EconomicEvent) {
				ui.Text(cmp.Or(e.Actual, "—")).Style(s.FontWeight(700), s.FontFeatures("tnum"), s.JustifySelf(s.End), s.Width(s.Fill), s.TextAlign(s.End))
			}},
		{ID: "forecast", Title: core.Msg("economic_calendar.forecast"), Width: 90, Align: s.End, Text: func(e EconomicEvent) string { return cmp.Or(e.Forecast, "—") }},
		{ID: "previous", Title: core.Msg("economic_calendar.previous"), Width: 90, Align: s.End, Text: func(e EconomicEvent) string { return cmp.Or(e.Previous, "—") }},
	}
	root := ui.Column().Style(s.Gap(u*2), s.MinHeight(0), s.Grow(1))
	forward := func() { root.SetChanged() }
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.Wrap(true)).Children(func() {
			input.MultiSelect(countries, options, input.MultiSelectOptions{Placeholder: core.Msg("economic_calendar.all_countries"),
				Label: core.Msg("economic_calendar.countries")}).Style(s.MinWidth(220)).OnChange(forward)
			imp := []input.RadioItem[int]{{Value: 0, Label: core.Msg("economic_calendar.all")}, {Value: 2, Label: core.Msg("economic_calendar.medium_up")},
				{Value: 3, Label: core.Msg("economic_calendar.high")}}
			input.RadioGroup(minImportance, imp, input.RadioGroupOptions{Horizontal: true, Label: core.Msg("economic_calendar.importance")}).OnChange(forward)
		})
		data.DataTable(selected, rows, data.DataTableOptions[EconomicEvent, string]{Columns: cols, Key: func(e EconomicEvent) string { return e.ID },
			Version: opts.Version, Status: opts.Status, Error: opts.Error, OnRetry: opts.OnRetry, OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, Empty: func() string { return core.Msg("economic_calendar.empty") }}).
			Style(s.Grow(1)).OnChange(forward)
	})
}

// economicImportance draws one to three diamonds and names the level.
func economicImportance(level int) {
	k := core.Tokens()
	word := core.Msg(fmt.Sprintf("economic_calendar.level_%d", level))
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Label(word).Children(func() {
		ui.Box().Style(s.Size(34, 10)).Draw(func(p *ui.Painter, r ui.Rect) {
			for i := range 3 {
				d := internal.Diamond(r.X+5+float32(i)*12, r.Y+5, 9)
				if i < level {
					p.FillPath(d, k.AccentText)
				} else {
					p.StrokePath(d, 1, k.ControlBorder)
				}
			}
		})
		ui.Text(word).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	})
}
