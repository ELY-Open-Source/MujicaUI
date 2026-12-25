package finance

import (
	"cmp"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type EarningsTiming int

const (
	EarningsUnknown EarningsTiming = iota
	EarningsBeforeOpen
	EarningsAfterClose
)

type EarningsEvent struct {
	ID, Symbol, Name string
	Date             core.Date
	Timing           EarningsTiming
	EPSEstimate      float64
	EPSActual        float64
}

// EarningsCalendarOptions configure an EarningsCalendar.
type EarningsCalendarOptions struct {
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EarningsEvent)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}

// EarningsCalendar lists earnings reports; selected is the chosen event's ID.
func EarningsCalendar[V ui.ListValue[EarningsEvent]](selected *ui.Signal[string], events V, opts EarningsCalendarOptions) ui.Element {
	if selected == nil {
		panic("mujica: EarningsCalendar requires non-nil selected")
	}
	if core.IsNil(events) {
		panic("mujica: EarningsCalendar requires non-nil events")
	}
	cols := []data.DataColumn[EarningsEvent]{
		{ID: "date", Title: core.Msg("earnings_calendar.date"), Width: 110, Sortable: true,
			Compare: func(a, b EarningsEvent) int { return a.Date.Compare(b.Date) },
			Text:    func(e EarningsEvent) string { return e.Date.String() }},
		{ID: "timing", Title: core.Msg("earnings_calendar.timing"), Width: 130, Sortable: true,
			Compare: func(a, b EarningsEvent) int { return cmp.Compare(a.Timing, b.Timing) },
			Text:    func(e EarningsEvent) string { return core.Msg(earningsTimings[earningsTimingCheck(e.Timing)].key) },
			Cell:    func(e EarningsEvent) { earningsTiming(e.Timing) }},
		{ID: "symbol", Title: core.Msg("earnings_calendar.symbol"), Width: 90, Sortable: true,
			Compare: func(a, b EarningsEvent) int { return cmp.Compare(a.Symbol, b.Symbol) },
			Text:    func(e EarningsEvent) string { return e.Symbol }},
		{ID: "name", Title: core.Msg("earnings_calendar.name"), Text: func(e EarningsEvent) string { return e.Name }},
		{ID: "estimate", Title: core.Msg("earnings_calendar.estimate"), Width: 90, Align: s.End, Sortable: true,
			Compare: func(a, b EarningsEvent) int { return cmp.Compare(a.EPSEstimate, b.EPSEstimate) },
			Text:    func(e EarningsEvent) string { return earningsValue(e.EPSEstimate) }},
		{ID: "actual", Title: core.Msg("earnings_calendar.actual"), Width: 90, Align: s.End, Sortable: true,
			Compare: func(a, b EarningsEvent) int { return cmp.Compare(a.EPSActual, b.EPSActual) },
			Text:    func(e EarningsEvent) string { return earningsValue(e.EPSActual) }},
		{ID: "surprise", Title: core.Msg("earnings_calendar.surprise"), Width: 150, Align: s.End,
			Text: func(e EarningsEvent) string { return earningsSurpriseText(e) },
			Cell: func(e EarningsEvent) {
				if d := e.EPSActual - e.EPSEstimate; !math.IsNaN(d) {
					tradingSigned(d, earningsSurpriseText(e))
				} else {
					ui.Text("—").Style(s.TextColor(core.Tokens().TextMuted), s.Width(s.Fill), s.TextAlign(s.End))
				}
			}},
	}
	return data.DataTable(selected, events, data.DataTableOptions[EarningsEvent, string]{Columns: cols, Key: func(e EarningsEvent) string { return e.ID },
		Version: opts.Version, Status: opts.Status, Error: opts.Error, OnRetry: opts.OnRetry, OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, Empty: func() string { return core.Msg("earnings_calendar.empty") }}).Style(s.Grow(1))
}

var earningsTimings = [3]struct{ key, icon string }{
	{"earnings_calendar.unknown", "clock"}, {"earnings_calendar.before", "sun"}, {"earnings_calendar.after", "moon"},
}

func earningsTimingCheck(t EarningsTiming) EarningsTiming {
	if t < EarningsUnknown || t > EarningsAfterClose {
		panic("mujica: EarningsTiming out of range")
	}
	return t
}

// earningsTiming shows the timing as an icon and words.
func earningsTiming(t EarningsTiming) {
	k := core.Tokens()
	tm := earningsTimings[earningsTimingCheck(t)]
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Icon(icons.Must(tm.icon)).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		ui.Text(core.Msg(tm.key)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
	})
}

func earningsValue(v float64) string {
	if math.IsNaN(v) {
		return "—"
	}
	return data.StatisticFormat(v, 2)
}

func earningsSurpriseText(e EarningsEvent) string {
	d := e.EPSActual - e.EPSEstimate
	if math.IsNaN(d) {
		return "—"
	}
	if e.EPSEstimate == 0 {
		return data.StatisticSigned(d, 2)
	}
	return data.StatisticSigned(d, 2) + " (" + data.StatisticSigned(d/math.Abs(e.EPSEstimate)*100, 1) + "%)"
}
