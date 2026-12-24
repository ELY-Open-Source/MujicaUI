package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// calSample is demo events around the day of now in the local zone.
func calSample(now time.Time) []datetime.CalendarEvent {
	now = now.In(time.Local)
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	at := func(d, h, m, mins int) (time.Time, time.Time) {
		s := day.AddDate(0, 0, d).Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
		return s, s.Add(time.Duration(mins) * time.Minute)
	}
	mk := func(id, title string, color datetime.EventColor, d, h, m, mins int) datetime.CalendarEvent {
		s, e := at(d, h, m, mins)
		return datetime.CalendarEvent{ID: id, Title: title, Color: color, Start: s, End: e, Location: "Rehearsal hall"}
	}
	evs := []datetime.CalendarEvent{
		mk("1", "Rehearsal", datetime.EventAccent, 0, 9, 0, 120), mk("2", "Costume fitting", datetime.EventInfo, 0, 10, 0, 60),
		mk("3", "Lunch", datetime.EventSuccess, 0, 12, 30, 60), mk("4", "Lyrics review", datetime.EventWarning, 1, 14, 0, 90),
		mk("5", "Press", datetime.EventDanger, 2, 16, 0, 45), mk("6", "Sound check", datetime.EventNeutral, 3, 18, 0, 60),
		mk("7", "Encore notes", datetime.EventInfo, 0, 15, 0, 30), mk("8", "Stage walk", datetime.EventAccent, 0, 17, 0, 30),
	}
	holiday := mk("9", "Masquerade", datetime.EventAccent, 4, 0, 0, 24*60)
	holiday.AllDay, holiday.Start = true, day.AddDate(0, 0, 4)
	holiday.End = holiday.Start.AddDate(0, 0, 1)
	return append(evs, holiday)
}

// calApply applies and logs a view change.
func calApply(evs *ui.Signal[[]datetime.CalendarEvent], ch datetime.CalendarChange, log func(string)) {
	all := slices.Clone(evs.Peek())
	switch ch.Kind {
	case datetime.CalendarCreate:
		id := fmt.Sprint(len(all) + 100)
		evs.Set(append(all, datetime.CalendarEvent{ID: id, Title: "New event", Start: ch.Start, End: ch.End}))
		log("created " + ch.Start.Format("Jan 2 15:04") + " – " + ch.End.Format("15:04"))
		return
	}
	for i := range all {
		if all[i].ID == ch.ID {
			all[i].Start, all[i].End = ch.Start, ch.End
		}
	}
	evs.Set(all)
	verb := "moved"
	if ch.Kind == datetime.CalendarResize {
		verb = "resized"
	}
	log(fmt.Sprintf("%s %s to %s – %s", verb, ch.ID, ch.Start.Format("Jan 2 15:04"), ch.End.Format("15:04")))
}

// calViewResult logs what a view reports and applies its change.
func calViewResult(evs *ui.Signal[[]datetime.CalendarEvent], log func(string)) (func(string), func(core.Date), func(datetime.CalendarChange)) {
	return func(id string) { log("opened " + id) },
		func(d core.Date) { log("day " + d.String()) },
		func(ch datetime.CalendarChange) { calApply(evs, ch, log) }
}

var calWeekStarts = []string{"Locale", "Sunday", "Monday", "Saturday"}

func calWeekStart(s string) datetime.WeekStart {
	for i, n := range calWeekStarts {
		if n == s {
			return datetime.WeekStart(i)
		}
	}
	panic("gallery: unknown week start " + s)
}

// calEvents is a view's own events around today.
func calEvents() *ui.Signal[[]datetime.CalendarEvent] {
	return ui.NewSignalFunc(calSample(ui.Current().Now()), nil)
}

func calMonthDemo(log func(string)) {
	now := dtToday()
	month := ui.NewSignal(datetime.YearMonth{Year: now.Year, Month: now.Month})
	events := calEvents()
	weekStart, maxRows, disabled := ui.NewSignal("Locale"), ui.NewSignal("3"), ui.NewSignal(false)
	dtSection("CalendarMonthView", func() {
		dtControls(func() {
			input.Select(weekStart, calOptions(calWeekStarts), input.SelectOptions{Label: "Week start"})
			input.Select(maxRows, calOptions([]string{"1", "2", "3", "4"}), input.SelectOptions{Label: "Rows per day"})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		ui.DynamicOn(func() [2]string { return [2]string{weekStart.Get(), maxRows.Get()} }, func(k [2]string) {
			opts := datetime.CalendarMonthViewOptions{Location: time.Local, WeekStart: calWeekStart(k[0]), MaxPerDay: calAtoi(k[1])}
			opts.OnOpen, opts.OnDay, opts.OnEventChange = calViewResult(events, log)
			datetime.CalendarMonthView(month, events, opts).Disabled(disabled.Get)
		})
	})
}

type calWeekKey struct {
	slot   string
	hour12 bool
}

func calWeekDemo(log func(string)) {
	week, events := ui.NewSignal(dtToday()), calEvents()
	slot, hour12, disabled := ui.NewSignal("30"), ui.NewSignal(false), ui.NewSignal(false)
	dtSection("CalendarWeekView", func() {
		dtControls(func() {
			input.Select(slot, calOptions([]string{"15", "30", "60"}), input.SelectOptions{Label: "Slot minutes"})
			input.Checkbox(hour12, "12-hour", input.CheckboxOptions{})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		ui.DynamicOn(func() calWeekKey { return calWeekKey{slot.Get(), hour12.Get()} }, func(k calWeekKey) {
			opts := datetime.CalendarWeekViewOptions{Location: time.Local, SlotMinutes: calAtoi(k.slot), Hour12: k.hour12}
			opts.OnOpen, opts.OnDay, opts.OnEventChange = calViewResult(events, log)
			datetime.CalendarWeekView(week, events, opts).Disabled(disabled.Get)
		})
	})
}

func calDayDemo(log func(string)) {
	day, events := ui.NewSignal(dtToday()), calEvents()
	disabled := ui.NewSignal(false)
	dtSection("CalendarDayView", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		opts := datetime.CalendarDayViewOptions{Location: time.Local}
		opts.OnOpen, opts.OnDay, opts.OnEventChange = calViewResult(events, log)
		datetime.CalendarDayView(day, events, opts).Disabled(disabled.Get)
	})
}

func calAgendaDemo(log func(string)) {
	events, days := calEvents(), ui.NewSignal("7")
	dtSection("AgendaView", func() {
		dtControls(func() {
			input.Select(days, calOptions([]string{"1", "7", "30"}), input.SelectOptions{Label: "Days"})
		})
		ui.Column().Style(s.Height(420)).Children(func() {
			datetime.AgendaView(events, datetime.AgendaViewOptions{Location: time.Local, Days: func() int { return calAtoi(days.Get()) },
				OnOpen: func(id string) { log("opened " + id) }})
		})
	})
}

func calYearDemo(log func(string)) {
	year, events := ui.NewSignal(dtToday().Year), calEvents()
	dtSection("YearView", func() {
		datetime.YearView(year, events, datetime.YearViewOptions{Location: time.Local,
			OnDay: func(d core.Date) { log("day " + d.String()) }})
	})
}

func calAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func calOptions(values []string) []input.SelectOption[string] {
	out := make([]input.SelectOption[string], len(values))
	for i, v := range values {
		out[i] = input.SelectOption[string]{Value: v, Label: v}
	}
	return out
}
