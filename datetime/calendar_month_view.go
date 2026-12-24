package datetime

import (
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CalendarMonthViewOptions configure a CalendarMonthView.
type CalendarMonthViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
	// MaxPerDay is rows shown before "+N"; zero means 3.
	MaxPerDay int
	// Today is marked; zero uses the system clock.
	Today  core.Date
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
	// OnEventChange gets the move the user makes; the caller applies it to its events.
	OnEventChange func(CalendarChange)
	// OnDay gets the day the user activates.
	OnDay func(core.Date)
}

// monthDay is one cell's rows of side-by-side events, by ID.
type monthDay struct {
	rows [][]string
	n    int
}

// CalendarMonthView shows a month of events, which follow; drags reschedule them.
func CalendarMonthView[V ui.ListValue[CalendarEvent]](month *ui.Signal[YearMonth], events V, opts CalendarMonthViewOptions) ui.Element {
	loc := eventLocation("CalendarMonthView", opts.Location)
	if month == nil {
		panic("mujica: CalendarMonthView requires non-nil value signal")
	}
	if opts.MaxPerDay < 0 {
		panic("mujica: CalendarMonthView MaxPerDay is negative")
	}
	maxRows := opts.MaxPerDay
	if maxRows == 0 {
		maxRows = 3
	}
	shown := ui.NewMemo(func() YearMonth {
		m := month.Get()
		if m.IsZero() || m.Month < time.January || m.Month > time.December {
			panic(fmt.Sprintf("mujica: CalendarMonthView month %v is not valid", m))
		}
		return m
	})
	v := &calendarView{calendarSource: calendarSourceOf("CalendarMonthView", opts.Label, events, opts.Version), loc: loc, hour12: opts.Hour12,
		problem: ui.NewSignal(""), onOpen: opts.OnOpen, onDay: opts.OnDay, onChange: opts.OnEventChange,
		log: func(ch CalendarChange) {
			slog.Debug("mujica: calendar_month_view move", "id", ch.ID, "start", ch.Start)
		}}
	k, d, today, first := core.Tokens(), core.Density(), core.DatetimeToday(opts.Today), CalendarFirstWeekday(opts.WeekStart)
	startOf := func(m YearMonth) core.Date {
		return calendarStart(core.Date{Year: m.Year, Month: m.Month, Day: 1}, first)
	}
	span := calendarSpanOf(v.calendarSource, func() (from, to time.Time) {
		start := startOf(shown.Get())
		return eventDayStart(start, loc), eventDayStart(start.AddDays(42), loc)
	}, func(hits []CalendarEvent) []monthDay { return monthLayout(hits, startOf(shown.Get()), loc) })
	title := func() string { return core.DatetimeMonthTitle(shown.Get().Year, shown.Get().Month) }
	root := ui.Column().Style(s.Gap(d.Unit() * 2)).Role(ui.RoleGroup).Label(calendarLabel(opts.Label, title))
	return root.Children(func() {
		calendarViewHeader(title, core.Msg("calendar.prev_month"), core.Msg("calendar.next_month"), func(dir int) {
			m := month.Peek()
			to := core.Date{Year: m.Year, Month: m.Month, Day: 1}.AddMonths(dir)
			month.Set(YearMonth{to.Year, to.Month})
			root.SetChanged()
		})
		ui.Row().Children(func() {
			for i := range 7 {
				wd := strconv.Itoa((int(first) + i) % 7)
				ui.Text(core.Msg("calendar.weekday_"+wd)).Label(core.Msg("calendar.weekday_long_"+wd)).
					Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
		rule := s.Rule{Width: theme.BorderWidth, Color: k.Border}
		ui.DynamicOn(shown.Get, func(m YearMonth) {
			start := startOf(m)
			ui.Column().Style(s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Dividers(rule).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
				for w := range 6 {
					ui.Row().Dividers(rule).Children(func() {
						for at := w * 7; at < w*7+7; at++ {
							lay := ui.NewMemoFunc(func() monthDay { return span.Get().lay[at] }, func(a, b monthDay) bool { return reflect.DeepEqual(a, b) })
							day := start.AddDays(at)
							v.monthCell(monthCellConfig{day: day, muted: day.Month != m.Month, today: today, maxRows: maxRows, lay: lay,
								event: func(id string) CalendarEvent { return span.Get().byID[id] }})
						}
					})
				}
			})
		})
		core.DatetimeError(v.problem)
	})
}

// monthLayout buckets events per day, concurrent ones side by side.
func monthLayout(hits []CalendarEvent, start core.Date, loc *time.Location) []monthDay {
	out := make([]monthDay, 42)
	for i := range out {
		from, to := eventDayStart(start.AddDays(i), loc), eventDayStart(start.AddDays(i+1), loc)
		var ids []string
		var spans []eventSpan
		for _, ev := range hits {
			if ev.Start.Before(to) && ev.End.After(from) {
				ids = append(ids, ev.ID)
				spans = append(spans, eventSpan{float64(max(ev.Start.Unix(), from.Unix())), float64(min(ev.End.Unix(), to.Unix()))})
			}
		}
		col, _ := eventColumns(spans)
		for j, id := range ids {
			if col[j] == 0 || len(out[i].rows) == 0 {
				out[i].rows = append(out[i].rows, []string{id})
			} else {
				last := len(out[i].rows) - 1
				out[i].rows[last] = append(out[i].rows[last], id)
			}
		}
		out[i].n = len(ids)
	}
	return out
}

// monthCellConfig is one day of the month grid.
type monthCellConfig struct {
	day     core.Date
	muted   bool
	today   func() core.Date
	maxRows int
	lay     *ui.Memo[monthDay]
	event   func(id string) CalendarEvent
}

// monthCell draws one day: number, chips and "+N".
func (v *calendarView) monthCell(cfg monthCellConfig) {
	k, d, day, over := core.Tokens(), core.Density(), cfg.day, ui.NewSignal(false)
	cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(d.ControlHeight()*3.5), s.Padding(d.Unit()), s.Gap(d.Unit()), s.Overflow(s.Clip),
		s.When(over, s.Background(k.Selection)))
	cell.OnDrop(func(id monthDrag, _ ui.Point) { v.drop(id, day) }).OnDragOver(func(_ monthDrag, in bool) { over.Set(in) })
	cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if over.Peek() {
			core.DatetimeSelectedMark(p, r, k.Focus)
		}
	})
	ui.Effect(func() {
		over.Get()
		cell.Repaint()
	})
	self := func(id string) string { return id }
	chip := func(id string) { v.chip(id, func() CalendarEvent { return cfg.event(id) }) }
	rows := func() [][]string {
		all := cfg.lay.Get().rows
		return all[:min(len(all), cfg.maxRows)]
	}
	hidden := ui.NewMemo(func() int {
		n := cfg.lay.Get().n
		for _, row := range rows() {
			n -= len(row)
		}
		return n
	})
	cell.Children(func() {
		v.monthNumber(cfg)
		ui.For(func() []string {
			var heads []string
			for _, row := range rows() {
				heads = append(heads, row[0])
			}
			return heads
		}, self, func(head string) {
			ui.Row().Style(s.Gap(d.Unit() / 2)).Children(func() {
				ui.For(func() []string {
					for _, row := range rows() {
						if row[0] == head {
							return row
						}
					}
					return nil
				}, self, chip)
			})
		})
		ui.Show(func() bool { return hidden.Get() > 0 }, func() {
			open := ui.NewSignal(false)
			b := ui.ButtonBase().Label(func() string { return core.CalendarCount("calendar_month_view.more_label", hidden.Get()) }).OnClick(func() { open.Set(true) }).
				Style(s.MinHeight(theme.MinHitSize), s.Justify(s.Start), s.Padding(0, d.Unit()), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)))
			more := core.Msg("calendar_month_view.more")
			b.Children(func() {
				ui.Text(func() string { return fmt.Sprintf(more, hidden.Get()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.AccentText))
			})
			core.CloseBlocked(b, open, nil, func() {
				ui.PopoverBase(b, open, func(panel ui.Element) {
					size := ui.Current().Size()
					panel.Style(core.OverlayStyle(), s.Padding(d.Unit()*2), s.Gap(d.Unit()), s.MinWidth(d.ControlHeight()*6),
						s.Dynamic(func() s.Attr { return s.MaxHeight(size.Get().Height / 2) }))
					ui.Text(core.DatetimeDayLabel(day)).Style(s.Font(theme.SerifFont), s.TextColor(k.Text))
					ui.ScrollView().Style(s.Shrink(1)).Children(func() {
						ui.Column().Style(s.Gap(d.Unit())).Children(func() {
							ui.For(func() []string { return slices.Concat(cfg.lay.Get().rows...) }, self, chip)
						})
					})
				})
			})
		})
	})
}

// monthNumber is the button of a day.
func (v *calendarView) monthNumber(cfg monthCellConfig) {
	k, today := core.Tokens(), ui.NewMemo(func() bool { return cfg.day == cfg.today() })
	fg := k.Text
	if cfg.muted {
		fg = k.TextMuted
	}
	ui.ButtonBase().Label(core.DatetimeDayLabel(cfg.day)).OnClick(func() { v.choose(cfg.day) }).
		Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.MinHitSize/2), s.Dynamic(func() s.Attr {
			if today.Get() {
				return s.Of(s.Background(k.Selection), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText))
			}
			return s.Hover(s.Background(k.SurfaceHover))
		})).
		Children(func() {
			ui.Text(strconv.Itoa(cfg.day.Day)).Style(s.TextColor(fg), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.When(today, s.FontWeight(s.Bold)))
		})
}
