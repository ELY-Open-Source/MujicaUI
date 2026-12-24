package datetime

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// CalendarWeekViewOptions configure a CalendarWeekView.
type CalendarWeekViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
	// SlotMinutes is the grid step; zero means 30.
	SlotMinutes int
	// Today is marked; zero uses the system clock.
	Today core.Date
	// Now places the current-time line; zero uses the system clock.
	Now    time.Time
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
	// OnEventChange gets the move, resize or creation the user makes; the caller applies it to its events.
	OnEventChange func(CalendarChange)
	// OnDay gets the day the user activates.
	OnDay func(core.Date)
}

// CalendarWeekView shows the week of a day as a time grid; events follow, and drags edit them.
func CalendarWeekView[V ui.ListValue[CalendarEvent]](week *ui.Signal[core.Date], events V, opts CalendarWeekViewOptions) ui.Element {
	if week == nil {
		panic("mujica: CalendarWeekView requires non-nil value signal")
	}
	first := CalendarFirstWeekday(opts.WeekStart)
	start := ui.NewMemo(func() core.Date {
		day := week.Get()
		core.DatetimeCheckDate("CalendarWeekView week", day)
		if day.IsZero() {
			panic("mujica: CalendarWeekView needs a week")
		}
		return day.AddDays(-((int(day.Weekday()) - int(first) + 7) % 7))
	})
	cfg := timeGridConfig{log: "calendar_week_view", slot: timeGridSlot("CalendarWeekView", opts.SlotMinutes), today: core.DatetimeToday(opts.Today),
		now: opts.Now, first: start, days: 7}
	v := &calendarView{loc: eventLocation("CalendarWeekView", opts.Location), calendarSource: calendarSourceOf("CalendarWeekView", opts.Label, events, opts.Version),
		hour12: opts.Hour12, onOpen: opts.OnOpen, onDay: opts.OnDay, onChange: opts.OnEventChange}
	title := func() string { return WeekViewTitle(start.Get(), start.Get().AddDays(6)) }
	root := ui.Column().Style(s.Gap(core.Density().Unit())).Role(ui.RoleGroup).Label(calendarLabel(opts.Label, title))
	return root.Children(func() {
		calendarViewHeader(title, core.Msg("calendar_week_view.prev"), core.Msg("calendar_week_view.next"), func(dir int) {
			week.Set(week.Peek().AddDays(7 * dir))
			root.SetChanged()
		})
		v.timeGrid(cfg)
	})
}

// WeekViewTitle names a span of days.
func WeekViewTitle(a, b core.Date) string {
	return fmt.Sprintf(core.Msg("calendar_week_view.title"), core.DatetimeMonthName(a.Month), a.Day, core.DatetimeMonthName(b.Month), b.Day, b.Year)
}
