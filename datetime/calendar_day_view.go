package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// CalendarDayViewOptions configure a CalendarDayView.
type CalendarDayViewOptions struct {
	// Location is the zone the day is cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version func() int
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

// CalendarDayView shows one day's time grid; events follow.
func CalendarDayView[V ui.ListValue[CalendarEvent]](day *ui.Signal[core.Date], events V, opts CalendarDayViewOptions) ui.Element {
	if day == nil {
		panic("mujica: CalendarDayView requires non-nil value signal")
	}
	shown := ui.NewMemo(func() core.Date {
		at := day.Get()
		core.DatetimeCheckDate("CalendarDayView day", at)
		if at.IsZero() {
			panic("mujica: CalendarDayView needs a day")
		}
		return at
	})
	cfg := timeGridConfig{log: "calendar_day_view", slot: timeGridSlot("CalendarDayView", opts.SlotMinutes), today: core.DatetimeToday(opts.Today),
		now: opts.Now, first: shown, days: 1}
	v := &calendarView{loc: eventLocation("CalendarDayView", opts.Location), calendarSource: calendarSourceOf("CalendarDayView", opts.Label, events, opts.Version),
		hour12: opts.Hour12, onOpen: opts.OnOpen, onDay: opts.OnDay, onChange: opts.OnEventChange}
	title := func() string { return core.DatetimeDayLabel(shown.Get()) }
	root := ui.Column().Style(s.Gap(core.Density().Unit())).Role(ui.RoleGroup).Label(calendarLabel(opts.Label, title))
	return root.Children(func() {
		calendarViewHeader(title, core.Msg("calendar_day_view.prev"), core.Msg("calendar_day_view.next"), func(dir int) {
			day.Set(day.Peek().AddDays(dir))
			root.SetChanged()
		})
		v.timeGrid(cfg)
	})
}
