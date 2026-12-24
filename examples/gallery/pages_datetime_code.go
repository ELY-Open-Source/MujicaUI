package main

// Code snippets mirror the Examples of package datetime.
const (
	dtCalendarCode = `day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
view := func() {
	datetime.Calendar(day, datetime.CalendarOptions{WeekStart: datetime.WeekStartMonday}).
		OnChange(func() { fmt.Println("chosen", day.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtDatePickerCode = `due := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
view := func() {
	first := core.Date{Year: 2026, Month: time.January, Day: 1}
	root, _ := datetime.DatePicker(due, datetime.DatePickerOptions{Label: "Due date", Clearable: true,
		Min: func() core.Date { return first }})
	root.OnChange(func() { fmt.Println("due", due.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtDateRangeCode = `stay := ui.NewSignal(datetime.DateRange{})
view := func() {
	datetime.DateRangePicker(stay, datetime.DateRangePickerOptions{Label: "Stay"}).OnChange(func() {
		v := stay.Peek()
		fmt.Println("stay", v.Start, v.End, v.Days())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtTimePickerCode = `alarm := ui.NewSignal(datetime.TimeOfDay{Hour: 7, Minute: 30})
view := func() {
	opts := datetime.TimePickerOptions{Label: "Alarm", Hour12: true, MinuteStep: 5}
	datetime.TimePicker(alarm, opts).OnChange(func() { fmt.Println("alarm", alarm.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtTimeRangeCode = `shift := ui.NewSignal(datetime.TimeRange{Start: datetime.TimeOfDay{Hour: 22}, End: datetime.TimeOfDay{Hour: 6}})
view := func() {
	opts := datetime.TimeRangePickerOptions{Label: "Night shift", AllowOvernight: true}
	datetime.TimeRangePicker(shift, opts).OnChange(func() {
		v := shift.Peek()
		fmt.Println("shift", v.Start, v.End, v.Overnight())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtDateTimeCode = `tokyo, err := time.LoadLocation("Asia/Tokyo")
if err != nil {
	panic(err)
}
meeting := ui.NewSignal(time.Time{})
view := func() {
	opts := datetime.DateTimePickerOptions{Label: "Meeting", Location: tokyo, MinuteStep: 15}
	datetime.DateTimePicker(meeting, opts).OnChange(func() { fmt.Println("meeting", meeting.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtMonthCode = `month := ui.NewSignal(datetime.YearMonth{})
view := func() {
	opts := datetime.MonthPickerOptions{Label: "Billing month", Clearable: true}
	datetime.MonthPicker(month, opts).OnChange(func() { fmt.Println("month", month.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dtYearCode = `year := ui.NewSignal(2026)
view := func() {
	opts := datetime.YearPickerOptions{Label: "Vintage", Min: 1990, Max: 2030}
	datetime.YearPicker(year, opts).OnChange(func() { fmt.Println("year", year.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
)
