package main

// Code snippets mirror the Examples of package datetime.
const (
	calCalendarMonthViewCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
month := ui.NewSignal(datetime.YearMonth{Year: 2026, Month: time.October})
view := func() {
	datetime.CalendarMonthView(month, events, datetime.CalendarMonthViewOptions{Location: loc,
		OnEventChange: func(ch datetime.CalendarChange) { fmt.Println("move", ch.ID, "to", ch.Start) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calCalendarWeekViewCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
week := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
view := func() {
	datetime.CalendarWeekView(week, events, datetime.CalendarWeekViewOptions{Location: loc, SlotMinutes: 15, OnEventChange: func(ch datetime.CalendarChange) {
		if ch.Kind == datetime.CalendarCreate {
			fmt.Println("new event", ch.Start, ch.End)
		}
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calCalendarDayViewCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
view := func() {
	datetime.CalendarDayView(day, events, datetime.CalendarDayViewOptions{Location: loc, OnOpen: func(id string) { fmt.Println("open", id) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calAgendaViewCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
from := core.Date{Year: 2026, Month: time.October, Day: 12}
view := func() {
	datetime.AgendaView(events, datetime.AgendaViewOptions{Location: loc,
		From:   func() core.Date { return from },
		Days:   func() int { return 14 },
		OnOpen: func(id string) { fmt.Println("open", id) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calYearViewCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
events := ui.NewSignalFunc(exampleEvents(loc), nil)
year := ui.NewSignal(2026)
view := func() {
	datetime.YearView(year, events, datetime.YearViewOptions{Location: loc, OnDay: func(day core.Date) { fmt.Println("go to", day) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calEventChipCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
view := func() {
	datetime.EventChip(ev.Get, func() { fmt.Println("open", ev.Peek().ID) }, datetime.EventChipOptions{Location: loc})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calEventEditorCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
view := func() {
	datetime.EventEditor(ev, datetime.EventEditorOptions{Location: loc, OnSave: func() {
		fmt.Println("saved", ev.Peek().Title, ev.Peek().Start)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calEventPopoverCode = `func exampleEvents(loc *time.Location) []datetime.CalendarEvent {
	start := time.Date(2026, time.October, 14, 9, 0, 0, 0, loc)
	return []datetime.CalendarEvent{
		{ID: "rehearsal", Title: "Rehearsal", Start: start, End: start.Add(2 * time.Hour), Location: "Hall"},
		{ID: "fitting", Title: "Fitting", Start: start.Add(time.Hour), End: start.Add(90 * time.Minute), Color: datetime.EventInfo},
	}
}

loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
open := ui.NewSignal(false)
view := func() {
	chip := datetime.EventChip(ev.Get, func() { open.Set(true) }, datetime.EventChipOptions{Location: loc})
	datetime.EventPopover(chip, open, ev.Get, datetime.EventPopoverOptions{Location: loc, OnDelete: func() { fmt.Println("delete", ev.Peek().ID) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calCurrentTimeIndicatorCode = `view := func() {
	ui.Box().Style(s.Size(200, 240)).Children(func() {
		datetime.CurrentTimeIndicator(datetime.CurrentTimeIndicatorOptions{Location: time.Local})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calRecurrenceEditorCode = `rule := ui.NewSignalFunc(datetime.Recurrence{Unit: datetime.RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}}, nil)
start := core.Date{Year: 2026, Month: time.October, Day: 5}
view := func() {
	opts := datetime.RecurrenceEditorOptions{Start: func() core.Date { return start }}
	datetime.RecurrenceEditor(rule, opts).OnChange(func() {
		if datetime.RecurrenceProblem(rule.Peek(), start) == "" {
			fmt.Println(datetime.RecurrenceSummary(rule.Peek()))
		}
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calAvailabilityPickerCode = `days := []core.Date{{Year: 2026, Month: time.October, Day: 12}, {Year: 2026, Month: time.October, Day: 13}}
mine := ui.NewSignalFunc([][]bool{make([]bool, 18), make([]bool, 18)}, nil)
view := func() {
	datetime.AvailabilityPicker(mine, datetime.AvailabilityPickerOptions{Days: days}).OnChange(func() { fmt.Println("availability changed") })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calTimezoneSelectCode = `zone := ui.NewSignal("Asia/Shanghai")
view := func() {
	datetime.TimezoneSelect(zone, datetime.TimezoneSelectOptions{}).OnChange(func() { fmt.Println("zone", zone.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calReminderPickerCode = `reminders := ui.NewSignalFunc([]time.Duration{15 * time.Minute}, nil)
view := func() {
	datetime.ReminderPicker(reminders, datetime.ReminderPickerOptions{Max: 3}).
		OnChange(func() { fmt.Println("reminders", reminders.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calAttendeeListCode = `people := ui.NewSignalFunc([]datetime.Attendee{
	{ID: "sakiko", Name: "Sakiko", Status: datetime.AttendeeAccepted, Organizer: true},
	{ID: "mutsumi", Name: "Mutsumi"},
}, nil)
view := func() {
	datetime.AttendeeList(people, datetime.AttendeeListOptions{Removable: true, OnRemove: func(id string) {
		people.Set(slices.DeleteFunc(slices.Clone(people.Peek()), func(a datetime.Attendee) bool { return a.ID == id }))
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calWeekPickerCode = `week := ui.NewSignal(core.Date{})
view := func() {
	monday := func() datetime.WeekStart { return datetime.WeekStartMonday }
	datetime.WeekPicker(week, datetime.WeekPickerOptions{WeekStart: monday, Clearable: true}).
		OnChange(func() { fmt.Println("week of", week.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calDurationPickerCode = `length := ui.NewSignal(90 * time.Minute)
view := func() {
	opts := datetime.DurationPickerOptions{Min: 15 * time.Minute, Max: 8 * time.Hour}
	datetime.DurationPicker(length, opts).OnChange(func() { fmt.Println("length", length.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calCronEditorCode = `expr := ui.NewSignal("0 9 * * MON-FRI")
view := func() {
	datetime.CronEditor(expr, datetime.CronEditorOptions{Location: time.Local}).OnChange(func() {
		if _, err := datetime.ParseCron(expr.Peek()); err == nil {
			fmt.Println("schedule", expr.Peek())
		}
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calRelativeTimeCode = `posted := ui.NewSignal(time.Date(2026, time.October, 5, 9, 0, 0, 0, time.Local))
view := func() {
	datetime.RelativeTime(posted.Get, datetime.RelativeTimeOptions{Location: time.Local})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calCountdownCode = `deadline := ui.NewSignal(time.Date(2026, time.December, 31, 23, 59, 59, 0, time.Local))
view := func() {
	datetime.Countdown(deadline.Get, datetime.CountdownOptions{OnFinish: func() { fmt.Println("happy new year") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	calStopwatchCode = `sw := ui.NewSignalFunc(datetime.StopwatchState{}, nil)
view := func() {
	datetime.Stopwatch(sw, datetime.StopwatchOptions{}).OnChange(func() { fmt.Println("laps", len(sw.Peek().Laps)) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
)
